// Package output implements terminal and machine-readable rendering.
package output

import (
	"io"
	"os"
)

func Terminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	i, err := f.Stat()
	return err == nil && i.Mode()&os.ModeCharDevice != 0 && os.Getenv("TERM") != "dumb"
}
func Heading(w io.Writer, s string, disable bool) string {
	_, off := os.LookupEnv("NO_COLOR")
	if disable || off || !Terminal(w) {
		return s
	}
	return "\033[1m" + s + "\033[0m"
}
