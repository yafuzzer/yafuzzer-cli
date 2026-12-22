package project

import (
	"context"
	"os"
	"testing"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func TestFiles(t *testing.T) {
	l := Local{Config{Version: 1, Project: Project{"demo", []string{"src"}}, Targets: map[string]Target{"one": {}}}, t.TempDir()}
	src := l.Root + "/src"
	if e := os.Mkdir(src, 0700); e != nil {
		t.Fatal(e)
	}
	write := func(name, value string) {
		if e := os.WriteFile(src+"/"+name, []byte(value), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("b", "abc")
	write("a", "abc")
	ctx := context.Background()
	b, e := l.Build(ctx, []string{"one"}, client.Profile{})
	if e != nil {
		t.Fatal(e)
	}
	if len(b["one"].Objects) != 1 || b["one"].Manifest.Files[0].Path != "source/src/a" {
		t.Fatal(b)
	}
	write("a", "changed")
	if l.Verify(ctx, b) == nil {
		t.Fatal("change missed")
	}
	if e = os.Symlink("/tmp", src+"/link"); e != nil {
		t.Fatal(e)
	}
	if _, e = l.Inputs("one"); e == nil {
		t.Fatal("symlink followed")
	}
}
