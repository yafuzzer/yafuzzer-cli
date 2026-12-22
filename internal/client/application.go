package client

import (
	"context"
	"fmt"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

type Selection struct {
	Target   string `json:"target"`
	State    string `json:"state_id"`
	Limit    int    `json:"limit_seconds"`
	Revision int64  `json:"revision"`
}

func (c *Client) Lookup(ctx context.Context, name string) (Project, error) {
	list, e := c.Projects(ctx)
	if e != nil {
		return Project{}, e
	}
	for _, p := range list {
		if p.Name == name {
			return p, nil
		}
	}
	return Project{}, nil
}
func (c *Client) Selections(ctx context.Context, id string) (map[string]Selection, error) {
	out := map[string]Selection{}
	if id != "" {
		var items []Selection
		if e := c.Read(ctx, Path("projects", id, "applications"), &items); e != nil {
			return nil, e
		}
		for _, s := range items {
			out[s.Target] = s
		}
	}
	return out, nil
}
func (c *Client) Publish(ctx context.Context, id string, items []Selection) ([]Selection, error) {
	return c.PublishEnvironment(ctx, id, items, nil)
}
func (c *Client) PublishEnvironment(ctx context.Context, id string, items []Selection, env *Change) ([]Selection, error) {
	body := map[string]any{"targets": items}
	if env != nil {
		body["environment"] = env
	}
	var result []Selection
	e := c.Write(ctx, "POST", Path("projects", id, "apply"), body, &result)
	if errorsx.Code(e) == 6 {
		return nil, fmt.Errorf("%w (review yaf diff before applying again)", e)
	}
	return result, e
}
