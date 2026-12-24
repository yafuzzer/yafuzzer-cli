package project

import (
	"bytes"
	"errors"
	"fmt"
	"go/version"
	"io"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"golang.org/x/mod/modfile"
)

const Lockfile = "yafuzzer.lock"

type Environment struct {
	Language     string `toml:"language,omitempty"`
	Version      string `toml:"version,omitempty"`
	Engine       string `toml:"engine"`
	Dependencies struct {
		System       []string  `toml:"system,omitempty"`
		Apt          []string  `toml:"apt,omitempty"`
		Repositories *[]string `toml:"repositories"`
	} `toml:"dependencies"`
}
type Resources struct {
	CPU    *int   `toml:"cpu"`
	Memory string `toml:"memory"`
}

var memory = regexp.MustCompile("^([1-9][0-9]{0,3})(MiB|GiB)$")
var dependency = regexp.MustCompile("^[a-z0-9][a-z0-9+.-]{0,62}$")
var debVersion = regexp.MustCompile("^[0-9][A-Za-z0-9.+:~-]{0,159}$")
var languageVersion = regexp.MustCompile("^[0-9]{1,3}([.][0-9]{1,3}){0,2}$")

func (l Local) Limits() (client.Resources, error) {
	r := client.Resources{CPU: 2, Memory: 32}
	if l.Resources == nil {
		return r, nil
	}
	if cpu := l.Resources.CPU; cpu != nil {
		if *cpu < 1 || *cpu > 2 {
			return r, fmt.Errorf("resources.cpu must be 1 or 2")
		}
		r.CPU = *cpu
	}
	if s := l.Resources.Memory; s != "" {
		p := memory.FindStringSubmatch(s)
		if p == nil {
			return r, fmt.Errorf("resources.memory requires MiB or GiB")
		}
		n, _ := strconv.Atoi(p[1])
		if p[2] == "GiB" {
			n *= 1024
		}
		if n < 16 {
			return r, fmt.Errorf("resources.memory must be at least 16MiB")
		}
		// A request is an upper bound; it cannot relax the control's 32 MiB cap.
		r.Memory = min(n, 32)
	}
	return r, nil
}

// Detect reads root manifests and declared sources only. No shell, package
// manager, CMake evaluation, or following symlinks.
func (l Local) Detect() (client.Input, error) {
	env := Environment{}
	if l.Environment != nil {
		env = *l.Environment
	}
	in := client.Input{Language: env.Language, Version: env.Version, Engine: env.Engine, System: append([]string(nil), env.Dependencies.System...)}
	if _, err := l.Limits(); err != nil {
		return in, err
	}
	if in.Engine == "" {
		in.Engine = "control"
	}
	if l.Version == 3 {
		in.Language = "cpp"
	} else if in.Engine != "control" {
		return in, fmt.Errorf("unsupported engine %q", in.Engine)
	}
	if in.Version != "" && !languageVersion.MatchString(in.Version) {
		return in, fmt.Errorf("invalid language version")
	}
	in.Apt = append([]string(nil), env.Dependencies.Apt...)
	if len(in.Apt) > 0 && len(in.System) > 0 {
		return in, fmt.Errorf("choose either apt or system dependencies")
	}
	if selected := env.Dependencies.Repositories; selected != nil {
		repos := append([]string{}, (*selected)...)
		sort.Strings(repos)
		for i, n := range repos {
			if !ValidName(n) || i > 0 && n == repos[i-1] {
				return in, fmt.Errorf("invalid or duplicate repository %q", n)
			}
		}
		in.Repositories = &repos
	}
	sort.Strings(in.Apt)
	seen := map[string]bool{}
	for _, spec := range in.Apt {
		name, v, pinned := strings.Cut(spec, "=")
		if !dependency.MatchString(name) || seen[name] || pinned && !debVersion.MatchString(v) {
			return in, fmt.Errorf("invalid or duplicate apt dependency %q", spec)
		}
		seen[name] = true
	}
	sort.Strings(in.System)
	for i, p := range in.System {
		if !dependency.MatchString(p) || i > 0 && in.System[i-1] == p {
			return in, fmt.Errorf("invalid or duplicate system dependency %q", p)
		}
	}
	inputs, err := l.inputs(Target{})
	if err != nil {
		return in, err
	}
	if l.Version == 3 {
		for _, f := range inputs {
			if f.Name == "source/Makefile" {
				return in, nil
			}
		}
		return in, fmt.Errorf("expected a regular Makefile at project root")
	}
	candidates := map[string]string{"go.mod": "go", "go.sum": "go", "CMakeLists.txt": "cpp", "vcpkg.json": "cpp", "conanfile.txt": "cpp", "conan.lock": "cpp"}
	files := map[string]string{}
	for file, lang := range candidates {
		files[file] = lang
	}
	langs := map[string]bool{}
	for _, f := range inputs {
		if !strings.HasPrefix(f.Name, "source/") {
			continue
		}
		if lang := candidates[path.Base(f.Local)]; lang != "" {
			files[f.Local] = lang
		}
		switch strings.ToLower(path.Ext(f.Local)) {
		case ".go":
			langs["go"] = true
		case ".c", ".cc", ".cpp", ".cxx", ".hpp", ".hxx", ".h":
			langs["cpp"] = true
		}
	}
	var minimum string
	for file, lang := range files {
		var dst io.Writer = io.Discard
		var buf bytes.Buffer
		limit := MaxObject
		if path.Base(file) == "go.mod" {
			limit = 1 << 20
			dst = &buf
		}
		obj, e := l.hashLimit(file, dst, limit)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			return in, e
		}
		if in.Manifests == nil {
			in.Manifests = map[string]string{}
		}
		in.Manifests[file] = obj.Digest
		langs[lang] = true
		if dst == &buf {
			m, e := modfile.Parse(file, buf.Bytes(), nil)
			if e != nil {
				return in, e
			}
			if m.Module == nil {
				return in, fmt.Errorf("%s: missing module declaration", file)
			}
			if m.Go != nil && version.Compare("go"+m.Go.Version, "go"+minimum) > 0 {
				minimum = m.Go.Version
			}
		}
	}
	switch in.Language {
	case "", "auto":
		if len(langs) > 1 {
			return in, fmt.Errorf("mixed sources: set environment.language to go or cpp")
		}
		in.Language = "control"
		for lang := range langs {
			in.Language = lang
		}
	case "c", "c++":
		in.Language = "cpp"
	case "control", "go", "cpp":
	default:
		return in, fmt.Errorf("unknown language %q", in.Language)
	}
	if in.Language == "go" {
		if in.Version == "" {
			in.Version = minimum
		}
		if minimum != "" && version.Compare("go"+in.Version, "go"+minimum) < 0 {
			return in, fmt.Errorf("go.mod requires Go %s or newer", minimum)
		}
	}
	return in, nil
}
