package contexts

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestStore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "config")
	t.Setenv("YAF_CONFIG", dir)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Save("create", Profile{Name: fmt.Sprintf("host%d", i), Host: "ssh://lab"}, false); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	p := Profile{Name: "host1"}
	if Save("use", p, false) != nil || Save("rm", p, false) == nil || Save("rm", Default(), false) == nil {
		t.Fatal("unprotected")
	}
	s, err := Load()
	if err != nil || len(s.Profiles) != 9 || s.Settings.Current != p.Name {
		t.Fatal(s, err)
	}
	if err = os.WriteFile(filepath.Join(dir, "config.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if Save("use", Default(), false) == nil {
		t.Fatal("overwrote corrupt file")
	}
}
