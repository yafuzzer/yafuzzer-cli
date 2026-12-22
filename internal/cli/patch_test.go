package cli

import (
	"reflect"
	"testing"
)

func TestEditorArgs(t *testing.T) {
	for s, w := range map[string][]string{`vi`: {"vi"}, `"/opt/My Editor/editor" --wait 'a b'`: {"/opt/My Editor/editor", "--wait", "a b"}} {
		a, e := editorArgs(s)
		if e != nil || !reflect.DeepEqual(a, w) {
			t.Fatal(a, e)
		}
	}
	if _, e := editorArgs(`"broken`); e == nil {
		t.Fatal("unclosed quote")
	}
}
func TestLogWindows(t *testing.T) {
	for _, c := range [][3]string{{"A\nB\nC\n", "B\nC\nD\n", "D\n"}, {"A\nB\n", "B\nB\n", "B\n"}, {"A\n", "A\nA\n", "A\n"}, {"ab\n", "b\n", "b\n"}, {"A", "ABC", "BC"}, {"A\nB\n", "B\n", ""}} {
		if got := logDelta(c[0], c[1]); got != c[2] {
			t.Fatalf("%q: %q", c, got)
		}
	}
}
