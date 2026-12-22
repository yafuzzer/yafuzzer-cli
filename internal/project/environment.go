package project

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

type EnvironmentPlan struct {
	Current         client.Snapshot   `json:"current"`
	Next            client.Resolution `json:"next"`
	Resources       client.Resources  `json:"resources"`
	RequestedMemory string            `json:"requested_memory,omitempty"`
	Changed         bool              `json:"revision_change"`
	Full            bool              `json:"requires_full_apply"`
	Update          bool              `json:"requires_lock_update"`
	Partial         bool              `json:"partial"`
}

func (l Local) Resolve(ctx context.Context, c *client.Client, id string, update bool) (*EnvironmentPlan, error) {
	in, e := l.Detect()
	if e != nil {
		return nil, e
	}
	p := new(EnvironmentPlan)
	p.Resources, e = l.Limits()
	if e != nil {
		return nil, e
	}
	if l.Resources != nil {
		p.RequestedMemory = l.Resources.Memory
	}
	p.Current, e = c.Environment(ctx, id)
	if e != nil {
		return nil, e
	}
	if e = c.Write(ctx, "POST", client.Path("environments", "resolve"), in, &p.Next); e != nil {
		return nil, e
	}
	next := p.Next.Lock
	data, e := json.Marshal(next)
	if e != nil || next.Format != 1 || !reflect.DeepEqual(in, next.Input) || fmt.Sprintf("%x", sha256.Sum256(data)) != p.Next.Digest {
		return nil, fmt.Errorf("invalid environment resolution")
	}
	p.Changed = p.Current.Digest != p.Next.Digest
	p.Full = p.Changed || p.Resources != p.Current.Resources
	old, e := l.readLock()
	if e != nil && !update {
		return nil, e
	}
	if old != nil {
		p.Update = old.Base != next.Base || old.Builder != next.Builder || old.Image != next.Image || old.Watchdog != next.Watchdog ||
			old.Profile.Language == next.Profile.Language && !reflect.DeepEqual(old.Profile, next.Profile)
		for name, v := range old.Packages {
			if n, ok := next.Packages[name]; ok && n != v {
				p.Update = true
			}
		}
	}
	return p, nil
}

func (l Local) readLock() (*client.Lock, error) {
	f, e := l.open(Lockfile)
	if errors.Is(e, os.ErrNotExist) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
		return nil, fmt.Errorf("expected a regular %s under 1 MiB", Lockfile)
	}
	d := json.NewDecoder(io.LimitReader(f, 1<<20))
	d.DisallowUnknownFields()
	var lock client.Lock
	if d.Decode(&lock) != nil || d.Decode(new(any)) != io.EOF || lock.Format != 1 || lock.Image == "" || lock.Profile.Language == "" {
		return nil, fmt.Errorf("invalid %s, review and move aside the invalid lock before applying", Lockfile)
	}
	return &lock, nil
}

// Stage locally before publishing. A failed transfer or revision conflict must
// not replace the previous lock. Rename only after the server acknowledges.
func (l Local) StageLock(lock client.Lock) (string, error) {
	path := filepath.Join(l.Root, Lockfile)
	st, e := os.Lstat(path)
	if e == nil && !st.Mode().IsRegular() {
		return "", fmt.Errorf("refusing non-regular %s", path)
	}
	if e != nil && !errors.Is(e, os.ErrNotExist) {
		return "", e
	}
	f, e := os.CreateTemp(l.Root, ".yafuzzer-lock-*")
	if e != nil {
		return "", e
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	e = enc.Encode(lock)
	if closeErr := f.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		os.Remove(f.Name())
		return "", e
	}
	return f.Name(), nil
}

func (l Local) UpdateLock(lock client.Lock) error {
	tmp, e := l.StageLock(lock)
	if e != nil {
		return e
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, filepath.Join(l.Root, Lockfile))
}
