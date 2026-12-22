package cli

import (
	"bytes"
	"testing"

	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func TestPullKeepsNotesAndRespectsRemoval(t *testing.T) {
	data := []byte(`# local notes
version=2
[context]
name="lab"
[project]
name="sample"
sources=["a#b", # source
"src"]
[targets.left]
limit="30s" # limit
[targets."right.test"] # retired
`)
	local, e := project.Parse(string(data))
	if e != nil {
		t.Fatal(e)
	}
	l := project.Local{Config: local}
	b, _, e := (flags{}).configuration(l, local, false, data)
	if e != nil || !bytes.Equal(b, data) {
		t.Fatalf("no-op changed TOML: %v %s", e, b)
	}
	next := local
	next.Context = nil
	next.Targets = map[string]project.Target{"left": {Limit: "60s"}}
	_, conflicts, e := (flags{}).configuration(l, next, false, data)
	if e != nil || len(conflicts) != 2 {
		t.Fatal(conflicts, e)
	}
	b, _, e = (flags{theirs: true}).configuration(l, next, false, data)
	if e != nil {
		t.Fatal(e)
	}
	parsed, e := project.Parse(string(b))
	if e != nil || len(parsed.Targets) != 1 || parsed.Targets["left"].Limit != "60s" || parsed.Context.Name != "lab" {
		t.Fatal(string(b), e)
	}
	for _, note := range []string{"# local notes", "# source", "# limit", "# retired", "a#b"} {
		if bytes.Count(b, []byte(note)) != 1 {
			t.Fatalf("missing or duplicate %q in %s", note, b)
		}
	}
}
