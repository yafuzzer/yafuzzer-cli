package cli

import "github.com/spf13/cobra"

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		ps, stats := o.runs(), o.report("metrics")
		ps.Use = "ps"
		stats.Use = "stats RUN"
		root.AddCommand(ps, stats, o.report("logs"), o.start(), o.stop(), o.restart(), o.remove())
	})
}
