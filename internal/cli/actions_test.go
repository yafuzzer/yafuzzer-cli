package cli

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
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

func TestCancelAfterReconnect(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/settings")
	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/version":
			fmt.Fprint(w, `{"api":"v1"}`)
		case "/v1/projects":
			fmt.Fprint(w, `[{"name":"p","id":"p1"}]`)
		case "/v1/projects/p1/actions/42/cancel", "/v1/projects/p1/actions/43/cancel":
			requests.Add(1)
			if r.Method != "POST" {
				t.Error(r.Method)
			}
			if strings.Contains(r.URL.Path, "/43/") {
				fmt.Fprint(w, `{"id":43,"status":"completed","revision":3}`)
				return
			}
			fmt.Fprint(w, `{"id":42,"status":"cancelled"}`)
		default:
			t.Error(r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	useServer(t, srv.URL)
	for _, arg := range []string{"", "r42", "042", "0", "+42", "1 2", "9223372036854775808", "43", "42 --format json"} {
		c := root()
		var out bytes.Buffer
		c.SetOut(&out)
		c.SetArgs(strings.Fields("project p cancel " + arg))
		err := c.Execute()
		if arg == "42 --format json" {
			if err != nil || !strings.Contains(out.String(), `"status":"cancelled"`) {
				t.Fatal(out.String(), err)
			}
		} else if err == nil || arg == "43" && !strings.Contains(err.Error(), "completed") {
			t.Fatal(arg, err)
		}
	}
	if requests.Load() != 2 {
		t.Fatal(requests.Load())
	}
}
