package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BurntSushi/toml"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

func asMap(a any) record { b, _ := json.Marshal(a); var m record; _ = json.Unmarshal(b, &m); return m }
func compare(out record, prefix string, a, b record) {
	for k, v := range a {
		w, ok := b[k]
		if ok && reflect.DeepEqual(v, w) {
			continue
		}
		x, xok := v.(record)
		y, yok := w.(record)
		if xok && yok {
			compare(out, prefix+k+".", x, y)
		} else {
			out[prefix+k] = record{"before": v, "after": w}
		}
	}
	for k, v := range b {
		if _, ok := a[k]; !ok {
			out[prefix+k] = record{"after": v}
		}
	}
}
func (f flags) revision(s session, p client.Project, a []string) error {
	path := client.Path("projects", p.ID, "revisions")
	get := func(ref string) (record, error) {
		if ref != "head" {
			n, e := revisionNumber(ref)
			if e != nil {
				return nil, e
			}
			ref = fmt.Sprint(n)
		}
		var v record
		e := s.Read(s.Context, path+"/"+ref, &v)
		return v, e
	}
	ref := "head"
	if len(a) > 1 {
		ref = a[1]
	}
	v, e := get(ref)
	if a[0] == "status" && ref == "head" && errorsx.Code(e) == 4 {
		return s.detail(client.Path("projects", p.ID))
	}
	if e != nil {
		return e
	}
	switch a[0] {
	case "status":
		v["project"] = p.Name
		return s.Show(v)
	case "diff":
		other := "head"
		if len(a) == 3 {
			other = a[2]
		}
		b, e := get(other)
		if e != nil {
			return e
		}
		delta := record{}
		for _, r := range []record{v, b} {
			delete(r, "created")
			delete(r, "number")
			delete(r, "message")
			delete(r, "restored_from")
			if env, ok := r["environment"].(record); ok {
				delete(env, "generation")
				delete(env, "revision")
			}
			byName := record{}
			if list, ok := r["targets"].([]any); ok {
				for _, entry := range list {
					t := entry.(record)
					byName[field(t, "target")] = t["state_id"]
				}
			}
			r["targets"] = byName
		}
		compare(delta, "", v, b)
		return s.Show(delta)
	}
	var rev project.Revision
	data, _ := json.Marshal(v)
	if e = json.Unmarshal(data, &rev); e != nil {
		return e
	}
	if rev.Config.Project.Name != p.Name {
		return errorsx.New(6, "project name mismatch")
	}
	l, e := project.Load()
	if errors.Is(e, project.ErrMissing) {
		l.Root, e = os.Getwd()
	} else if e == nil && l.Project.Name != p.Name {
		return errorsx.New(6, "local project mismatch")
	}
	if e != nil {
		return e
	}
	restore := a[0] == "restore"
	buf, conflicts, e := f.configuration(l, rev.Config, restore)
	if e != nil {
		return e
	}
	if f.dry {
		return s.Show(record{"config": string(buf), "conflicts": conflicts})
	}
	if len(conflicts) > 0 && !f.ours && !f.theirs {
		return errorsx.New(6, "configuration conflict: %s", strings.Join(conflicts, ", "))
	}
	name := filepath.Join(l.Root, project.Filename)
	tmp, e := os.CreateTemp(l.Root, ".yaf-pull-*")
	if e != nil {
		return e
	}
	defer os.Remove(tmp.Name())
	_, e = tmp.Write(buf)
	if closeErr := tmp.Close(); e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	if restore {
		head, e := get("head")
		if e != nil {
			return e
		}
		msg := f.message
		if msg == "" {
			msg = "Restored from " + ref
		}
		var restored project.Revision
		if e = s.Write(s.Context, "POST", path, record{"head": head["number"], "restored_from": rev.Number, "message": msg}, &restored); e != nil {
			return e
		}
		rev = restored
		fmt.Fprintln(os.Stderr, "yaf: warning: local sources unchanged, review yaf apply --dry-run")
	}
	if e = os.Rename(tmp.Name(), name); e != nil {
		return fmt.Errorf("local write failed after reading r%d, retry pull --overwrite: %w", rev.Number, e)
	}
	if rev.Environment.Lock != nil && (restore || f.overwrite || l.Version == 0) {
		if e = l.UpdateLock(*rev.Environment.Lock); e != nil {
			return e
		}
	}
	return s.Show(record{"project": p.Name, "revision": rev.Number, "file": name})
}
func (f flags) configuration(l project.Local, cfg project.Config, restore bool) ([]byte, []string, error) {
	var buf bytes.Buffer
	cfg.Context = l.Context
	if e := toml.NewEncoder(&buf).Encode(cfg); e != nil {
		return nil, nil, e
	}
	var conflicts []string
	if l.Version != 0 && !restore && !f.overwrite {
		var local, remote record
		if _, e := toml.DecodeFile(filepath.Join(l.Root, project.Filename), &local); e != nil {
			return nil, nil, e
		}
		if _, e := toml.Decode(buf.String(), &remote); e != nil {
			return nil, nil, e
		}
		var merge func(record, record, string)
		merge = func(x, y record, prefix string) {
			for k, v := range y {
				old, ok := x[k]
				if !ok {
					x[k] = v
					continue
				}
				if a, ok := old.(record); ok {
					if b, ok := v.(record); ok {
						merge(a, b, prefix+k+".")
						continue
					}
				}
				if !reflect.DeepEqual(old, v) {
					conflicts = append(conflicts, prefix+k)
					if f.theirs {
						x[k] = v
					}
				}
			}
		}
		merge(local, remote, "")
		sort.Strings(conflicts)
		buf.Reset()
		if e := toml.NewEncoder(&buf).Encode(local); e != nil {
			return nil, nil, e
		}
	}
	_, e := project.Parse(buf.String())
	return buf.Bytes(), conflicts, e
}
