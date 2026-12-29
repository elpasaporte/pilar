# CLAUDE.md

Guidance for Claude Code in this repository.

## What this is

pilar is the native-messaging host of [El Pasaporte](https://github.com/elpasaporte): a copy of [gopass-jsonapi](https://github.com/gopasspw/gopass-jsonapi) with its git history, and messages of its own that puente uses (`getIcons`). GoReleaser builds it on each tag, the tap's `puente-host` formula downloads the archive for the machine, and `puente-setup` registers it as `com.justwatch.gopass`. `AGENTS.md` is upstream's guide to the code and still holds. `README.md` is pilar's own; upstream's README is kept as `docs/upstream.md`, so a change upstream makes to its README goes there on a merge.

## Commands

```bash
just ci        # golangci-lint, the tests, go mod tidy -diff, the build
just build     # ./pilar
```

## Rules that matter

- **Stay close to upstream.** The remote `upstream` is gopasspw/gopass-jsonapi. Take a new upstream release with `git fetch upstream --tags` and `git merge vX.Y.Z`, then set `VERSION` and the fallback in `version.go` to `X.Y.Z`. Keep pilar's own code in its own files (`internal/jsonapi/icons.go`, `unclip.go`) and change upstream's files only where pilar must (the module path, the binary name, the `switch` in `responses.go`), so a merge stays small.
- **Never change what an upstream message answers.** puente and gopassbridge rely on gopass-jsonapi's behaviour; a new need is a new message type, documented in `docs/api.md` as pilar only.
- **A release is a tag `vX.Y.Z-pilar.N`** on `main`, with `X.Y.Z` the upstream version in `VERSION`. `getVersion` reports `X.Y.Z`, because puente compares it with the gopass version it needs. The release workflow runs GoReleaser (`.goreleaser.yaml`): `pilar_<os>_<arch>.tar.gz` for macOS and Linux on amd64 and arm64, `checksums.txt`, an SBOM per archive and a provenance attestation. The GitHub release is not marked as a pre-release, although the tag is one in semver. Then set the four `pilar` resources (`url`, `sha256` from `checksums.txt`) and their `version` in the tap's `Formula/puente-host.rb`, and release the tap. `goreleaser release --snapshot --clean` builds the archives locally.
- **`pilar unclip` clears the clipboard.** gopass's clipboard package starts the running program again as `unclip --timeout 30` after `copyToClipboard`. gopass-jsonapi has no such command, so a password it copied stays in the clipboard. pilar's needs no password store.
- **`getIcons` reads one file only**: `.icons.json` at the root store's folder, which `gopass config mounts.path` gives. It passes on a Lucide name and a known colour per top-level folder, and nothing else from the store. pasaporte-android writes the file; the format is in its `core/store/.../StoreIcons.kt`.
- **Public repository.** Never commit a store entry, a `.gpg-id`, a key or a log from a real store.
