package client

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestEndpoints(t *testing.T) {
	for _, network := range []string{"tcp", "unix"} {
		addr := "127.0.0.1:0"
		if network == "unix" {
			addr = t.TempDir() + "/test.sock"
		}
		ln, err := net.Listen(network, addr)
		if err != nil {
			t.Fatal(err)
		}
		srv := http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" {
				t.Error(r.Method)
			}
			fmt.Fprint(w, `{"api":"v1"}`)
		})}
		go srv.Serve(ln)
		defer srv.Close()
		host := "http://" + ln.Addr().String()
		if network == "unix" {
			host = "unix://" + addr
		}
		c, err := Open(host, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err = c.ServerVersion(context.Background()); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err = c.ServerVersion(ctx); err == nil {
			t.Fatal("cancel ignored")
		}
	}
}
