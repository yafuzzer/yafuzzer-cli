package client

import (
	"context"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiskRefusal(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(507)
		w.Write([]byte(`{"code":"insufficient_disk_space","message":"Insufficient disk space (17 bytes free).","details":{"available_bytes":17}}`))
	}))
	defer server.Close()
	c := Client{Base: server.URL, HTTP: server.Client()}
	err := c.Write(context.Background(), "POST", "/v1/runs", struct{}{}, nil)
	if errorsx.Code(err) != 8 || !strings.Contains(err.Error(), "17 bytes free") || strings.Contains(err.Error(), "uncertain") {
		t.Fatal(err)
	}
}
