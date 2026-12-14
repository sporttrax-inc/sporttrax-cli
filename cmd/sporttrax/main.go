package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/sporttrax-inc/sporttrax-cli/internal/api"
	"github.com/sporttrax-inc/sporttrax-cli/internal/auth"
	"github.com/sporttrax-inc/sporttrax-cli/internal/cli"
	"github.com/sporttrax-inc/sporttrax-cli/internal/ui"
)

// Exit codes follow gh's convention and are part of the CLI's contract:
// 0 success, 1 error, 2 cancelled (Ctrl-C), 4 authentication failure.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := cli.Execute(ctx)
	code := exitCode(err)
	if code == 0 {
		return
	}
	if code == 2 {
		fmt.Fprintln(os.Stderr, "cancelled")
	} else {
		fmt.Fprintln(os.Stderr, "error:", ui.Sanitize(err.Error()))
	}
	os.Exit(code)
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	switch {
	case errors.Is(err, context.Canceled):
		return 2
	case api.IsAuthError(err), errors.Is(err, auth.ErrNotFound), errors.Is(err, auth.ErrHostNotAllowed):
		return 4
	default:
		return 1
	}
}
