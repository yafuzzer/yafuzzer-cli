package client

import (
	"github.com/yafuzzer/yafuzzer-cli/internal/transport"
	"net/http"
	"time"
)

func Open(endpoint string, timeout time.Duration) (*Client, error) {
	u, err := transport.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	var tr *http.Transport
	base := "http://localhost"
	switch u.Scheme {
	case "unix":
		tr = transport.Unix(u.Path)
	case "http":
		tr, base = transport.HTTP(u)
	case "ssh":
		tr = transport.SSH(u)
	}
	tr.IdleConnTimeout = time.Minute
	return &Client{base, &http.Client{Timeout: timeout, Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}
func (c *Client) Close() { c.HTTP.CloseIdleConnections() }
