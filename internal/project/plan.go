package project

import (
	"context"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"reflect"
	"sort"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

type Change struct {
	client.Selection
	Status string `json:"status"`
	Files  int    `json:"files"`
	Upload int64  `json:"upload_bytes"`
}
type Revision struct {
	Number      int64              `json:"number"`
	Config      Config             `json:"config"`
	Message     string             `json:"message"`
	Targets     []client.Selection `json:"targets"`
	Environment client.Snapshot    `json:"environment"`
}
type Summary struct {
	Revision    int64            `json:"revision"`
	Removed     []string         `json:"removed,omitempty"`
	Changed     bool             `json:"changed"`
	Message     string           `json:"message,omitempty"`
	Environment *EnvironmentPlan `json:"environment,omitempty"`
	Project     string           `json:"project"`
	Changes     []Change         `json:"targets"`
	Files       int              `json:"files"`
	Bytes       int64            `json:"bytes"`
	Unique      int              `json:"unique_objects"`
	Present     int              `json:"already_present"`
	Missing     int              `json:"missing_objects"`
	Upload      int64            `json:"upload_bytes"`
	Applied     bool             `json:"applied"`
}
type Plan struct {
	Progress func(int64, string)
	Summary
	local     Local
	projectID string
	bundles   map[string]Bundle
	missing   map[string]Object
	existing  map[string]client.Selection
}

func (l Local) Plan(ctx context.Context, c *client.Client, names []string) (Plan, error) {
	p := Plan{local: l, missing: map[string]Object{}}
	p.Project = l.Project.Name
	profile, e := c.Capabilities(ctx)
	if e != nil {
		return p, e
	}
	if profile.Revisions != "v1" {
		return p, fmt.Errorf("project revisions require yafd 0.3")
	}
	if l.Version == 2 {
		if e = profile.RequireEnvironment(); e != nil {
			return p, e
		}
	}
	p.bundles, e = l.Build(ctx, names, profile)
	if e != nil {
		return p, e
	}
	remote, e := c.Lookup(ctx, p.Project)
	if e != nil {
		return p, e
	}
	if remote.ID != "" && remote.Profile != profile.Profile {
		return p, fmt.Errorf("unsupported project profile %q", remote.Profile)
	}
	p.projectID = remote.ID
	var prev Revision
	if remote.ID != "" {
		e = c.Read(ctx, client.Path("projects", remote.ID, "revisions", "head"), &prev)
		if e != nil && errorsx.Code(e) != 4 {
			return p, e
		}
	}
	cfg := l.Config
	cfg.Context = nil
	p.Revision = prev.Number
	p.Changed = prev.Number == 0 || !reflect.DeepEqual(prev.Config, cfg)
	if l.Version == 2 {
		p.Environment, e = l.Resolve(ctx, c, remote.ID, false)
		if e != nil {
			return p, e
		}
		p.Environment.Partial = len(names) != len(l.Targets)
	}
	p.existing, e = c.Selections(ctx, remote.ID)
	if e != nil {
		return p, e
	}
	for name, sel := range p.existing {
		if _, ok := p.bundles[name]; !ok && sel.Revision > 0 {
			p.Removed = append(p.Removed, name)
		}
	}
	sort.Strings(p.Removed)
	p.Changed = p.Changed || len(p.Removed) > 0 || p.Environment != nil && p.Environment.Full
	unique := map[string]bool{}
	for _, name := range names {
		b := p.bundles[name]
		old := p.existing[name]
		limit, e := Seconds(l.Targets[name].Limit)
		if e != nil {
			return p, e
		}
		change := Change{Selection: client.Selection{Target: name, State: b.ID, Limit: limit, Revision: old.Revision}, Status: "modified", Files: len(b.Manifest.Files)}
		switch {
		case old.Revision == 0:
			change.Status = "new"
		case old == change.Selection:
			change.Status = "unchanged"
		}
		for _, f := range b.Manifest.Files {
			unique[f.Digest] = true
			p.Bytes += b.Objects[f.Digest].Size
		}
		change.Upload, e = b.Missing(ctx, c, p.missing)
		if e != nil {
			return p, e
		}
		p.Upload += change.Upload
		p.Files += change.Files
		p.Changed = p.Changed || change.Status != "unchanged"
		p.Changes = append(p.Changes, change)
	}
	p.Unique = len(unique)
	p.Missing = len(p.missing)
	p.Present = p.Unique - p.Missing
	return p, nil
}
