package project

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func (p *Plan) Apply(ctx context.Context, c *client.Client) error {
	var change *client.Change
	var tmp string
	if env := p.Environment; env != nil {
		if env.Partial && env.Full {
			return fmt.Errorf("shared environment or resources changed, run yaf apply without a target")
		}
		if env.Update {
			return fmt.Errorf("locked versions unavailable, review yaf env diff and run yaf env update")
		}
		for target, v := range p.existing {
			if _, ok := p.bundles[target]; !ok && env.Full && v.Revision > 0 {
				return fmt.Errorf("full environment change must include published target %s", target)
			}
		}
		change = &client.Change{Input: env.Next.Lock.Input, Digest: env.Next.Digest, Generation: env.Current.Generation, Partial: env.Partial, Resources: env.Resources}
		var e error
		tmp, e = p.local.stageLock(env.Next.Lock)
		if e != nil {
			return e
		}
		defer os.Remove(tmp)
	}
	if e := p.provision(ctx, c); e != nil {
		return e
	}
	if e := p.local.Transfer(ctx, c, p.missing); e != nil {
		return e
	}
	if e := p.local.Verify(ctx, p.bundles); e != nil {
		return e
	}
	items := make([]client.Selection, 0, len(p.Changes))
	for _, change := range p.Changes {
		if old := p.existing[change.Target]; old.State != change.State {
			var registered client.Selection
			path := client.Path("projects", p.projectID, "targets", change.Target, "states")
			if e := c.Write(ctx, "POST", path, p.bundles[change.Target].Manifest, &registered); e != nil {
				return e
			}
			if registered.State != change.State {
				return fmt.Errorf("%s: unexpected server state ID", change.Target)
			}
		}
		items = append(items, change.Selection)
	}
	if change != nil {
		in, e := p.local.Detect()
		if e != nil {
			return e
		}
		if !reflect.DeepEqual(in, change.Input) {
			return fmt.Errorf("environment changed during transfer")
		}
	}
	published, e := c.PublishEnvironment(ctx, p.projectID, items, change)
	if e != nil {
		return e
	}
	if len(published) != len(items) {
		return fmt.Errorf("incomplete server response, check yaf diff")
	}
	for i, v := range published {
		if v.Target != items[i].Target || v.State != items[i].State || v.Limit != items[i].Limit || v.Revision < 1 {
			return fmt.Errorf("unexpected server response, check yaf diff")
		}
		p.Changes[i].Selection = v
	}
	if tmp != "" {
		if e = os.Rename(tmp, filepath.Join(p.local.Root, Lockfile)); e != nil {
			return fmt.Errorf("published, but lock write failed: %w (run yaf env update)", e)
		}
	}
	p.Applied = true
	return nil
}
