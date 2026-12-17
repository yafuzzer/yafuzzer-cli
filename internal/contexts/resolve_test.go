package contexts

import "testing"

func TestPrecedence(t *testing.T) {
	s := Store{Settings: Defaults(), Profiles: map[string]Profile{"default": Default(), "lab": {Name: "lab", Host: "ssh://lab"}}}
	t.Setenv("YAF_CONTEXT", "lab")
	t.Setenv("YAF_HOST", "ssh://other")
	if p, _ := s.Resolve("", ""); p.Name != "lab" {
		t.Fatal(p)
	}
	if p, _ := s.Resolve("default", ""); p.Name != "default" {
		t.Fatal(p)
	}
	if _, e := s.Resolve("a", "b"); e == nil {
		t.Fatal("both")
	}
	t.Setenv("YAF_CONTEXT", "")
	if p, _ := s.Resolve("", ""); p.Host != "ssh://other" {
		t.Fatal(p)
	}
}
