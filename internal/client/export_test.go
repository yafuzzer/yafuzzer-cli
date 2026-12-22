package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRejectInvalidExportDigest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-tar")
		w.Header().Set("Trailer", "X-Export-SHA256")
		io.WriteString(w, "data")
		w.Header().Set("X-Export-SHA256", "invalid")
	}))
	defer server.Close()
	c := Client{Base: server.URL, HTTP: server.Client()}
	e := c.Read(context.Background(), "/export", func(r io.Reader) error { _, e := io.Copy(io.Discard, r); return e })
	if e == nil || !strings.Contains(e.Error(), "checksum") {
		t.Fatal(e)
	}
}
