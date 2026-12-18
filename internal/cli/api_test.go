package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

func TestReadOnly(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir())
	responses := map[string]string{
		"/v1/version": `{"api":"v1"}`,
		"/v1/system":  `{"free_bytes":9223372036854775807}`,
		"/healthz":    `{"state":"ready"}`, "/readyz": `{"state":"ready"}`,
		"/v1/projects":                `[{"name":"demo","id":"p1"}]`,
		"/v1/projects/p1":             `{"name":"demo","id":"p1"}`,
		"/v1/projects/p1/targets":     `["alpha"]`,
		"/v1/projects/p1/states":      `[{"target":"alpha","state_id":"123456789"}]`,
		"/v1/runs":                    `[{"id":"abcd123456","phase":"running"}]`,
		"/v1/runs/abcd123456":         `{"id":"abcd123456","watchdog":{"status":"stale"}}`,
		"/v1/runs/abcd123456/result":  `{"report":null,"status":"absent"}`,
		"/v1/runs/abcd123456/metrics": `{"status":"stale"}`,
		"/v1/runs/abcd123456/logs":    "hello\n",
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error(r.Method)
		}
		if r.URL.Path == "/v1/projects/p1/states" && r.URL.Query().Get("target") != "alpha" {
			t.Error(r.URL)
		}
		data, ok := responses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, data)
	}))
	defer srv.Close()
	for args, want := range map[string]string{
		"version": "server", "info": "9223372036854775807", "health": "readyz",
		"project ls": "demo", "project inspect demo": "p1", "target ls --project demo": "alpha",
		"state ls --target alpha --project p1": "123456789",
		"run ls --project demo":                "abcd123456", "run inspect abcd": "absent",
		"run metrics abcd": "stale", "run result abcd": `"report":null`, "run logs abcd": "hello",
	} {
		c := root()
		var b bytes.Buffer
		c.SetOut(&b)
		c.SetArgs(append([]string{"-H", srv.URL, "--format", "json"}, strings.Fields(args)...))
		if e := c.Execute(); e != nil || !json.Valid(b.Bytes()) || !strings.Contains(b.String(), want) {
			t.Error(args, b.String(), e)
		}
	}
}
func TestVersionGateAndTimeout(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir())
	for _, slow := range []bool{false, true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/version" {
				t.Error(r.URL)
			}
			if slow {
				time.Sleep(100 * time.Millisecond)
			}
			fmt.Fprint(w, `{"api":"v9"}`)
		}))
		defer srv.Close()
		c := root()
		args := []string{"-H", srv.URL, "info"}
		code := 1
		if slow {
			args = append(args, "--timeout", "15ms")
			code = 3
		}
		c.SetArgs(args)
		if e := c.Execute(); errorsx.Code(e) != code {
			t.Error(e)
		}
	}
}

func TestEnvironmentCapabilityRequired(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected write")
		}
		switch r.URL.Path {
		case "/v1/version":
			fmt.Fprint(w, `{"api":"v1"}`)
		case "/v1/capabilities":
			fmt.Fprintf(w, `{"applications":"v1","profile":"fixture","watchdog":"synthetic","image":"%064d","build":"%064d"}`, 0, 0)
		default:
			t.Error(r.URL)
		}
	}))
	defer srv.Close()
	c := root()
	c.SetArgs([]string{"-H", srv.URL, "env", "profiles"})
	if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "upgrade yafd") {
		t.Fatal(err)
	}
}
