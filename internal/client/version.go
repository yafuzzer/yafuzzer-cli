package client

import (
	"context"
	"fmt"
)

func (c *Client) ServerVersion(ctx context.Context) (map[string]string, error) {
	var v map[string]string
	if err := c.Read(ctx, Path("version"), &v); err != nil {
		return nil, err
	}
	if v["api"] != "v1" {
		return v, fmt.Errorf("unsupported server API %q (expected v1)", v["api"])
	}
	return v, nil
}
