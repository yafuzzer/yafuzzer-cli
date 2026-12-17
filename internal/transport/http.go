package transport

import (
	"net/http"
	"net/url"
)

// HTTP never uses proxy environment variables for local endpoints.
func HTTP(u *url.URL) (*http.Transport, string) {
	return &http.Transport{}, "http://" + u.Host
}
