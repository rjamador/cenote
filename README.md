<div align="center">

# cenote

**One local memory for all your AI agents, that you can see and edit.**

[![CI](https://github.com/rjamador/cenote/actions/workflows/ci.yml/badge.svg)](https://github.com/rjamador/cenote/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![Status](https://img.shields.io/badge/status-early-orange)

**English** · [Español](README.es.md)

<img src="docs/demo.png" width="840" alt="Cenote in a terminal: recent memories on the left, the selected one on the right">

</div>

---

Your agents forget everything when a session ends. Cenote gives them a place to
write down decisions, causes of bugs and preferences, and to find them later,
also from another agent. You browse the same memories in a terminal interface.

A *cenote* is a natural pool of deep blue water. The Maya left offerings in them,
and the water kept some intact for centuries.

- **Simple.** One program, one SQLite file, three tools for agents.
- **Local.** No account, no network, no telemetry, no models to download.
- **Verbatim.** Texts are stored as they were written, never summarized.
- **Nothing lost by accident.** Agents cannot delete or overwrite. An outdated
  memory is marked as replaced, and only you can delete.
- **Live.** What an agent saves appears on your screen within a second.

## 📦 Install

With Go 1.26 or newer:

```sh
go install github.com/rjamador/cenote/cmd/cenote@latest
```

This puts `cenote` in `~/go/bin`, unless you changed `GOPATH` or `GOBIN`. If your
terminal answers `command not found`, that folder is not in your `PATH`. Add it
once (with bash, use `~/.bashrc`):

```sh
echo 'export PATH="$PATH:$HOME/go/bin"' >> ~/.zshrc
source ~/.zshrc
```

## 🤖 Connect your agents

```sh
claude mcp add --scope user cenote -- cenote mcp    # Claude Code
codex mcp add cenote -- cenote mcp                  # Codex
```

Other clients (Cursor, Claude Desktop…) take this in their MCP settings:

```json
{ "mcpServers": { "cenote": { "command": "cenote", "args": ["mcp"] } } }
```

An app that does not find `cenote` needs its full path, which `which cenote`
prints. The server tells agents when to search and when to save. The
[guide for agents](docs/agents.md) has the tools, and a text for your
`AGENTS.md` or `CLAUDE.md` if they need a reminder.

## 🚀 Use it yourself

```sh
cenote                  # browse, search and edit
cenote search <words>   # print the memories that match
```

<p align="center">
  <img src="docs/search.png" width="640" alt="Searching for cart: matches are underlined, and the memory that was replaced points to the new one">
</p>

| Key | Action |
|:---:|---|
| `↑` `↓` or `j` `k` | Move, or scroll while reading |
| `enter` / `esc` | Read / go back |
| `/` | Search while you type |
| `n` / `e` | Write a new memory / edit this one, in your `$EDITOR` |
| `d` | Delete, after asking |
| `y` | Copy the text |
| `r` | Show or hide replaced memories |
| `q` | Quit |

The colors follow the background of your terminal, [light](docs/light.png) or
dark, and the language follows your system: English or Spanish.

## 🔎 How search works

SQLite's full-text index (FTS5) ranks memories by the words they share with your
search; titles and tags count more. It ignores accents, and knows English plurals
and the most common Spanish ones. On an Apple M5, a search over 10,000 memories
of 200 words takes about 5 ms (`go test -bench . ./internal/store`).

It looks for words, not for meaning: "car" does not find "vehicle". Agents make up
for part of this by trying other words. See the [design notes](docs/design.md).

## 🔒 Your data

Everything is in `~/.cenote/memory.db`, readable only by your user and **not
encrypted**. Set `CENOTE_DB` to use another file. To back it up while agents are
running:

```sh
sqlite3 ~/.cenote/memory.db ".backup memory-backup.db"
```

Agents are told not to save secrets, but nothing enforces it.

## 🤝 Contributing

Read the [contributing guide](CONTRIBUTING.md), the
[code of conduct](CODE_OF_CONDUCT.md) and the [design notes](docs/design.md).

## 📄 License

[MIT](LICENSE)
