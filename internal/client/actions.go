package client

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

type actionLogKey struct{}

// WithActionLog requests incremental action output for verbose clients.
func WithActionLog(ctx context.Context, w io.Writer) context.Context {
	return context.WithValue(ctx, actionLogKey{}, w)
}

// PublishRevision follows the server action with short requests. A transport
// failure doesn't cancel work. Only explicit caller cancellation does.
func (c *Client) PublishRevision(ctx context.Context, id string, body, dst any, progress func(int64, string)) error {
	profile, e := c.Capabilities(ctx)
	if e != nil {
		return e
	}
	if profile.Actions != "v1" {
		return c.Write(ctx, "POST", Path("projects", id, "revisions"), body, dst)
	}
	base := Path("projects", id, "actions")
	var accepted struct{ ID int64 }
	if e = c.Write(ctx, "POST", base, body, &accepted); e != nil {
		return e
	}
	if accepted.ID < 1 {
		return fmt.Errorf("invalid action number")
	}
	path := fmt.Sprintf("%s/%d", base, accepted.ID)
	last := ""
	out, _ := ctx.Value(actionLogKey{}).(io.Writer)
	var offset int64
	for {
		var a struct {
			Status, Code, Message, Log string
			Next                       int64 `json:"log_next"`
			Revision                   int64
			HTTP                       int `json:"http_status"`
		}
		poll := path
		if out != nil {
			poll = fmt.Sprintf("%s/log?offset=%d", path, offset)
		}
		e = c.Read(ctx, poll, &a)
		if e == nil && out != nil {
			// Never send untrusted terminal control sequences to a terminal.
			chunk := ActionText(a.Log)
			if a.Next == 0 && offset <= int64(len(chunk)) { // older server returns a full log
				chunk = chunk[offset:]
				offset += int64(len(chunk))
			} else {
				offset = a.Next
			}
			fmt.Fprint(out, chunk)
		}
		if ctx.Err() == context.Canceled {
			cancelCtx, end := context.WithTimeout(context.Background(), 5*time.Second)
			defer end()
			if err := c.Write(cancelCtx, "POST", path+"/cancel", nil, &a); err != nil {
				return fmt.Errorf("cancel action %d: %w", accepted.ID, err)
			}
			if a.Status == "completed" {
				return fmt.Errorf("action %d already committed r%d, run pull", accepted.ID, a.Revision)
			}
			return ctx.Err()
		}
		if e != nil {
			return fmt.Errorf("action %d: %w", accepted.ID, e)
		}
		if progress != nil && a.Status != last {
			progress(accepted.ID, a.Status)
			last = a.Status
		}
		switch a.Status {
		case "completed":
			return c.Read(ctx, Path("projects", id, "revisions", fmt.Sprint(a.Revision)), dst)
		case "failed", "cancelled":
			code := 6
			switch a.HTTP {
			case 400, 422:
				code = 2
			case 404:
				code = 4
			case 429:
				code = 7
			default:
				if a.HTTP >= 500 {
					code = 8
				}
			}
			if a.Message != "" {
				return errorsx.New(code, "action %d %s %s: %s", accepted.ID, a.Status, a.Code, a.Message)
			}
			return errorsx.New(code, "action %d %s %s", accepted.ID, a.Status, a.Code)
		case "queued", "running":
			select {
			case <-ctx.Done():
			case <-time.After(500 * time.Millisecond):
			}
		default:
			return fmt.Errorf("unknown action state %q", a.Status)
		}
	}
}

// ActionText filters untrusted build output for human-readable terminals.
// The raw log remains available through the JSON representation.
func ActionText(s string) string {
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && (r < 32 || r >= 127 && r < 160) {
			return -1
		}
		return r
	}, s)
}
