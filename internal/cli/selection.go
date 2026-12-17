package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		g := group(root, "context", "Manage local connections")
		g.AddCommand(o.edit("update", "Edit --host or --description"), o.edit("use", "Select the persistent context"), o.edit("rm", "Remove an inactive connection"),
			&cobra.Command{Use: "show", Short: "Print the effective context name", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
				s, f, e := o.settings(c)
				if e != nil {
					return e
				}
				p, e := s.Resolve(o.name, o.host)
				if e != nil {
					return errorsx.New(2, "%w", e)
				}
				if f.JSON {
					return f.Show(p.Name)
				}
				_, e = fmt.Fprintln(f.Writer, p.Name)
				return e
			}})
	})
}
