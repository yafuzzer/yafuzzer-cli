package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

type options struct {
	name, host, format string
	quiet, full, plain bool
	timeout            time.Duration
}
type register func(*cobra.Command, *options)

var commands []register

func root() *cobra.Command {
	o := new(options)
	c := &cobra.Command{Use: "yaf", Short: "Inspect Yafuzzer servers and runs", SilenceErrors: true, SilenceUsage: true}
	f := c.PersistentFlags()
	f.StringVarP(&o.name, "context", "c", "", "Use this named connection once")
	f.StringVarP(&o.host, "host", "H", "", "Connect directly to an endpoint")
	f.StringVar(&o.format, "format", "", "Output format (table or json)")
	f.BoolVarP(&o.quiet, "quiet", "q", false, "Print only identifiers")
	f.BoolVar(&o.full, "no-trunc", false, "Print complete identifiers")
	f.BoolVar(&o.plain, "no-color", false, "Disable terminal colors")
	f.DurationVar(&o.timeout, "timeout", 30*time.Second, "Per-request timeout")
	for _, fn := range commands {
		fn(c, o)
	}
	return c
}
func Execute(ctx context.Context) int {
	if err := root().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "yaf:", err)
		return 1
	}
	return 0
}
