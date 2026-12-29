package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestActiveAcrossPages(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/private")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/version" {
			fmt.Fprint(w, `{"api":"v1"}`)
			return
		}
		if r.URL.Path == "/v1/projects" {
			fmt.Fprint(w, "[]")
			return
		}
		if r.URL.Query().Get("offset") == "0" {
			rows := make([]record, 200)
			for i := range rows {
				rows[i] = record{"phase": "finished", "id": "old"}
			}
			json.NewEncoder(w).Encode(rows)
			return
		}
		fmt.Fprint(w, `[{"id":"current","phase":"running"}]`)
	}))
	defer srv.Close()
	useServer(t, srv.URL)
	var b bytes.Buffer
	c := root()
	c.SetArgs([]string{"ps", "-q"})
	c.SetOut(&b)
	if e := c.Execute(); e != nil || b.String() != "current\n" {
		t.Fatal(e, b.String())
	}
}

func TestSessionLifecycle(t *testing.T) {
	for _, tc := range []struct {
		row            record
		active, export bool
	}{
		{record{"phase": "queued", "status": "queued"}, true, false},
		{record{"phase": "preparing"}, true, false},
		{record{"phase": "stopping"}, true, false},
		{record{"phase": "finished", "status": "cancelled", "ended_at": "now"}, false, false},
		{record{"phase": "finished", "status": "failed", "ended_at": "now"}, false, false},
		{record{"phase": "cancelled"}, false, false},
		{record{"phase": "finished", "ended_at": "now"}, false, true},
		{record{"phase": "finished", "status": "completed", "ended_at": "now"}, false, true},
	} {
		if active(tc.row) != tc.active || exportable(tc.row) != tc.export {
			t.Error(tc.row)
		}
	}
}

func TestQueuedInPSAndStop(t *testing.T) {
	t.Setenv("YAF_CONFIG", t.TempDir()+"/private")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/version":
			fmt.Fprint(w, `{"api":"v1"}`)
		case "/v1/projects":
			fmt.Fprint(w, `[{"name":"demo","id":"p"}]`)
		case "/v1/projects/p/applications":
			fmt.Fprint(w, `[{"target":"sample","revision":1}]`)
		case "/v1/runs":
			fmt.Fprint(w, `[{"id":"waiting","project":"p","target":"sample","status":"queued","phase":"queued"},{"id":"old","status":"cancelled","phase":"finished","project":"p","target":"sample"}]`)
		case "/v1/runs/waiting/stop":
			if r.Method != "POST" {
				t.Error(r.Method)
			}
			fmt.Fprint(w, `{"id":"waiting","status":"cancelled","reason":"requested"}`)
		default:
			t.Error(r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	useServer(t, srv.URL)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"ps"}, "queued"},
		{[]string{"ps", "--all"}, "cancelled"},
		{[]string{"project", "demo", "target", "sample", "stop", "--format", "json"}, `"status":"cancelled"`},
	} {
		cmd := root()
		var b bytes.Buffer
		cmd.SetOut(&b)
		cmd.SetArgs(tc.args)
		if e := cmd.Execute(); e != nil || !bytes.Contains(b.Bytes(), []byte(tc.want)) {
			t.Error(e, b.String())
		}
	}
}
