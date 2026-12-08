package jsonapi

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func respondIcons(t *testing.T, storePath StorePathFunc) (string, error) {
	t.Helper()

	var out bytes.Buffer
	api := &API{
		Reader:    bytes.NewBufferString(writeMessageWithLength(`{"type":"getIcons"}`)),
		Writer:    &out,
		StorePath: storePath,
	}
	err := api.ServeMessage(t.Context())
	if err != nil {
		return "", err
	}

	return readAndVerifyMessageLength(t, out.Bytes()), nil
}

func storeWithIcons(t *testing.T, content string) StorePathFunc {
	t.Helper()

	dir := t.TempDir()
	if content != "" {
		require.NoError(t, os.WriteFile(filepath.Join(dir, iconsFile), []byte(content), 0o600))
	}

	return func(context.Context) (string, error) { return dir, nil }
}

func TestRespondGetIcons(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		Name    string
		Content string
		Out     string
	}{
		{
			Name:    "the folders of the file",
			Content: `{"folders":{"aws":{"color":"orange","icon":"cloud"},"wifi":{"color":"cyan","icon":"wifi"}},"version":1}`,
			Out:     `{"folders":{"aws":{"icon":"cloud","color":"orange"},"wifi":{"icon":"wifi","color":"cyan"}}}`,
		},
		{
			Name: "no file",
			Out:  `{"folders":{}}`,
		},
		{
			Name:    "an unknown colour is dropped, the icon stays",
			Content: `{"folders":{"bank":{"color":"#ff0000","icon":"piggy-bank"}}}`,
			Out:     `{"folders":{"bank":{"icon":"piggy-bank"}}}`,
		},
		{
			Name:    "a malformed icon or folder name is left out",
			Content: `{"folders":{"a":{"icon":"<svg>"},"b/c":{"icon":"cloud"},"":{"icon":"cloud"},"d":{"icon":"Cloud"},"e":{"icon":"key-round"}}}`,
			Out:     `{"folders":{"e":{"icon":"key-round"}}}`,
		},
	} {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			out, err := respondIcons(t, storeWithIcons(t, tc.Content))
			require.NoError(t, err)
			require.JSONEq(t, tc.Out, out)
		})
	}
}

func TestRespondGetIconsErrors(t *testing.T) {
	t.Parallel()

	_, err := respondIcons(t, storeWithIcons(t, `{"folders":`))
	require.ErrorContains(t, err, "failed to parse .icons.json")

	_, err = respondIcons(t, storeWithIcons(t, `{"folders":{},"pad":"`+string(bytes.Repeat([]byte("x"), maxIconsSize))+`"}`))
	require.ErrorContains(t, err, "is larger than")

	_, err = respondIcons(t, func(context.Context) (string, error) { return "", errors.New("no store") })
	require.ErrorContains(t, err, "no store")
}

func TestGopassStorePath(t *testing.T) { //nolint:paralleltest
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in gopass is a shell script")
	}

	bin := t.TempDir()
	gopass := "#!/bin/sh\n[ \"$*\" = 'config mounts.path' ] && echo '~/stores/root'\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "gopass"), []byte(gopass), 0o700)) //nolint:gosec
	t.Setenv("PATH", bin)
	home := t.TempDir()
	t.Setenv("HOME", home)

	p, err := gopassStorePath(t.Context())
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, "stores", "root"), p)

	t.Setenv("PATH", t.TempDir())
	_, err = gopassStorePath(t.Context())
	require.ErrorContains(t, err, "failed to read mounts.path from gopass")
}
