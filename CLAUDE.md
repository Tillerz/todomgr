# CLAUDE.md

## Code
- All program code is in `app/`. The web page in `app/web/` is built into the binary, so page changes need a rebuild.
- Go uses the standard library only. `go.mod` names the oldest Go version that must keep working.
- `app/web/marked.umd.js` and `app/web/sortable.min.js` are third-party files. Do not edit them.
- `app/web/index.html` and `README.md` are large. Search first, then read only the part you need.
- `.history/` holds old copies of files. Leave it out of searches and edits.
- Defaults for a new install are in `app/defaults.go`.

## Check and build
- To check that the code compiles, use `go vet ./...`. A plain `go build` of `app/` can leave a stray binary in the repo.
- `./test.sh` runs all tests (needs Go and Node.js). It uses temporary data.
- `./build.sh` checks `gofmt`, runs vet and the Go tests, and builds all platforms into `dist/`. It replaces the release archives there. `./build.sh linux` builds Linux only.

## Data safety
- `live/` is the real, running install with real data. Do not change anything in it unless asked.
- `live/`, `test/` and `dist/` are not in git. Ask before you delete anything in them.

## Release
- Run `./release.sh` only when asked for a release: it tags, pushes and publishes to GitHub.
- Order: build, test, manual try-out, commit, release. The version is `Version` in `app/main.go`.
- Release text goes in `docs/releases/v<Version>.md`: one line per paragraph or list item, no "Full Changelog" link.
