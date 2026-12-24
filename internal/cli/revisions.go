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
	var broken *project.InvalidConfig
	if e != nil {
		if !f.overwrite || !errors.As(e, &broken) {
			return e
		}
		l.Root = filepath.Dir(broken.Path)
		l.Context = recoveryContext(broken.Data)
	}
	name := filepath.Join(l.Root, project.Filename)
	var original []byte
	if broken != nil {
		original = broken.Data
	} else if l.Version != 0 {
		original, e = os.ReadFile(name)
		if e != nil {
			return e
		}
		parsed, err := project.Parse(string(original))
		if err != nil || !reflect.DeepEqual(parsed, l.Config) {
			return errorsx.New(6, "local configuration changed, retry pull")
		}
	}
	restore := a[0] == "restore"
	buf, conflicts, e := f.configuration(l, rev.Config, restore, original)
	if e != nil {
		return e
	}
	lockPath := filepath.Join(l.Root, project.Lockfile)
	var originalLock []byte
	writeLock := false
	if rev.Environment.Lock != nil {
		if info, err := os.Lstat(lockPath); err == nil {
			if !info.Mode().IsRegular() || info.Size() > 1<<20 {
				return fmt.Errorf("invalid lock path or size")
			}
			originalLock, e = os.ReadFile(lockPath)
			if e != nil {
				return e
			}
			var old client.Lock
			writeLock = json.Unmarshal(originalLock, &old) != nil || !reflect.DeepEqual(old, *rev.Environment.Lock)
			if writeLock && !restore && !f.overwrite && !f.theirs {
				conflicts = append(conflicts, project.Lockfile)
				if f.ours {
					writeLock = false
				}
			}
		} else if errors.Is(err, os.ErrNotExist) {
			writeLock = true
		} else {
			return err
		}
	}
	if f.dry {
		return s.Show(record{"config": string(buf), "conflicts": conflicts, "lock_changed": writeLock})
	}
	if len(conflicts) > 0 && !f.ours && !f.theirs {
		return errorsx.New(6, "configuration conflict: %s", strings.Join(conflicts, ", "))
	}
	if !restore && !f.overwrite && !f.theirs && !writeLock && bytes.Equal(original, buf) {
		return s.Show(record{"project": p.Name, "revision": rev.Number, "file": name})
	}
	lockTemp := ""
	if writeLock {
		lockTemp, e = l.StageLock(*rev.Environment.Lock)
		if e != nil {
			return e
		}
		defer os.Remove(lockTemp)
	}
	if broken != nil {
		backup, e := os.CreateTemp(l.Root, ".yafuzzer.toml.broken-*")
		if e != nil {
			return e
		}
		_, e = backup.Write(original)
		if closeErr := backup.Close(); e == nil {
			e = closeErr
		}
		if e != nil {
			return e
		}
		fmt.Fprintf(os.Stderr, "yaf: original TOML saved to %q\n", backup.Name())
	}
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
	if !sameConfig(name, original) || writeLock && !sameConfig(lockPath, originalLock) {
		return errorsx.New(6, "local configuration changed, retry pull")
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
		request := record{"head": head["number"], "restored_from": rev.Number, "message": msg}
		if f.acceptRebuild {
			request["accept_rebuild"] = true
		}
		if f.verbose && !s.Quiet {
			s.Context = client.WithActionLog(s.Context, os.Stderr)
		}
		if e = s.PublishRevision(s.Context, p.ID, request, &restored, actionProgress(os.Stderr, "restore", p.Name, s.Quiet)); e != nil {
			return e
		}
		rev = restored
		fmt.Fprintln(os.Stderr, "yaf: warning: local sources unchanged, review yaf apply --dry-run")
	}
	if !sameConfig(name, original) || writeLock && !sameConfig(lockPath, originalLock) {
		return errorsx.New(6, "local configuration changed, server at r%d, review pull --dry-run", rev.Number)
	}
	if original == nil {
		e = os.Link(tmp.Name(), name)
	} else if !bytes.Equal(original, buf) {
		e = os.Rename(tmp.Name(), name)
	}
	if e != nil {
		return fmt.Errorf("local write failed after reading r%d, retry pull --overwrite: %w", rev.Number, e)
	}
	if lockTemp != "" {
		if e = os.Rename(lockTemp, filepath.Join(l.Root, project.Lockfile)); e != nil {
			return fmt.Errorf("local lock failed for r%d, retry pull --overwrite: %w", rev.Number, e)
		}
	}
	return s.Show(record{"project": p.Name, "revision": rev.Number, "file": name})
}
func (f flags) configuration(l project.Local, cfg project.Config, restore bool, original []byte) ([]byte, []string, error) {
	var buf bytes.Buffer
	cfg.Context = l.Context
	if e := toml.NewEncoder(&buf).Encode(cfg); e != nil {
		return nil, nil, e
	}
	var conflicts []string
	if l.Version != 0 && !restore && !f.overwrite {
		var local, remote record
		if _, e := toml.Decode(string(original), &local); e != nil {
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
				}
			}
		}
		for name := range l.Targets {
			if _, exists := cfg.Targets[name]; !exists {
				conflicts = append(conflicts, "targets."+name+" (local only)")
			}
		}
		merge(local, remote, "")
		if f.theirs {
			local = remote
		}
		sort.Strings(conflicts)
		buf.Reset()
		if e := toml.NewEncoder(&buf).Encode(local); e != nil {
			return nil, nil, e
		}
	}
	parsed, e := project.Parse(buf.String())
	if e != nil {
		return nil, nil, e
	}
	if l.Version != 0 && !f.overwrite {
		if reflect.DeepEqual(parsed, l.Config) {
			return original, conflicts, nil
		}
		b, e := keepComments(original, buf.Bytes())
		if e != nil {
			return nil, nil, e
		}
		return b, conflicts, nil
	}
	return buf.Bytes(), conflicts, nil
}
