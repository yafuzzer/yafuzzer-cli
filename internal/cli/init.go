package cli

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		root.AddCommand(&cobra.Command{Use: "init", Short: "Create a new yafuzzer.toml template", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			_, f, e := o.settings(cmd)
			if e != nil {
				return e
			}
			if e = project.Init(); e != nil {
				return errorsx.New(2, "%w", e)
			}
			if f.JSON {
				return f.Show(map[string]string{"created": project.Filename})
			}
			_, e = fmt.Fprintln(f.Writer, project.Filename)
			return e
		}})
	})
}
