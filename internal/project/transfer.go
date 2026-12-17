package project

import (
	"context"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"io"
)

func (b Bundle) Missing(ctx context.Context, c *client.Client, missing map[string]Object) (int64, error) {
	var response struct {
		Missing []string `json:"missing"`
	}
	if e := c.Write(ctx, "POST", "/v1/objects/missing", b.Manifest, &response); e != nil {
		return 0, e
	}
	var size int64
	for _, digest := range response.Missing {
		o, exists := b.Objects[digest]
		if !exists {
			return 0, fmt.Errorf("server requested an unknown digest")
		}
		if _, ok := missing[digest]; !ok {
			size += o.Size
			missing[digest] = o
		}
	}
	return size, nil
}
func (l Local) Transfer(ctx context.Context, c *client.Client, missing map[string]Object) error {
	for _, o := range missing {
		if e := ctx.Err(); e != nil {
			return e
		}
		f, e := l.Snapshot(o)
		if e != nil {
			return e
		}
		e = c.Upload(ctx, o.Digest, f)
		f.Close()
		if e != nil {
			return e
		}
	}
	return nil
}
func (l Local) Verify(ctx context.Context, bundles map[string]Bundle) error {
	checked := map[string]string{}
	for name, b := range bundles {
		inputs, e := l.Inputs(name)
		if e != nil {
			return e
		}
		if len(inputs) != len(b.Manifest.Files) {
			return fmt.Errorf("%s inputs changed", name)
		}
		for i, f := range inputs {
			if e = ctx.Err(); e != nil {
				return e
			}
			if _, ok := checked[f.Local]; !ok {
				o, e := l.hash(f.Local, io.Discard)
				if e != nil {
					return e
				}
				checked[f.Local] = o.Digest
			}
			if b.Manifest.Files[i] != (Entry{f.Name, checked[f.Local]}) {
				return fmt.Errorf("input changed: %s", f.Local)
			}
		}
	}
	return nil
}
