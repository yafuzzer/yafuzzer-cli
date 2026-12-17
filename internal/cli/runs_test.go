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
	t.Setenv("YAF_CONFIG", t.TempDir())
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/version" {
			fmt.Fprint(w, `{"api":"v1"}`)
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
	var b bytes.Buffer
	c := root()
	c.SetArgs([]string{"-H", srv.URL, "run", "ls", "-q"})
	c.SetOut(&b)
	if e := c.Execute(); e != nil || b.String() != "current\n" {
		t.Fatal(e, b.String())
	}
}
