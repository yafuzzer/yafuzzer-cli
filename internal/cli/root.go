package cli

import (
	"context"
	"fmt"
	"github.com/yafuzzer/yafuzzer-cli/internal/errorsx"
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
	c := &cobra.Command{Use: "yaf", Short: "Manage Yafuzzer projects and runs", SilenceErrors: true, SilenceUsage: true}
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
	c.SetFlagErrorFunc(func(_ *cobra.Command, e error) error { return errorsx.New(2, "%w", e) })
	wrapArgs(c)
	return c
}
func wrapArgs(c *cobra.Command) {
	if validate := c.Args; validate != nil {
		c.Args = func(c *cobra.Command, args []string) error {
			if err := validate(c, args); err != nil {
				return errorsx.New(2, "%w", err)
			}
			return nil
		}
	}
	for _, child := range c.Commands() {
		wrapArgs(child)
	}
}
func Execute(ctx context.Context) int {
	if err := root().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "yaf:", err)
		return errorsx.Code(err)
	}
	return 0
}
