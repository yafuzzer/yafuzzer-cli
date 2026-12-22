package cli

import "github.com/spf13/cobra"

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		group := &cobra.Command{Use: "system", Short: "Inspect daemon resources"}
		for _, name := range []string{"status", "df"} {
			group.AddCommand(o.remote(name, "Show system "+name, func(s session, _ []string) error {
				path := "/v1/system"
				if name == "df" {
					path += "/df"
				}
				return s.detail(path)
			}))
		}
		root.AddCommand(group)
	})
}
