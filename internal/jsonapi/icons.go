package jsonapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// iconsFile is the file at the top of the root store that names an icon and
// a colour for each top-level folder. gopass ignores it, because it is not a
// .gpg file, and pasaporte-android writes it.
const iconsFile = ".icons.json"

// maxIconsSize is the largest icons file that is read. A store with a
// thousand folders needs less than a tenth of it.
const maxIconsSize = 1 << 20

var (
	iconNamePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	iconColors      = map[string]bool{
		"red": true, "orange": true, "yellow": true, "green": true, "cyan": true,
		"blue": true, "purple": true, "pink": true, "gray": true,
	}
)

type folderIcon struct {
	Icon  string `json:"icon"`
	Color string `json:"color,omitempty"`
}

type iconsResponse struct {
	Folders map[string]folderIcon `json:"folders"`
}

// StorePathFunc returns the folder of the root store.
type StorePathFunc func(ctx context.Context) (string, error)

// gopassStorePath asks gopass for the folder of the root store, so the
// answer follows every layer of the gopass configuration.
func gopassStorePath(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "gopass", "config", "mounts.path").Output()
	if err != nil {
		return "", fmt.Errorf("failed to read mounts.path from gopass: %w", err)
	}

	p := strings.TrimSpace(string(out))
	if p == "" {
		return "", errors.New("gopass has no mounts.path")
	}

	if rest, ok := strings.CutPrefix(p, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to find the home directory: %w", err)
		}
		p = filepath.Join(home, rest)
	}

	return p, nil
}

// respondGetIcons answers with the folder icons of the root store. A store
// without an icons file has no icons, which is not an error. Only entries
// with a well-formed icon name and a known colour are passed on.
func (api *API) respondGetIcons(ctx context.Context) error {
	storePath := api.StorePath
	if storePath == nil {
		storePath = gopassStorePath
	}

	root, err := storePath(ctx)
	if err != nil {
		return err
	}

	folders, err := readIcons(filepath.Join(root, iconsFile))
	if err != nil {
		return err
	}

	return sendResponse(iconsResponse{Folders: folders}, api.Writer)
}

func readIcons(file string) (map[string]folderIcon, error) {
	folders := map[string]folderIcon{}

	f, err := os.Open(file)
	if errors.Is(err, fs.ErrNotExist) {
		return folders, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", iconsFile, err)
	}
	defer f.Close() //nolint:errcheck

	buf, err := io.ReadAll(io.LimitReader(f, maxIconsSize+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", iconsFile, err)
	}
	if len(buf) > maxIconsSize {
		return nil, fmt.Errorf("%s is larger than %d bytes", iconsFile, maxIconsSize)
	}

	var parsed struct {
		Folders map[string]folderIcon `json:"folders"`
	}
	if err := json.NewDecoder(bytes.NewReader(buf)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", iconsFile, err)
	}

	for name, icon := range parsed.Folders {
		if name == "" || strings.ContainsAny(name, "/\\") || !iconNamePattern.MatchString(icon.Icon) {
			continue
		}
		if !iconColors[icon.Color] {
			icon.Color = ""
		}
		folders[name] = icon
	}

	return folders, nil
}
