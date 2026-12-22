package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProjectLog(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/settings")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/version":
			fmt.Fprint(w, `{"api":"v1"}`)
		case "/v1/projects":
			fmt.Fprint(w, `[{"name":"p","id":"p1"}]`)
		case "/v1/projects/p1/actions":
			fmt.Fprint(w, `[{"id":42,"action":"apply","status":"completed","revision":2}]`)
		case "/v1/projects/p1/actions/42/log":
			fmt.Fprint(w, `{"log":"Published revision r2."}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	useServer(t, srv.URL)
	for args, want := range map[string]string{"project p log": "completed", "project p log 42": "Published revision r2.", "project p log r2": "", "project p log -f": ""} {
		c := root()
		var b bytes.Buffer
		c.SetOut(&b)
		c.SetArgs(strings.Fields(args))
		e := c.Execute()
		if (e == nil) != (want != "") || !strings.Contains(b.String(), want) {
			t.Fatal(args, b.String(), e)
		}
	}
}
