package client

import (
	"context"
	"fmt"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

type Profile struct{ Actions, Revisions, Environments, Applications, Profile, Image, Build, Watchdog string }

func (c *Client) Capabilities(ctx context.Context) (Profile, error) {
	var p Profile
	e := c.Read(ctx, Path("capabilities"), &p)
	if e != nil && errorsx.Code(e) != 4 {
		return p, e
	}
	if p.Applications != "v1" || p.Profile != "fixture" || p.Watchdog != "synthetic" || len(p.Image) != 64 || p.Image != p.Build {
		return p, fmt.Errorf("requires yafd with v1 applications and fixture profile (0.2.1 or later)")
	}
	return p, nil
}
