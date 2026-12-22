package client

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestExportIdleTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/x-tar")
		w.Header().Set("Trailer", "X-Export-SHA256")
		h := sha256.New()
		for i := 0; i < 8; i++ {
			io.WriteString(io.MultiWriter(w, h), "chunk")
			w.(http.Flusher).Flush()
			time.Sleep(60 * time.Millisecond)
		}
		w.Header().Set("X-Export-SHA256", fmt.Sprintf("%x", h.Sum(nil)))
	}))
	defer server.Close()
	c := Client{Base: server.URL, HTTP: server.Client()}
	c.HTTP.Timeout = 300 * time.Millisecond
	err := c.Read(context.Background(), "/export", func(r io.Reader) error { _, e := io.Copy(io.Discard, r); return e })
	if err != nil {
		t.Fatal(err)
	}
}
