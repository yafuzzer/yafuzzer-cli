package cli

import (
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group(root, "run", "Inspect and manage runs").AddCommand(o.remote("inspect RUN", "Show runtime, watchdog and saved result", func(s session, a []string) error {
			id, e := s.RunID(s.Context, a[0])
			if e != nil {
				return e
			}
			var data, result record
			p := client.Path("runs", id)
			if e = s.Read(s.Context, p, &data); e != nil {
				return e
			}
			if e = s.Read(s.Context, p+"/result", &result); e != nil {
				return e
			}
			if data == nil {
				data = record{}
			}
			data["result"] = result
			return s.Show(data)
		}))
	})
}
