package contexts

import (
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/transport"
	"os"
)

func (s Store) Resolve(name, host string) (Profile, error) {
	if name != "" && host != "" {
		return Profile{}, fmt.Errorf("--context and --host conflict")
	}
	if name == "" && host == "" {
		name = os.Getenv("YAF_CONTEXT")
		if name == "" {
			host = os.Getenv("YAF_HOST")
		}
	}
	if host != "" {
		_, err := transport.Parse(host)
		return Profile{Name: "(direct)", Host: host}, err
	}
	if name == "" {
		name = s.Settings.Current
	}
	p, ok := s.Profiles[name]
	if !ok {
		return p, fmt.Errorf("unknown context %q", name)
	}
	return p, nil
}
