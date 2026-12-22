package cli

import (
	"bytes"
	"testing"
)

func TestOffline(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/settings")
	t.Setenv("YAF_HOST", "")
	t.Setenv("YAF_CONTEXT", "")
	for _, args := range [][]string{{"create", "lab", "ssh://lab"}, {"checkout", "lab"}, {}, {"checkout", "default"}, {"rm", "lab", "-y"}} {
		c := root()
		var b bytes.Buffer
		c.SetOut(&b)
		c.SetArgs(append([]string{"context"}, args...))
		if e := c.Execute(); e != nil || b.Len() == 0 {
			t.Fatal(args, e)
		}
		if len(args) == 0 && !bytes.Contains(b.Bytes(), []byte("* lab")) {
			t.Fatal(b.String())
		}
	}
}

func TestRunLabels(t *testing.T) {
	labels := runLabels([]record{{"id": "123456789xyz"}, {"id": "ffffffffabcd"}, {"id": "123456789zyx"}}, 0)
	if labels["123456789xyz"] != "123456789x" || labels["123456789zyx"] != "123456789z" || labels["ffffffffabcd"] != "ffffffff" {
		t.Fatal(labels)
	}
}
