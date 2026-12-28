package project

import (
	"os"
	"strings"
	"testing"
)

const makeProject = `version=3
[project]
name="example"
sources=["Makefile", "src"]
[build]
system="make"
[environment]
engine="libfuzzer"
[targets.demo]
`

func TestMakeProject(t *testing.T) {
	for old, replace := range map[string]string{
		"version=3":            "version=2",
		"system=\"make\"":      "system=\"cmake\"",
		"\"Makefile\", ":       "",
		"engine=\"libfuzzer\"": "language=\"cpp\"",
		"[environment]":        "[environment]\nlanguage=\"cpp\"",
		"[targets.demo]":       "[targets.demo]\nbinary=\"demo\"",
	} {
		if _, err := Parse(strings.Replace(makeProject, old, replace, 1)); err == nil {
			t.Error(old)
		}
	}
	cfg, err := Parse(makeProject)
	if err != nil {
		t.Fatal(err)
	}
	l := Local{cfg, t.TempDir()}
	if err = os.Mkdir(l.Root+"/src", 0700); err != nil {
		t.Fatal(err)
	}
	if _, err = l.Detect(); err == nil {
		t.Fatal("missing Makefile")
	}
	if err = os.WriteFile(l.Root+"/Makefile", []byte("all:\n"), 0600); err != nil {
		t.Fatal(err)
	}
	in, err := l.Detect()
	if err != nil || in.Language != "cpp" || in.Engine != "libfuzzer" {
		t.Fatal(in, err)
	}
}
