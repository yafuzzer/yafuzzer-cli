package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
	"github.com/yafuzzer/yafuzzer-cli/internal/project"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		root.AddCommand(&cobra.Command{Use: "validate", Args: cobra.NoArgs, Short: "Check TOML and local files offline", RunE: func(cmd *cobra.Command, _ []string) error {
			_, f, e := o.settings(cmd)
			if e != nil {
				return e
			}
			l, e := project.Load()
			if e != nil {
				return errorsx.New(2, "%w", e)
			}
			names, e := l.Names("")
			if e != nil {
				return errorsx.New(2, "%w", e)
			}
			// Fixed-width placeholders allow offline size validation without a server.
			digest := strings.Repeat("0", 64)
			if _, e = l.Build(cmd.Context(), names, client.Profile{Image: digest, Build: digest, Watchdog: "synthetic"}); e != nil {
				return errorsx.New(2, "%w", e)
			}
			data := record{"project": l.Project.Name, "targets": names, "valid": true}
			if l.Version == 2 {
				in, e := l.Detect()
				if e != nil {
					return errorsx.New(2, "%w", e)
				}
				data["language"] = in.Language
			}
			return f.Show(data)
		}})
	})
}
