package project

import (
	"bytes"
	"os"
	"testing"
)

func TestManualConfig(t *testing.T) {
	old, e := os.Getwd()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Chdir(old)
	if e = os.Chdir(t.TempDir()); e != nil {
		t.Fatal(e)
	}
	if e = Init(); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(Filename)
	if e != nil {
		t.Fatal(e)
	}
	if Init() == nil {
		t.Fatal("overwritten")
	}
	if e = os.Mkdir("nested", 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.Chdir("nested"); e != nil {
		t.Fatal(e)
	}
	l, e := Load()
	if e != nil {
		t.Fatal(e)
	}
	if l.Version != 3 || l.Config.Build.System != "make" || l.Environment.Engine != "libfuzzer" {
		t.Fatal(l.Version)
	}
	if _, e = l.Names("demo"); e != nil {
		t.Fatal(e)
	}
	if _, e = l.Names("other"); e == nil {
		t.Fatal("wrong name")
	}
	after, e := os.ReadFile("../" + Filename)
	if e != nil || !bytes.Equal(before, after) {
		t.Fatal(e)
	}
	if _, e = Parse(string(before) + "\nunknown = 1"); e == nil {
		t.Fatal("unknown key")
	}
	for _, p := range []string{".", "../private", "/tmp", "a/../b"} {
		if relative(p) == nil {
			t.Fatal(p)
		}
	}
	for _, v := range []string{"-1s", "10ms", "10000h"} {
		if _, e = Seconds(v); e == nil {
			t.Fatal(v)
		}
	}
}
