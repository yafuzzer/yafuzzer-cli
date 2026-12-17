package contexts

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/yafuzzer/yafuzzer-cli/internal/config"
	"github.com/yafuzzer/yafuzzer-cli/internal/transport"
)

type Store struct {
	Dir      string
	Settings Settings
	Profiles map[string]Profile
}

func read(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("corrupt configuration %s: %w", path, err)
	}
	return nil
}
func write(path string, data any) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err = json.NewEncoder(f).Encode(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func Load() (Store, error) {
	dir, err := config.Directory()
	s := Store{Dir: dir, Settings: Defaults(), Profiles: map[string]Profile{"default": Default()}}
	if err != nil {
		return s, err
	}
	if err = read(filepath.Join(dir, "config.json"), &s.Settings); err != nil && !errors.Is(err, os.ErrNotExist) {
		return s, err
	}
	if s.Settings.Version != 1 || !transport.ValidName(s.Settings.Current) || (s.Settings.Output != "table" && s.Settings.Output != "json") {
		return s, errors.New("invalid config.json")
	}
	entries, err := os.ReadDir(filepath.Join(dir, "contexts"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return s, err
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		var p Profile
		if err = read(filepath.Join(dir, "contexts", e.Name()), &p); err != nil {
			return s, err
		}
		if !transport.ValidName(p.Name) || p.Name == "default" || p.Name+".json" != e.Name() {
			return s, errors.New("invalid context file")
		}
		if _, err = transport.Parse(p.Host); err != nil {
			return s, err
		}
		s.Profiles[p.Name] = p
	}
	return s, nil
}
func Save(action string, p Profile, description bool) error {
	if !transport.ValidName(p.Name) {
		return errors.New("invalid context name")
	}
	dir, err := config.Directory()
	if err != nil {
		return err
	}
	for _, path := range []string{dir, filepath.Join(dir, "contexts")} {
		if err = config.Ensure(path); err != nil {
			return err
		}
	}
	lock, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	s, err := Load()
	if err != nil {
		return err
	}
	old, exists := s.Profiles[p.Name]
	if action != "create" && !exists {
		return fmt.Errorf("unknown context %q", p.Name)
	}
	if action == "use" {
		s.Settings.Current = p.Name
		return write(filepath.Join(dir, "config.json"), s.Settings)
	}
	if p.Name == "default" {
		return errors.New("default is built in")
	}
	path := filepath.Join(dir, "contexts", p.Name+".json")
	switch action {
	case "create":
		if exists {
			return errors.New("context already exists")
		}
	case "update":
		if p.Host == "" {
			p.Host = old.Host
		}
		if !description {
			p.Description = old.Description
		}
	case "rm":
		if p.Name == s.Settings.Current || p.Name == os.Getenv("YAF_CONTEXT") {
			return errors.New("switch context before removal")
		}
		return os.Remove(path)
	default:
		return errors.New("unknown action")
	}
	if _, err = transport.Parse(p.Host); err != nil {
		return err
	}
	return write(path, p)
}
