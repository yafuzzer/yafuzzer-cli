package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func (o *options) stop() *cobra.Command {
	return o.remote("stop RUN", "Stop a run", func(s session, a []string) error {
		id, e := s.RunID(s.Context, a[0])
		if e != nil {
			return e
		}
		return mutate(s, client.Path("runs", id, "stop"), nil)
	})
}
func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group(root, "run", "Inspect and manage runs").AddCommand(o.stop())
	})
}
