// Package project reads user-maintained project definitions.
package project

import (
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

type Target struct {
	Corpus     string `toml:"corpus"`
	Dictionary string `toml:"dictionary"`
	Limit      string `toml:"limit"`
}
type Project struct {
	Name    string   `toml:"name"`
	Sources []string `toml:"sources"`
}
type Config struct {
	Environment *Environment      `toml:"environment,omitempty"`
	Resources   *Resources        `toml:"resources,omitempty"`
	Version     int               `toml:"version"`
	Project     Project           `toml:"project"`
	Targets     map[string]Target `toml:"targets"`
}

func valid(s string) bool {
	return len(s) > 0 && len(s) <= 128 && strings.TrimSpace(s) == s && s != "." && s != ".." && !strings.ContainsAny(s, "/\x00\n\r")
}
func Parse(data string) (Config, error) {
	var c Config
	meta, e := toml.Decode(data, &c)
	if e != nil {
		return c, e
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return c, fmt.Errorf("unknown setting %s", unknown[0])
	}
	if c.Version == 1 && (c.Environment != nil || c.Resources != nil) {
		return c, fmt.Errorf("environment and resources require version = 2")
	}
	if c.Version != 1 && c.Version != 2 || !valid(c.Project.Name) || len(c.Project.Sources) == 0 || len(c.Targets) == 0 {
		return c, fmt.Errorf("expected version 1 or 2, project name, sources and at least one target")
	}
	for name := range c.Targets {
		if !valid(name) {
			return c, fmt.Errorf("invalid target %q", name)
		}
	}
	return c, nil
}
