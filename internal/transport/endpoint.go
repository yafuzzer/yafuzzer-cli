// Package transport implements local HTTP, Unix and SSH endpoints.
package transport

import (
	"fmt"
	"net"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var name = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$`)
var socket = regexp.MustCompile(`^/[a-zA-Z0-9_./-]+$`)

func ValidName(s string) bool { return name.MatchString(s) }
func Parse(raw string) (*url.URL, error) {
	invalid := fmt.Errorf("invalid endpoint (use unix:///path, http://localhost:port or ssh://user@host)")
	u, err := url.Parse(raw)
	if err != nil || u.Opaque != "" || strings.ContainsAny(raw, "?#%") || strings.HasSuffix(u.Host, ":") {
		return nil, invalid
	}
	host := u.Hostname()
	if p := u.Port(); p != "" {
		n, e := strconv.ParseUint(p, 10, 16)
		if e != nil || n == 0 {
			return nil, invalid
		}
	}
	switch u.Scheme {
	case "unix":
		if u.Host != "" || u.User != nil || u.Path == "" {
			return nil, invalid
		}
	case "http":
		if u.User != nil || host != "localhost" && !net.ParseIP(host).IsLoopback() || u.Path != "" && u.Path != "/" {
			return nil, invalid
		}
		return u, nil
	case "ssh":
		if !ValidName(host) && net.ParseIP(host) == nil {
			return nil, invalid
		}
		if u.User != nil {
			if _, pass := u.User.Password(); pass || !ValidName(u.User.Username()) {
				return nil, invalid
			}
		}
	default:
		return nil, invalid
	}
	if u.Path != "" && (!socket.MatchString(u.Path) || path.Clean(u.Path) != u.Path || u.Path == "/") {
		return nil, invalid
	}
	return u, nil
}
