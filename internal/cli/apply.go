package cli

import "github.com/spf13/cobra"

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		var dry bool
		cmd := o.remote("apply [TARGET]", "Publish selected project settings and files", func(s session, a []string) error {
			p, e := plan(s, a)
			if e != nil {
				return e
			}
			if !dry {
				if e = p.Apply(s.Context, s.Client); e != nil {
					return e
				}
			}
			return summary(s, p.Summary)
		})
		cmd.Flags().BoolVar(&dry, "dry-run", false, "Preview without publishing or uploading")
		cmd.Args = cobra.MaximumNArgs(1)
		root.AddCommand(cmd)
	})
}
