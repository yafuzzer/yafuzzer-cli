package project

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"io"
)

type Entry struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
}
type Manifest struct {
	Version  int     `json:"version"`
	Image    string  `json:"image"`
	Build    string  `json:"build"`
	Watchdog string  `json:"watchdog"`
	Files    []Entry `json:"files"`
}
type Bundle struct {
	Manifest Manifest
	ID       string
	Objects  map[string]Object
}

func (l Local) Build(ctx context.Context, names []string, p client.Profile) (map[string]Bundle, error) {
	out := map[string]Bundle{}
	cache := map[string]Object{}
	for _, name := range names {
		inputs, e := l.Inputs(name)
		if e != nil {
			return nil, e
		}
		b := Bundle{Manifest: Manifest{Version: 1, Image: p.Image, Build: p.Build, Watchdog: p.Watchdog}, Objects: map[string]Object{}}
		for _, f := range inputs {
			if e = ctx.Err(); e != nil {
				return nil, e
			}
			o, ok := cache[f.Local]
			if !ok {
				o, e = l.hash(f.Local, io.Discard)
				if e != nil {
					return nil, e
				}
				cache[f.Local] = o
			}
			b.Manifest.Files = append(b.Manifest.Files, Entry{f.Name, o.Digest})
			b.Objects[o.Digest] = o
		}
		data, e := json.Marshal(b.Manifest)
		if e != nil {
			return nil, e
		}
		if len(data) > 2<<20 {
			return nil, fmt.Errorf("%s: manifest larger than 2 MiB", name)
		}
		b.ID = fmt.Sprintf("%x", sha256.Sum256(data))
		out[name] = b
	}
	return out, nil
}
