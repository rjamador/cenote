# Contributing

Thanks for your interest. For anything larger than a small fix, please open an
issue first: Cenote stays small, so some good ideas will not fit.

## Setup

Go 1.26 or newer. A C compiler is only needed for `-race`.

```sh
gofmt -l .            # must print nothing
go vet ./...
go fix -diff ./...    # must print nothing
go test -race ./...
```

To try your changes without touching your real memories:

```sh
CENOTE_DB=/tmp/cenote-dev.db go run ./cmd/cenote
```

[Architecture](docs/architecture.md) explains how the program works, and the
[repository guide](docs/repository.md) what every file is for and what GitHub runs.

## Rules

- Code, comments, tests and commit messages are in English.
- Messages for people exist in English and Spanish (`internal/text`): update both.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org/):
  `feat: add tags to search`, `fix: ...`, `docs: ...`, `test: ...`, `ci: ...`.
- A change in behaviour needs a test.
- Add a line to `CHANGELOG.md` for changes that users will notice, and update both
  READMEs if they describe what changed.

## Releases

The steps are in the [repository guide](docs/repository.md#releases).
