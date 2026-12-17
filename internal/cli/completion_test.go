package cli

import (
	"bytes"
	"testing"
)

func TestCompletions(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var buf bytes.Buffer
		c := root()
		c.SetOut(&buf)
		c.SetArgs([]string{"completion", shell})
		if err := c.Execute(); err != nil || !bytes.Contains(buf.Bytes(), []byte("yaf")) {
			t.Fatal(shell, err)
		}
	}
}
