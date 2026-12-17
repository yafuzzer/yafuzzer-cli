package project

import (
	"fmt"
	"sort"
	"time"
)

func Seconds(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	d, e := time.ParseDuration(value)
	if e != nil || d < 0 || d%time.Second != 0 || d > 365*24*time.Hour {
		return 0, fmt.Errorf("expected a duration in whole seconds from 0 to 365 days, got %q", value)
	}
	return int(d / time.Second), nil
}
func (c Config) Names(selected string) ([]string, error) {
	var out []string
	for _, p := range c.Project.Sources {
		if e := relative(p); e != nil {
			return nil, e
		}
	}
	for n, v := range c.Targets {
		if _, e := Seconds(v.Limit); e != nil {
			return nil, fmt.Errorf("%s: %w", n, e)
		}
		for _, p := range []string{v.Corpus, v.Dictionary} {
			if p != "" {
				if e := relative(p); e != nil {
					return nil, e
				}
			}
		}
		if selected == "" || n == selected {
			out = append(out, n)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("unknown target %q", selected)
	}
	sort.Strings(out)
	return out, nil
}
