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
	Previous        *client.Lock      `json:"previous_lock,omitempty"`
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
	return l.resolveScope(ctx, c, id, update, "")
}
func (l Local) resolveScope(ctx context.Context, c *client.Client, id string, update bool, scope string) (*EnvironmentPlan, error) {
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
	old, e := l.readLock()
	if e != nil {
		return nil, e
	}
	if old == nil {
		old = p.Current.Lock
	}
	p.Previous = old
	var req any = in
	if scope != "" || old != nil && old.Version == 3 {
		req = struct {
			client.Input
			Previous *client.Lock `json:"previous,omitempty"`
			Scope    string       `json:"scope,omitempty"`
		}{in, old, scope}
	}
	if e = c.Write(ctx, "POST", client.Path("environments", "resolve"), req, &p.Next); e != nil {
		return nil, e
	}
	next := p.Next.Lock
	data, e := json.Marshal(next)
	if e != nil || !supportedLock(next) || !reflect.DeepEqual(in, next.Input) || fmt.Sprintf("%x", sha256.Sum256(data)) != p.Next.Digest {
		return nil, fmt.Errorf("invalid environment resolution")
	}
	p.Changed = p.Current.Digest != p.Next.Digest
	p.Full = p.Changed || p.Resources != p.Current.Resources
	if old != nil {
		p.Update = baseChanged(*old, next) || !reflect.DeepEqual(old.Inventory, next.Inventory)
		for name, v := range old.Packages {
			if n, ok := next.Packages[name]; ok && n != v {
				p.Update = true
			}
		}
	}
	if !update && old != nil && (p.Update || reflect.DeepEqual(old.Input, next.Input) && !reflect.DeepEqual(*old, next)) {
		return nil, fmt.Errorf("locked environment differs from the server, inspect yaf update --dry-run before updating")
	}
	return p, nil
}

func supportedLock(l client.Lock) bool {
	if l.Version == 3 {
		return l.Format == 1 && l.Contract == 1 && l.BaseVersion != "" && (l.Architecture == "amd64" || l.Architecture == "arm64") && (l.Source == "ghcr" || l.Source == "local")
	}
	return l.Format == 1 && (l.Version == 0 && l.Architecture == "" && l.Inventory == nil && l.Source == "" || l.Version == 2 && (l.Architecture == "amd64" || l.Architecture == "arm64") && l.Source == "debian" && len(l.Inventory) > 0)
}
func baseChanged(old, next client.Lock) bool {
	return old.Base != next.Base || old.Builder != next.Builder || (old.Version != 3 && old.Image != next.Image) || old.BaseVersion != next.BaseVersion || old.Watchdog != next.Watchdog || old.Version != next.Version || old.Architecture != next.Architecture || old.Source != next.Source || old.Profile.Language == next.Profile.Language && !reflect.DeepEqual(old.Profile, next.Profile)
}

func (l Local) Update(ctx context.Context, c *client.Client, baseOnly, packagesOnly, dry bool) (*EnvironmentPlan, error) {
	if l.Version < 2 {
		return nil, fmt.Errorf("update requires version 2 or 3 of yafuzzer.toml")
	}
	if baseOnly && packagesOnly {
		return nil, fmt.Errorf("choose one update scope")
	}
	remote, err := c.Lookup(ctx, l.Project.Name)
	if err != nil {
		return nil, err
	}
	scope := "all"
	if baseOnly {
		scope = "base"
	} else if packagesOnly {
		scope = "packages"
	}
	p, err := l.resolveScope(ctx, c, remote.ID, true, scope)
	if err != nil {
		return nil, err
	}
	old := p.Previous
	next := p.Next.Lock
	if old == nil && (baseOnly || packagesOnly) {
		return nil, fmt.Errorf("create the initial lock with an unrestricted update")
	}
	if packagesOnly && baseChanged(*old, next) {
		return nil, fmt.Errorf("package update would change the locked base")
	}
	if baseOnly && (!reflect.DeepEqual(old.Packages, next.Packages) || !reflect.DeepEqual(old.Inventory, next.Inventory) || !reflect.DeepEqual(old.Resolved, next.Resolved)) {
		return nil, fmt.Errorf("base update would change locked packages")
	}
	if !dry {
		if err = l.UpdateLock(next); err != nil {
			return nil, err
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
	if d.Decode(&lock) != nil || d.Decode(new(any)) != io.EOF || !supportedLock(lock) || lock.Image == "" || lock.Profile.Language == "" {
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

// EnsureEnvironment repairs a lost image without creating a duplicate revision.
func (p Plan) EnsureEnvironment(ctx context.Context, c *client.Client) error {
	if p.local.Version == 3 {
		var rev Revision
		return c.PublishRevision(ctx, p.projectID, map[string]any{"head": p.Revision, "verify_only": true, "message": "Verify current build"}, &rev, p.Progress)
	}
	if p.Environment == nil || p.Environment.Next.Cached || p.Environment.Next.Lock.Version != 3 {
		return nil
	}
	var snapshot client.Snapshot
	if e := c.Write(ctx, "POST", client.Path("projects", p.projectID, "environment", "ensure"), map[string]string{"digest": p.Environment.Next.Digest}, &snapshot); e != nil {
		return e
	}
	if snapshot.Digest != p.Environment.Next.Digest {
		return fmt.Errorf("environment changed during repair")
	}
	return nil
}
