# Repository

What each file is for, what runs on GitHub, and how a version is published. How
the program itself works is in [architecture](architecture.md).

## Files

| Path | Purpose |
|---|---|
| `cmd/`, `internal/` | The code. See [architecture](architecture.md) |
| `docs/` | Documents, with their pictures in `docs/images/` |
| `install.sh`, `install.ps1` | Install or update Cenote with one line, on macOS and Linux, and on Windows |
| `uninstall.sh`, `uninstall.ps1` | Find the program and run `cenote uninstall`, for terminals that do not find it |
| `scripts/build-release.sh` | Builds the programs of a release |
| `.github/workflows/` | What GitHub runs: [checks](#checks) and [releases](#releases) |
| `.github/dependabot.yml` | Monthly updates of dependencies and actions |
| `.github/ISSUE_TEMPLATE/`, `.github/pull_request_template.md` | What people see when they open an issue or a pull request |
| `README.md`, `README.es.md` | The first page, in English and Spanish. They must say the same |
| `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md` | How to take part and how to report a vulnerability |
| `CHANGELOG.md` | What changed for users in each version |
| `AGENTS.md`, `CLAUDE.md` | Rules for AI agents that work on the code. The second one only points to the first |
| `go.mod`, `go.sum` | Go version and dependencies, with their checksums |
| `.editorconfig`, `.gitattributes`, `.gitignore` | Indentation, line endings, and what Git ignores |

## Dependencies

There are few, on purpose, and all of them compile without C.

| Module | Used for |
|---|---|
| `modernc.org/sqlite` | The database |
| `github.com/modelcontextprotocol/go-sdk` | The MCP protocol |
| `charm.land/bubbletea`, `bubbles`, `lipgloss` | The interface |
| `github.com/charmbracelet/colorprofile`, `x/ansi`, `x/term` | Colors, text width and size of the terminal |
| `golang.org/x/sys` | Taking the program out of the `PATH` on Windows |
| `github.com/tailscale/hujson` | Editing JSON without losing comments or order |

## Checks

`ci.yml` runs on every push to `main`, on every pull request and before each
release.

| Job | What it checks |
|---|---|
| `test` | `go vet` and the tests with the race detector, on Linux, macOS and Windows |
| `lint` | Format, `go.mod`, outdated idioms (`go fix`), `staticcheck`, and known vulnerabilities (`govulncheck`) |
| `build` | That the programs of a release build for the six systems |
| `install` | That the installers and `cenote uninstall` work on the three systems, with a program built there |

The tests run with the oldest Go that `go.mod` accepts. The other jobs and the
releases use the newest one, because each version fixes vulnerabilities of the
standard library.

The versions of `staticcheck` and `govulncheck` are written in `ci.yml`.
Dependabot does not update them, so do it by hand from time to time.

To run the same on your computer, without installing anything:

```sh
gofmt -l .            # must print nothing
go mod tidy -diff
go vet ./...
go fix -diff ./...    # must print nothing
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
./scripts/build-release.sh v0.0.0   # writes to dist/, which Git ignores
```

### What the tests look at

- Databases, home folders and settings are always temporary. No test touches
  yours.
- `TestFramesFitTheWindow` draws every view at many sizes, with hostile text.
- `TestSeveralProcesses` writes to one database from several connections at once.
- `TestDuplicatesMissesNothing` compares the fast algorithm with the obvious one.
- `TestLanguagesAreComplete` fails if a message lacks a translation.

## Releases

Versions follow [Semantic Versioning](https://semver.org/). To publish one:

1. In `CHANGELOG.md`, move what is under *Unreleased* to the new version.
2. Commit it to `main` and wait for the checks.
3. Push the tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

`release.yml` then runs all the checks again, builds the programs and publishes
them with `checksums.txt` and notes made from the commits. If a check fails,
nothing is published.

| System | File |
|---|---|
| macOS | `cenote_darwin_{amd64,arm64}.tar.gz` |
| Linux | `cenote_linux_{amd64,arm64}.tar.gz` |
| Windows | `cenote_windows_{amd64,arm64}.tar.gz` |

The names have no version, so that the installers find them in
`releases/latest/download`: do not change them. The installers are read from `main`,
so a change there reaches people at once. The repository has to be public for them
to work.

`go install …@latest` needs no release file: Go builds the tag from the source.

## Permissions

Workflows can only read the repository. The `release` job is the exception: it
can write, because it creates the release. There are no secrets to configure, as
it uses the token that GitHub gives to each run.

## Pictures

`cenote.png`, the one that opens both READMEs, is the same drawing that the
terminal shows (`internal/tui/art.go`), with 16 pixels for each of its own.

The others in `docs/images/` show invented memories. If you replace one, use a
separate database, never your own:

```sh
CENOTE_DB=/tmp/cenote-demo.db cenote
```
