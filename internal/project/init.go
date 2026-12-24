package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

func Init() error {
	dir, e := os.Getwd()
	if e != nil {
		return e
	}
	name := filepath.Base(dir)
	if !valid(name) {
		name = "example"
	}
	f, e := os.OpenFile(Filename, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if e != nil {
		return fmt.Errorf("create template: %w", e)
	}
	c := Config{Version: 3, Build: &Build{System: "make"}, Environment: &Environment{Engine: "libfuzzer"}, Project: Project{name, []string{"Makefile", "src"}}, Targets: map[string]Target{"demo": {}}}
	if e = toml.NewEncoder(f).Encode(c); e != nil {
		f.Close()
		return e
	}
	return f.Close()
}
