# Instructions for agents working on Cenote

Cenote is a local memory for AI agents: an MCP server and a terminal interface
over one SQLite file. To *use* it, read [docs/agents.md](docs/agents.md).

## Checks

Run all of them before saying that a change is done:

```sh
gofmt -l .            # must print nothing
go vet ./...
go fix -diff ./...    # must print nothing
go test -race ./...
```

## Map

| Path | Role |
|---|---|
| `cmd/cenote` | Arguments and commands |
| `internal/store` | SQLite schema, saving, search, trash and copies |
| `internal/mcpserver` | The three MCP tools and the instructions for agents |
| `internal/insight` | What is found out about memories: connections, tokens, problems |
| `internal/setup` | Connecting AI clients by editing their settings |
| `internal/tui` | Everything a person sees: the interface and the output of the commands |
| `internal/text` | Messages for people, in English and Spanish |

[docs/architecture.md](docs/architecture.md) explains each part and file,
[docs/design.md](docs/design.md) the reasons, and
[docs/repository.md](docs/repository.md) the checks and releases.

## Rules that are easy to break

- Never run it against `~/.cenote/memory.db` while developing: set `CENOTE_DB`.
- Nor `cenote setup` against your home folder: set `HOME` to another one.
- `cenote mcp` speaks the protocol on standard output. Print nothing else there.
- Every frame must fill the window exactly. `TestFramesFitTheWindow` checks it.
- Stored text is not trusted: pass it through `plain` before drawing it.
- No released schema may change without a migration in `store.migrate`.
- Agents must not get a way to delete or overwrite memories.
- Every message exists in both languages in `internal/text`.
- No network, no telemetry, and no new dependency without a strong reason.

## Conventions

- Code, comments, tests and commit messages are in English.
- If the schema, a package, a workflow or a dependency changes, update
  `docs/architecture.md` or `docs/repository.md`.
- Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
- A fix comes with a test that fails without it.
- If commands, keys or tools change, update `README.md`, `README.es.md`,
  `docs/agents.md` and `CHANGELOG.md`.
