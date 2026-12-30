# Contributing

Thanks for your interest. For anything larger than a small fix, please open an
issue first: Cenote stays small, so some good ideas will not fit.

## Setup

Go 1.26 or newer. A C compiler is only needed for `-race`.

```sh
gofmt -l .            # must print nothing
go vet ./...
go test -race ./...
```

To try your changes without touching your real memories:

```sh
CENOTE_DB=/tmp/cenote-dev.db go run ./cmd/cenote
```

## Rules

- Code, comments, tests and commit messages are in English.
- Messages for people exist in English and Spanish (`internal/text`): update both.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org/):
  `feat: add tags to search`, `fix: ...`, `docs: ...`, `test: ...`, `ci: ...`.
- A change in behaviour needs a test.
- Add a line to `CHANGELOG.md` for changes that users will notice, and update both
  READMEs if they describe what changed.

## Releases

Move the unreleased changes in `CHANGELOG.md` under the new version, commit, and
push a tag such as `v0.1.0`. GitHub Actions tests it, builds the programs and
publishes the release.
