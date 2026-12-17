package output

import (
	"bytes"
	"testing"
)

func TestMachine(t *testing.T) {
	var b bytes.Buffer
	f := Format{Writer: &b, Quiet: true}
	if err := f.List(nil, nil, []string{"123456789"}, nil); err != nil || b.String() != "123456789\n" {
		t.Fatal(b.String(), err)
	}
	b.Reset()
	f.JSON = true
	if err := f.Show([]int{1}); err != nil || b.String() != "[1]\n" {
		t.Fatal(b.String(), err)
	}
}
