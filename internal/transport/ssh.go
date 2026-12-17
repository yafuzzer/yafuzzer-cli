package transport

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"syscall"
	"time"
)

func sshArgs(u *url.URL) []string {
	a := []string{"-T", "-o", "ClearAllForwardings=yes", "-o", "ConnectTimeout=10"}
	if u.User != nil {
		a = append(a, "-l", u.User.Username())
	}
	if port := u.Port(); port != "" {
		a = append(a, "-p", port)
	}
	a = append(a, "--", u.Hostname(), "yafd", "system", "dial-stdio")
	if u.Path != "" {
		a = append(a, "--socket", u.Path)
	}
	return a
}

// SSH uses a socket pair so HTTP sees a full-duplex net.Conn with deadlines.
// OpenSSH owns authentication and known_hosts. Only validated arguments are
// passed to the remote command, whose stdout is exclusively HTTP traffic.
func SSH(u *url.URL) *http.Transport {
	return &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if _, err := Parse(u.String()); err != nil {
			return nil, err
		}
		pair, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
		if err != nil {
			return nil, err
		}
		local, peer := os.NewFile(uintptr(pair[0]), "local"), os.NewFile(uintptr(pair[1]), "ssh")
		defer local.Close()
		defer peer.Close()
		conn, err := net.FileConn(local)
		if err != nil {
			return nil, err
		}
		cmd := exec.Command("ssh", sshArgs(u)...)
		cmd.Stdin = peer
		cmd.Stdout = peer
		cmd.Stderr = os.Stderr
		if err = cmd.Start(); err != nil {
			conn.Close()
			return nil, err
		}
		done := make(chan struct{})
		go func() { _ = cmd.Wait(); close(done) }()
		return &sshConn{conn, cmd, done}, nil
	}}
}

type sshConn struct {
	net.Conn
	cmd  *exec.Cmd
	done chan struct{}
}

func (c *sshConn) Close() error {
	err := c.Conn.Close()
	select {
	case <-c.done:
	case <-time.After(time.Second):
		_ = c.cmd.Process.Kill()
		<-c.done
	}
	return err
}
