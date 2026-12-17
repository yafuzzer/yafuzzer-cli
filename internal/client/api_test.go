package client

import (
	"context"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	c := Client{srv.URL, srv.Client()}
	_, err := c.Projects(context.Background())
	if errorsx.Code(err) != 4 {
		t.Fatal(err)
	}
}
