// Package client accesses the v1 administrative API.
package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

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
	return c.request(ctx, "GET", path, nil, "", dst)
}
func (c *Client) Write(ctx context.Context, method, path string, body, dst any) error {
	var src io.Reader
	if body != nil {
		data, e := json.Marshal(body)
		if e != nil {
			return e
		}
		src = bytes.NewReader(data)
	}
	return c.request(ctx, method, path, src, "application/json", dst)
}
func (c *Client) Upload(ctx context.Context, digest string, src io.Reader) error {
	return c.request(ctx, "PUT", Path("objects", digest), src, "application/octet-stream", nil)
}
func (c *Client) request(ctx context.Context, method, path string, src io.Reader, content string, dst any) (failure error) {
	start := method == "POST" && strings.HasSuffix(path, "/runs")
	var location string
	var status int
	defer func() {
		if failure == nil || !start {
			return
		}
		if location != "" {
			failure = fmt.Errorf("%w (check %s before retrying)", failure, location)
		} else if status == 0 || status == 201 || status >= 500 && status != http.StatusInsufficientStorage {
			failure = fmt.Errorf("%w (run creation uncertain, check yaf ps -a before retrying)", failure)
		}
	}()
	hc := c.HTTP
	var idle *time.Timer
	if _, streaming := dst.(func(io.Reader) error); streaming && hc.Timeout > 0 {
		// Export is bounded by inactivity, not by the duration of a healthy transfer.
		cp := *hc
		cp.Timeout = 0
		hc = &cp
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(ctx)
		defer cancel()
		idle = time.AfterFunc(c.HTTP.Timeout, cancel)
		defer idle.Stop()
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, src)
	if err != nil {
		return err
	}
	if src != nil {
		req.Header.Set("Content-Type", content)
	}
	res, err := hc.Do(req)
	if err != nil {
		return errorsx.New(3, "connect: %w", err)
	}
	defer res.Body.Close()
	status = res.StatusCode
	location = res.Header.Get("Location")
	if res.StatusCode == 204 && dst == nil {
		return nil
	}
	if res.StatusCode != 200 && !(method == "POST" && (res.StatusCode == 201 || res.StatusCode == 202)) {
		var detail struct{ Code, Message string }
		_ = json.NewDecoder(io.LimitReader(res.Body, 4096)).Decode(&detail)
		code := map[int]int{401: 5, 403: 5, 404: 4, 409: 6, 429: 7}[res.StatusCode]
		if status >= 500 {
			code = 8
		}
		if status == 400 || status == 422 {
			code = 2
		}
		if code == 0 {
			code = 1
		}
		if detail.Message != "" && detail.Message != http.StatusText(status) {
			message := strings.Map(func(r rune) rune {
				if r < 32 || r >= 127 && r < 160 {
					return ' '
				}
				return r
			}, detail.Message)
			return errorsx.New(code, "%s: %s %s: %s", path, res.Status, detail.Code, message)
		}
		switch detail.Code {
		case "runtime_unavailable":
			return errorsx.New(code, "container runtime unavailable, check Docker and yaf context status")
		case "environment_unavailable":
			return errorsx.New(code, "pinned control image unavailable or changed, check the installed image")
		case "no_compatible_parent":
			return errorsx.New(code, "no compatible completed run with a retained corpus")
		case "log_unavailable":
			return errorsx.New(code, "no retained log for this run")
		}
		return errorsx.New(code, "%s: %s %s", path, res.Status, detail.Code)
	}
	if dst == nil {
		return nil
	}
	if receive, ok := dst.(func(io.Reader) error); ok {
		if res.Header.Get("Content-Type") != "application/x-tar" {
			return fmt.Errorf("invalid export type")
		}
		h := sha256.New()
		var body io.Reader = res.Body
		if idle != nil {
			body = idleReader{body, idle, c.HTTP.Timeout}
		}
		stream := io.TeeReader(body, h)
		if err = receive(stream); err != nil {
			return err
		}
		if _, err = io.Copy(io.Discard, stream); err != nil {
			return err
		}
		if res.Trailer.Get("X-Export-SHA256") != fmt.Sprintf("%x", h.Sum(nil)) {
			return fmt.Errorf("incomplete export or checksum mismatch")
		}
		return nil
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

type idleReader struct {
	io.Reader
	timer   *time.Timer
	timeout time.Duration
}

func (r idleReader) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	if n > 0 {
		r.timer.Reset(r.timeout)
	}
	return n, err
}
