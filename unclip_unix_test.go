//go:build !windows

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// clearedFile makes the clipboard's clear command write its input to a file,
// so that the tests leave the real clipboard alone.
func clearedFile(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	cleared := filepath.Join(dir, "cleared")
	script := filepath.Join(dir, "clear.sh")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\ncat > '"+cleared+"'\n"), 0o700))

	t.Setenv("GOPASS_HOMEDIR", dir)
	t.Setenv("GOPASS_NO_NOTIFY", "true")
	t.Setenv("GOPASS_CLIPBOARD_CLEAR_CMD", script)
	t.Setenv("GOPASS_UNCLIP_NAME", "foo/bar")
	t.Setenv("GOPASS_UNCLIP_CHECKSUM", "the-checksum")
	t.Setenv("GOPASS_UNCLIP_TOKEN", "")

	return cleared
}

func TestUnclip(t *testing.T) {
	cleared := clearedFile(t)

	args := []string{"pilar", "unclip", "--timeout", "0"}
	require.True(t, isUnclip(args))
	require.NoError(t, newUnclipCommand().Run(t.Context(), args[1:]))

	got, err := os.ReadFile(cleared)
	require.NoError(t, err)
	assert.Equal(t, "the-checksum", string(got))
}

func TestUnclipStopped(t *testing.T) {
	cleared := clearedFile(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.NoError(t, newUnclipCommand().Run(ctx, []string{"unclip", "--timeout", "60"}))
	assert.NoFileExists(t, cleared)
}

func TestUnclipReplacedByNewerCopy(t *testing.T) {
	cleared := clearedFile(t)
	t.Setenv("GOPASS_UNCLIP_TOKEN", "an-older-copy")

	require.NoError(t, newUnclipCommand().Run(t.Context(), []string{"unclip", "--timeout", "0"}))
	assert.NoFileExists(t, cleared)
}

func TestIsUnclip(t *testing.T) {
	assert.False(t, isUnclip([]string{"pilar"}))
	assert.False(t, isUnclip([]string{"pilar", "listen"}))
}
