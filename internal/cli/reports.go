package cli

import (
	"bytes"
	"github.com/spf13/cobra"
	"github.com/yafuzzer/yafuzzer-cli/internal/client"
)

func init() {
	commands = append(commands, func(root *cobra.Command, o *options) {
		g := group(root, "run", "Inspect and manage runs")
		for _, kind := range []string{"metrics", "result", "logs"} {
			g.AddCommand(o.report(kind))
		}
	})
}
func (o *options) report(kind string) *cobra.Command {
	return o.remote(kind+" RUN", "Read run "+kind, func(s session, a []string) error {
		id, e := s.RunID(s.Context, a[0])
		if e != nil {
			return e
		}
		path := client.Path("runs", id, kind)
		if kind != "logs" {
			return s.detail(path)
		}
		if !s.JSON {
			return s.Read(s.Context, path, s.Writer)
		}
		var buf bytes.Buffer
		if e = s.Read(s.Context, path, &buf); e != nil {
			return e
		}
		return s.Show(record{"logs": buf.String()})
	})
}
