// Package version exposes release and source metadata for this binary.
package version

import (
	"runtime"
	"runtime/debug"
)

// Version and Commit can be supplied independently with -ldflags -X.
var Version = "dev"
var Commit string

func init() {
	if Commit != "" {
		return
	}
	info, _ := debug.ReadBuildInfo()
	Commit = revision(info)
}

func revision(info *debug.BuildInfo) string {
	var vcs, rev string
	var dirty bool
	if info != nil {
		for _, setting := range info.Settings {
			switch setting.Key {
			case "vcs":
				vcs = setting.Value
			case "vcs.revision":
				rev = setting.Value
			case "vcs.modified":
				dirty = setting.Value == "true"
			}
		}
	}
	if vcs != "git" || rev == "" {
		return "unknown"
	}
	if dirty {
		return rev + "-dirty"
	}
	return rev
}

func Info() map[string]string {
	return map[string]string{"version": Version, "commit": Commit, "platform": runtime.GOOS + "/" + runtime.GOARCH}
}
