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
		change = &client.Change{Input: env.Next.Lock.Input, Digest: env.Next.Digest, Generation: env.Current.Generation, Partial: env.Partial, Resources: env.Resources}
		if env.Next.Lock.Version == 3 {
			change.Lock = &env.Next.Lock
		}
		var e error
		tmp, e = p.local.StageLock(env.Next.Lock)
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
	var rev Revision
	body := map[string]any{"head": p.Revision, "message": p.Message, "config": p.local.Config, "targets": items, "environment": change}
	e := c.PublishRevision(ctx, p.projectID, body, &rev, p.Progress)
	published := rev.Targets
	p.Revision = rev.Number
	if e != nil {
		return e
	}
	if len(published) != len(items) {
		return fmt.Errorf("incomplete server response, check yaf apply --dry-run")
	}
	for i, v := range published {
		if v.Target != items[i].Target || v.State != items[i].State || v.Limit != items[i].Limit || v.Revision < 1 {
			return fmt.Errorf("unexpected server response, check yaf apply --dry-run")
		}
		p.Changes[i].Selection = v
	}
	if tmp != "" {
		if e = os.Rename(tmp, filepath.Join(p.local.Root, Lockfile)); e != nil {
			return fmt.Errorf("published r%d, but lock write failed: %w (run yaf project %s pull --overwrite)", p.Revision, e, p.Project)
		}
	}
	p.Applied = true
	return nil
}
