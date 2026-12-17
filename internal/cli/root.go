package cli

import (
	"context"
	"fmt"
	"github.com/spf13/cobra"
	"os"
)

func root() *cobra.Command {
	return &cobra.Command{Use: "yaf", Short: "Inspect Yafuzzer servers and runs", SilenceErrors: true, SilenceUsage: true}
}
func Execute(ctx context.Context) int {
	if err := root().ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "yaf:", err)
		return 1
	}
	return 0
}
