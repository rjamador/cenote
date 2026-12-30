# Instructions for agents working on Cenote

Cenote is a local memory for AI agents: an MCP server and a terminal interface
over one SQLite file. To *use* it, read [docs/agents.md](docs/agents.md).

## Checks

Run all of them before saying that a change is done:

```sh
gofmt -l .            # must print nothing
go vet ./...
go test -race ./...
```

## Map

| Path | Role |
|---|---|
| `cmd/cenote` | Arguments and commands |
| `internal/store` | SQLite schema, saving and search |
| `internal/mcpserver` | The three MCP tools and the instructions for agents |
| `internal/insight` | What is found out about memories: connections, tokens, problems |
| `internal/setup` | Connecting AI clients by editing their settings |
| `internal/tui` | Terminal interface: state (`tui.go`), map (`graph.go`, `canvas.go`), overview and review (`stats.go`), setup menu (`setup.go`), output of the commands (`print.go`), drawing (`render.go`, `theme.go`), editor (`editor.go`) |
| `internal/text` | Messages for people, in English and Spanish |

The reasons behind the design are in [docs/design.md](docs/design.md).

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
- Commits follow [Conventional Commits](https://www.conventionalcommits.org/).
- A fix comes with a test that fails without it.
- If commands, keys or tools change, update `README.md`, `README.es.md`,
  `docs/agents.md` and `CHANGELOG.md`.
