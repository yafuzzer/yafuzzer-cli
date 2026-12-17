package client

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

var uuid = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

func unique(ref string, ids []string) (string, error) {
	if ref == "" {
		return "", errorsx.New(2, "empty reference")
	}
	match := ""
	for _, id := range ids {
		if strings.HasPrefix(id, ref) {
			if match != "" && match != id {
				return "", errorsx.New(6, "ambiguous identifier %q", ref)
			}
			match = id
		}
	}
	if match == "" {
		return "", errorsx.New(4, "no match for %q", ref)
	}
	return match, nil
}
func (c *Client) ProjectID(ctx context.Context, ref string) (string, error) {
	ps, e := c.Projects(ctx)
	if e != nil {
		return "", e
	}
	var ids []string
	var name string
	for _, p := range ps {
		if p.ID == ref {
			return p.ID, nil
		}
		if p.Name == ref {
			name = p.ID
		}
		ids = append(ids, p.ID)
	}
	if name != "" {
		return name, nil
	}
	return unique(ref, ids)
}
func (c *Client) RunID(ctx context.Context, ref string) (string, error) {
	if uuid.MatchString(ref) {
		return ref, nil
	}
	var ids []string
	for offset := 0; ; offset += 200 {
		var runs []Run
		if e := c.Read(ctx, fmt.Sprintf("/v1/runs?limit=200&offset=%d", offset), &runs); e != nil {
			return "", e
		}
		for _, r := range runs {
			if strings.HasPrefix(r.ID, ref) {
				ids = append(ids, r.ID)
			}
		}
		if len(runs) < 200 {
			return unique(ref, ids)
		}
	}
}
