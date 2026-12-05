package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/curtbushko/nixos-config/workflow"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer cancel()
	os.Exit(workflow.Main(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
