package main

import (
	"context"
	"os"
	"time"

	"github.com/gopasspw/gopass/pkg/clipboard"
	"github.com/urfave/cli/v3"
)

const unclipCommand = "unclip"

// isUnclip reports whether pilar was started to clear the clipboard.
func isUnclip(args []string) bool {
	return len(args) > 1 && args[1] == unclipCommand
}

// newUnclipCommand clears a copied secret from the clipboard. gopass's
// clipboard package starts it as a detached `pilar unclip --timeout N` after
// copyToClipboard, and passes the name, the checksum and the token of the copy
// in the environment. It needs no password store.
func newUnclipCommand() *cli.Command {
	return &cli.Command{
		Name:   unclipCommand,
		Usage:  "Clear a copied secret from the clipboard",
		Hidden: true,
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "timeout",
				Usage: "Seconds to wait before the clipboard is cleared",
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			return unclip(ctx, time.Duration(c.Int("timeout"))*time.Second)
		},
	}
}

// unclip waits, then clears the clipboard if it still holds the copied secret.
// It does nothing when a newer copy has replaced this one.
func unclip(ctx context.Context, wait time.Duration) error {
	name := os.Getenv("GOPASS_UNCLIP_NAME")
	checksum := os.Getenv("GOPASS_UNCLIP_CHECKSUM")
	token := os.Getenv("GOPASS_UNCLIP_TOKEN")

	defer clipboard.RemoveUnclipPIDFile(token)

	select {
	case <-time.After(wait):
	case <-ctx.Done():
		return nil
	}

	if !clipboard.IsCurrentUnclipToken(token) {
		return nil
	}

	return clipboard.Clear(ctx, name, checksum, false)
}
