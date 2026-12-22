package project

import (
	"fmt"
	"os"
	"path"
	"sort"
	"strings"
	"syscall"
)

type Input struct{ Name, Local string }

// Open each path component relative to the preceding directory descriptor.
// O_NOFOLLOW also protects the later upload if a path has been replaced.
func (l Local) open(rel string) (*os.File, error) {
	if e := relative(rel); e != nil {
		return nil, e
	}
	dir, e := os.Open(l.Root)
	if e != nil {
		return nil, e
	}
	parts := strings.Split(rel, "/")
	for i, p := range parts {
		flags := syscall.O_NOFOLLOW | syscall.O_CLOEXEC | syscall.O_NONBLOCK | syscall.O_RDONLY
		if i < len(parts)-1 {
			flags |= syscall.O_DIRECTORY
		}
		fd, err := syscall.Openat(int(dir.Fd()), p, flags, 0)
		dir.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", rel, err)
		}
		dir = os.NewFile(uintptr(fd), rel)
	}
	return dir, nil
}

func (l Local) Inputs(target string) ([]Input, error) {
	t, ok := l.Targets[target]
	if !ok {
		return nil, fmt.Errorf("unknown target %q", target)
	}
	return l.inputs(t)
}

func (l Local) inputs(t Target) ([]Input, error) {
	seen := map[string]bool{}
	var list []Input
	var walk func(string, string) error
	walk = func(rel, kind string) error {
		f, e := l.open(rel)
		if e != nil {
			return e
		}
		info, e := f.Stat()
		if e != nil {
			f.Close()
			return e
		}
		if info.IsDir() {
			if kind == "dictionary" {
				f.Close()
				return fmt.Errorf("expected dictionary file: %s", rel)
			}
			entries, e := f.ReadDir(-1)
			f.Close()
			if e != nil {
				return e
			}
			for _, entry := range entries {
				if entry.Type()&os.ModeSymlink != 0 {
					return fmt.Errorf("symlink rejected: %s/%s", rel, entry.Name())
				}
				if e = walk(path.Join(rel, entry.Name()), kind); e != nil {
					return e
				}
			}
			return nil
		}
		f.Close()
		if !info.Mode().IsRegular() || rel == Filename || strings.HasPrefix(rel, ".yafuzzer.toml.broken-") || (l.Version == 2 && rel == Lockfile) {
			return fmt.Errorf("unsupported input: %s", rel)
		}
		name := kind + "/" + rel
		if seen[name] {
			return fmt.Errorf("duplicate input %s", name)
		}
		seen[name] = true
		list = append(list, Input{name, rel})
		return nil
	}
	for _, p := range l.Project.Sources {
		if e := walk(p, "source"); e != nil {
			return nil, e
		}
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("no source files")
	}
	if t.Corpus != "" {
		if e := walk(t.Corpus, "corpus"); e != nil {
			return nil, e
		}
	}
	if t.Dictionary != "" {
		if e := walk(t.Dictionary, "dictionary"); e != nil {
			return nil, e
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	return list, nil
}
