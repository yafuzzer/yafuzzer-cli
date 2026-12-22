package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const Filename = "yafuzzer.toml"

type Local struct {
	Config
	Root string
}

// InvalidConfig identifies parse failures on regular files only. Recovery must
// never bypass permissions or replace a symlink.
type InvalidConfig struct {
	Path string
	Data []byte
	Err  error
}

func (e *InvalidConfig) Error() string { return fmt.Sprintf("%s: %v", e.Path, e.Err) }
func (e *InvalidConfig) Unwrap() error { return e.Err }

var ErrMissing = errors.New("no yafuzzer.toml found, run yaf init")

func Load() (Local, error) {
	dir, e := os.Getwd()
	if e != nil {
		return Local{}, e
	}
	for {
		path := filepath.Join(dir, Filename)
		info, err := os.Lstat(path)
		if err == nil {
			if !info.Mode().IsRegular() {
				return Local{}, fmt.Errorf("%s must be a regular file", path)
			}
			data, e := os.ReadFile(path)
			if e != nil {
				return Local{}, e
			}
			c, e := Parse(string(data))
			if e != nil {
				return Local{}, &InvalidConfig{path, data, e}
			}
			return Local{c, dir}, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return Local{}, err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Local{}, ErrMissing
		}
		dir = parent
	}
}
func relative(path string) error {
	if !fs.ValidPath(path) || path == "." || strings.ContainsAny(path, "\\\x00") {
		return fmt.Errorf("expected a relative project path, got %q", path)
	}
	return nil
}
