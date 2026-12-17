// Package config locates private, per-user CLI state.
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

func Directory() (string, error) {
	dir := os.Getenv("YAF_CONFIG")
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(base, "yafuzzer")
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("YAF_CONFIG must be absolute")
	}
	return dir, nil
}
func Ensure(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	i, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !i.IsDir() || i.Mode().Perm()&0077 != 0 {
		return fmt.Errorf("%s must be a private directory (0700)", dir)
	}
	return nil
}
