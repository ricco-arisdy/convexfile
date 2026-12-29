package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/ricco-arisdy/convexfile/internal/application"
	"github.com/ricco-arisdy/convexfile/internal/cli"
	"github.com/ricco-arisdy/convexfile/internal/conversion"
	"github.com/ricco-arisdy/convexfile/internal/engine"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer stop()

	registry := conversion.NewRegistry()

	service := application.NewService(
		registry,
		engine.CheckDependencies,
		nil,
		nil,
	)

	root := cli.NewRootCommand(service)

	root.SetOut(os.Stdout)
	root.SetErr(os.Stderr)

	return cli.Execute(ctx, root)
}
