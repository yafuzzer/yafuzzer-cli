package cli

import (
	"bytes"
	"testing"
)

func TestOffline(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/settings")
	t.Setenv("YAF_HOST", "")
	t.Setenv("YAF_CONTEXT", "")
	for _, args := range [][]string{{"create", "lab", "--host", "ssh://lab"}, {"update", "lab", "--description", "test"}, {"use", "lab"}, {"show"}, {"inspect"}, {"ls"}, {"use", "default"}, {"rm", "lab"}} {
		c := root()
		var b bytes.Buffer
		c.SetOut(&b)
		c.SetArgs(append([]string{"context"}, args...))
		if e := c.Execute(); e != nil || b.Len() == 0 {
			t.Fatal(args, e)
		}
		if args[0] == "show" && b.String() != "lab\n" {
			t.Fatal(b.String())
		}
	}
}
