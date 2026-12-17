package project

import (
	"context"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func (p *Plan) Apply(ctx context.Context, c *client.Client) error {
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
	published, e := c.Publish(ctx, p.projectID, items)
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
	p.Applied = true
	return nil
}
