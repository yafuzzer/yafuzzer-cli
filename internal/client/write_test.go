package client

import (
	"context"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteErrors(t *testing.T) {
	for _, status := range []int{409, 429, 503} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				t.Error(r.Method)
			}
			w.Header().Set("Location", "/v1/runs/known")
			w.WriteHeader(status)
		}))
		c := Client{srv.URL, srv.Client()}
		err := c.Write(context.Background(), "POST", "/v1/runs", struct{}{}, nil)
		srv.Close()
		if err == nil || !strings.Contains(err.Error(), "known") || errorsx.Code(err) != map[int]int{409: 6, 429: 7, 503: 1}[status] {
			t.Fatal(err)
		}
	}
}
