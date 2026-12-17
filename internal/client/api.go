// Package client reads the v1 administrative API.
package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

type Client struct {
	Base string
	HTTP *http.Client
}
type Project struct{ ID, Name, Description, Profile string }
type Run struct {
	ID, Project, Target, Phase, Runtime string
	State                               string `json:"state_id"`
}
type State struct {
	Target string
	ID     string `json:"state_id"`
}

func Path(parts ...string) string {
	var b strings.Builder
	b.WriteString("/v1")
	for _, s := range parts {
		b.WriteByte('/')
		b.WriteString(url.PathEscape(s))
	}
	return b.String()
}
func (c *Client) Read(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.Base+path, nil)
	if err != nil {
		return err
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return errorsx.New(3, "connect: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var detail struct{ Code string }
		_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&detail)
		code := map[int]int{401: 5, 403: 5, 404: 4, 409: 6}[res.StatusCode]
		if code == 0 {
			code = 1
		}
		return errorsx.New(code, "%s: %s %s", path, res.Status, detail.Code)
	}
	if w, ok := dst.(io.Writer); ok {
		_, err = io.Copy(w, io.LimitReader(res.Body, 64<<10))
		return err
	}
	d := json.NewDecoder(res.Body)
	d.UseNumber()
	if err = d.Decode(dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("%s: unexpected trailing data", path)
	}
	return nil
}
func (c *Client) Projects(ctx context.Context) ([]Project, error) {
	var p []Project
	err := c.Read(ctx, Path("projects"), &p)
	return p, err
}
