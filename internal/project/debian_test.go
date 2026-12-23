package project

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func TestDebianScopesFailWithoutOverwritingLock(t *testing.T) {
	l := localEnvironment(t, "[environment.dependencies]\napt=['make']")
	in, err := l.Detect()
	if err != nil {
		t.Fatal(err)
	}
	locked := client.Lock{Version: 3, Format: 1, Input: in, Architecture: "amd64", Source: "ghcr", Contract: 1, BaseVersion: "0.1.0", Image: "test", Profile: client.EnvironmentProfile{Language: "control"}}
	if err = l.UpdateLock(locked); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(l.Root + "/" + Lockfile)
	for _, scope := range []string{"all", "base", "packages"} {
		called := make(chan bool, 1)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/environments/resolve" {
				t.Error(r.URL.Path)
			}
			var body struct {
				Scope    string
				Previous client.Lock
			}
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Scope != scope || body.Previous.BaseVersion != "0.1.0" {
				t.Error(body)
			}
			called <- true
			http.Error(w, "unavailable", 503)
		}))
		c := &client.Client{Base: server.URL, HTTP: server.Client()}
		_, err = l.resolveScope(context.Background(), c, "", true, scope)
		server.Close()
		data, _ := os.ReadFile(l.Root + "/" + Lockfile)
		if err == nil || len(called) != 1 || string(data) != string(before) {
			t.Fatal(scope, err)
		}
	}
}
