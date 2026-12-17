// Package version records the metadata injected by packaging.
package version

import "runtime"

var Version = "dev"
var Commit = "unknown"

func Info() map[string]string {
	return map[string]string{"version": Version, "commit": Commit, "platform": runtime.GOOS + "/" + runtime.GOARCH}
}
