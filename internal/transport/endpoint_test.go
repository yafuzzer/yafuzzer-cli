package transport

import "testing"

func TestParse(t *testing.T) {
	for _, s := range []string{"unix:///tmp/sock", "ssh://lab", "ssh://user@lab:22/run/test", "http://[::1]:8080"} {
		if _, e := Parse(s); e != nil {
			t.Fatal(s, e)
		}
	}
	for _, s := range []string{"ssh://-p", "ssh://user:pass@lab", "ssh://lab/a;id", "ssh://lab?x", "unix://host/tmp", "http://example.org", "ssh://u@h:70000", "ssh://lab/foo/../x"} {
		if _, e := Parse(s); e == nil {
			t.Fatal(s)
		}
	}
}
