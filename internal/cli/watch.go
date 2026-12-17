package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/output"
	"time"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		var interval time.Duration
		cmd := o.remote("watch RUN", "Follow runtime and watchdog snapshots until interrupted", func(s session, a []string) error {
			if interval <= 0 {
				return errorsx.New(2, "interval must be positive")
			}
			id, e := s.RunID(s.Context, a[0])
			if e != nil {
				return e
			}
			tick := time.NewTicker(interval)
			defer tick.Stop()
			for {
				if !s.JSON && output.Terminal(s.Writer) {
					fmt.Fprint(s.Writer, "\033[2J\033[H")
				}
				if e = s.detail(client.Path("runs", id)); e != nil {
					return e
				}
				select {
				case <-s.Done():
					return s.Err()
				case <-tick.C:
				}
			}
		})
		cmd.Flags().DurationVar(&interval, "interval", 2*time.Second, "Polling interval")
		group(root, "run", "Inspect and manage runs").AddCommand(cmd)
	})
}
