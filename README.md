# pilar

![El Pasaporte logo: a passport with a key on its cover, on a night-blue tile](https://raw.githubusercontent.com/elpasaporte/.github/main/brand/app-icon.svg)

*Pilar* is Spanish for "pillar", the support a bridge stands on. pilar is the native-messaging host of [El Pasaporte](https://github.com/elpasaporte): a copy of [gopass-jsonapi](https://github.com/gopasspw/gopass-jsonapi) that [puente](https://github.com/elpasaporte/puente), the browser extension, talks to.

## Messages

pilar answers every message gopass-jsonapi answers, in the same way: `query`, `queryHost`, `getLogin`, `getData`, `create`, `copyToClipboard`, `getVersion` and the passkey messages `passkeyCreate`, `passkeyQuery` and `passkeyGet`. It adds the messages El Pasaporte needs:

- `getIcons` returns the folder icons of the store's `.icons.json`, the file [pasaporte-android](https://github.com/elpasaporte/pasaporte-android) writes, so puente shows the same icon and colour for each folder.

[docs/api.md](docs/api.md) has the requests and the responses.

## Status

The newest release is `v1.17.7-pilar.2`, on gopass-jsonapi 1.17.7. The tap's `puente-host` formula installs it.

## Install

```bash
brew install elpasaporte/tap/puente-host
puente-setup install
```

`puente-host` installs the pilar binary of the newest release. `puente-setup install` registers it with your browsers as `com.justwatch.gopass`. The manifest keeps gopass-jsonapi's name and IDs, so gopassbridge works with pilar too.

Without Homebrew, take `pilar_<os>_<arch>.tar.gz` from a [release](https://github.com/elpasaporte/pilar/releases), or run `make build`. Then run `pilar configure` for each browser. [docs/upstream.md](docs/upstream.md) is gopass-jsonapi's own README, with its install notes, the `configure` options and the supported browsers.

## Versions

A tag `vX.Y.Z-pilar.N` is the Nth release of pilar on gopass-jsonapi `X.Y.Z`, the version in `VERSION`. pilar reports `X.Y.Z` to `getVersion`, as gopass-jsonapi does, because extensions compare it with the gopass version they need.

## Development

```bash
just ci     # golangci-lint, the tests, go mod tidy -diff, the build
just build  # ./pilar
```

[AGENTS.md](AGENTS.md) is upstream's guide to the code.

## License

[MIT](LICENSE), as gopass-jsonapi.
