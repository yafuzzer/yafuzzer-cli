// Package project reads user-maintained project definitions.
package project

import (
	"fmt"
	"regexp"
	"slices"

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
type Connection struct {
	Name     string `toml:"name"`
	Endpoint string `toml:"endpoint,omitempty"`
}
type Build struct {
	System string `toml:"system"`
}
type Config struct {
	Build       *Build            `toml:"build,omitempty" json:"Build,omitempty"`
	Context     *Connection       `toml:"context,omitempty" json:"-"`
	Environment *Environment      `toml:"environment,omitempty"`
	Resources   *Resources        `toml:"resources,omitempty"`
	Version     int               `toml:"version"`
	Project     Project           `toml:"project"`
	Targets     map[string]Target `toml:"targets"`
}

var namePattern = regexp.MustCompile("^[a-z0-9]([a-z0-9._-]{0,62}[a-z0-9])?$")

func ValidName(s string) bool { return namePattern.MatchString(s) }
func valid(s string) bool     { return ValidName(s) && s != "ls" }
func Parse(data string) (Config, error) {
	var c Config
	meta, e := toml.Decode(data, &c)
	if e != nil {
		return c, e
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return c, fmt.Errorf("unknown setting %s", unknown[0])
	}
	if c.Context != nil && !ValidName(c.Context.Name) {
		return c, fmt.Errorf("invalid context name")
	}
	if c.Version == 1 && (c.Environment != nil || c.Resources != nil) {
		return c, fmt.Errorf("environment and resources require version = 2")
	}
	if c.Version == 3 {
		if c.Build == nil || c.Build.System != "make" {
			return c, fmt.Errorf("expected [build] system = %q", "make")
		}
		if !slices.Contains(c.Project.Sources, "Makefile") {
			return c, fmt.Errorf("project.sources must explicitly include Makefile")
		}
		if c.Environment == nil || c.Environment.Engine != "libfuzzer" {
			return c, fmt.Errorf("expected [environment] engine = %q", "libfuzzer")
		}
		if meta.IsDefined("environment", "language") || meta.IsDefined("environment", "version") || meta.IsDefined("environment", "dependencies", "system") {
			return c, fmt.Errorf("version 3 derives the language from environment.engine and uses environment.dependencies.apt")
		}
	} else if c.Build != nil || c.Environment != nil && c.Environment.Engine == "libfuzzer" {
		return c, fmt.Errorf("project builds require version = 3")
	}
	if c.Version < 1 || c.Version > 3 || !valid(c.Project.Name) || len(c.Project.Sources) == 0 || len(c.Targets) == 0 {
		return c, fmt.Errorf("expected version 1, 2 or 3, project name, sources and at least one target")
	}
	for name := range c.Targets {
		if !valid(name) {
			return c, fmt.Errorf("invalid target %q", name)
		}
	}
	return c, nil
}
