package project

import (
	"context"
	"fmt"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func (p *Plan) provision(ctx context.Context, c *client.Client) error {
	if p.projectID == "" {
		var created client.Project
		if e := c.Write(ctx, "POST", client.Path("projects"), map[string]string{"name": p.Project}, &created); e != nil {
			return e
		}
		if created.ID == "" || created.Name != p.Project || created.Profile != "fixture" {
			return fmt.Errorf("unexpected created project")
		}
		p.projectID = created.ID
	}
	for _, v := range p.Changes {
		if _, ok := p.existing[v.Target]; ok {
			continue
		}
		if e := c.Write(ctx, "POST", client.Path("projects", p.projectID, "targets"), map[string]string{"name": v.Target}, nil); e != nil {
			return e
		}
	}
	return nil
}
