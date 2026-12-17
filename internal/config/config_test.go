package config

import (
	"path/filepath"
	"testing"
)

func TestLocation(t *testing.T) {
	base := t.TempDir()
	t.Setenv("YAF_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", base)
	dir, err := Directory()
	if err != nil || dir != filepath.Join(base, "yafuzzer") || Ensure(dir) != nil {
		t.Fatal(dir, err)
	}
	t.Setenv("YAF_CONFIG", "relative")
	if _, err := Directory(); err == nil {
		t.Fatal("relative config")
	}
}
