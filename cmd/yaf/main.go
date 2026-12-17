package main

import (
	"context"
	"github.com/yafuzzer/yafuzzer-cli/internal/cli"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(cli.Execute(ctx))
}
