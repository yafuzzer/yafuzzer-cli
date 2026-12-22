package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/contexts"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

func TestReadOnly(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/private")
	responses := map[string]string{
		"/v1/version": `{"api":"v1"}`,
		"/v1/system":  `{"free_bytes":9223372036854775807}`,
		"/healthz":    `{"state":"ready"}`, "/readyz": `{"state":"ready"}`,
		"/v1/projects":                 `[{"name":"demo","id":"p1"}]`,
		"/v1/projects/p1":              `{"name":"demo","id":"p1"}`,
		"/v1/projects/p1/applications": `[{"target":"alpha","revision":1}]`,
		"/v1/projects/p1/targets":      `["alpha"]`,
		"/v1/projects/p1/states":       `[{"target":"alpha","state_id":"123456789"}]`,
		"/v1/runs":                     `[{"id":"abcd123456","phase":"running","project":"p1","target":"alpha"}]`,
		"/v1/runs/abcd123456":          `{"id":"abcd123456","watchdog":{"status":"stale"}}`,
		"/v1/runs/abcd123456/result":   `{"report":null,"status":"absent"}`,
		"/v1/runs/abcd123456/metrics":  `{"status":"stale"}`,
		"/v1/runs/abcd123456/logs":     "hello\n",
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
	useServer(t, srv.URL)
	for args, want := range map[string]string{
		"context status": "readyz", "projects": "demo", "project demo status": "p1", "p demo targets": "alpha",
		"p demo t alpha history": "abcd123456", "p demo t alpha status abcd": "stale", "p demo t alpha report abcd": "absent", "p demo t alpha log abcd": "hello",
	} {
		c := root()
		var b bytes.Buffer
		c.SetOut(&b)
		c.SetArgs(append([]string{"--format", "json"}, strings.Fields(args)...))
		if e := c.Execute(); e != nil || !json.Valid(b.Bytes()) || !strings.Contains(b.String(), want) {
			t.Error(args, b.String(), e)
		}
	}
}
func TestVersionGateAndTimeout(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/private")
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
		useServer(t, srv.URL)
		args := []string{"context", "status"}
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

func useServer(t *testing.T, host string) {
	t.Helper()
	t.Setenv("YAF_CONFIG", t.TempDir()+"/private")
	p := contexts.Profile{Name: "local", Host: host}
	for _, act := range []string{"create", "use"} {
		if e := contexts.Save(act, p, false); e != nil {
			t.Fatal(e)
		}
	}
}
func TestRemovedCommands(t *testing.T) {
	for _, args := range []string{"run", "start", "version", "info", "health", "--host test ps", "context use lab", "p sample t one start --from abc", "p sample pull r1", "p sample t one status -f"} {
		c := root()
		c.SetArgs(strings.Fields(args))
		if e := c.Execute(); e == nil {
			t.Errorf("accepted %s", args)
		}
	}
}
