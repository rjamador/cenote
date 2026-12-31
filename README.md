<div align="center">

<img src="docs/images/cenote.png" width="352" alt="Pixel art of a cenote cut in half: jungle above, a beam of light, and offerings that glow under the water">

# cenote

**One local memory for all your AI agents, that you can see and edit.**

[![CI](https://github.com/rjamador/cenote/actions/workflows/ci.yml/badge.svg)](https://github.com/rjamador/cenote/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![Status](https://img.shields.io/badge/status-early-orange)

**English** · [Español](README.es.md)

<img src="docs/images/demo.png" width="840" alt="Cenote in a terminal: recent memories on the left, the selected one on the right">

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
  memory is marked as replaced, and only you can delete. What you delete stays in
  the trash for 30 days.
- **Live.** What an agent saves appears on your screen within a second.

## 📦 Install

On macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/rjamador/cenote/main/install.sh | sh
```

On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/rjamador/cenote/main/install.ps1 | iex
```

Nothing else is needed. The [script](install.sh) downloads the program for your
system, compares it with its checksum, puts it in a folder of your user and adds
that folder to your `PATH`. It never asks for an administrator password. Run the
same line again to update.

<details>
<summary>Other ways</summary>

- **By hand:** download the file for your system from
  [Releases](https://github.com/rjamador/cenote/releases/latest).
- **With Go 1.26 or newer:**
  `go install github.com/rjamador/cenote/cmd/cenote@latest`. It goes to
  `~/go/bin`, which has to be in your `PATH`.

</details>

<details>
<summary>Uninstall</summary>

```sh
cenote uninstall
```

It works without a network. It shows what it is going to remove and asks first,
then disconnects your agents, deletes the program and cleans your `PATH`.

**Your memories stay** in `~/.cenote/memory.db`, in case you come back, unless you
type `delete` when it asks about them. That cannot be undone.

In a script, `cenote uninstall --yes` does not ask and keeps the memories; add
`--delete-memories` to delete them too. If your terminal does not find `cenote`,
[uninstall.sh](uninstall.sh) and [uninstall.ps1](uninstall.ps1) look for it.

</details>

## 🤖 Connect your agents

```sh
cenote setup
```

It finds the AI clients on your computer and lets you choose which ones can use
your memories. Run it again to add or remove any of them.

<p align="center">
  <img src="docs/images/setup.png" width="640" alt="The setup menu: a list of the clients found, each with its configuration file and a mark to choose it">
</p>

It knows Claude Code, Claude Desktop, Codex, Cursor, VS Code, Gemini CLI,
Antigravity, Windsurf and OpenCode. It only changes its own entry in their
settings, and writes the full path of `cenote`, so clients find it even if it is
not in your `PATH`. In a script, name them: `cenote setup claude-code codex`.

Any other client that runs MCP servers over stdio can use the command
`cenote mcp`. The server tells agents when to search and when to save. The
[guide for agents](docs/agents.md) has the tools, and a text for your
`AGENTS.md` or `CLAUDE.md` if they need a reminder.

## 🚀 Use it yourself

```sh
cenote                  # browse, search and edit
cenote search <words>   # find the ones that match (ten; --all for the rest)
cenote read <id>        # read one
cenote trash            # see the deleted ones; cenote restore <id> brings one back
cenote help             # everything else
```

<p align="center">
  <img src="docs/images/cli.png" width="640" alt="The output of cenote search: ten results, each with its number, title, age and tags">
</p>

<p align="center">
  <img src="docs/images/search.png" width="640" alt="Searching for cart: matches are underlined, and the memory that was replaced points to the new one">
</p>

| Key | Action |
|:---:|---|
| `↑` `↓` or `j` `k` | Move, or scroll while reading |
| `enter` / `esc` | Read / go back |
| Mouse wheel | Scroll the list or the text below the pointer |
| `1` `2` `3` `4` | Memories, connections, overview, review |
| `c` | See what this memory connects to |
| `/` | Search while you type |
| `n` / `e` | Write a new memory / edit this one, in your `$EDITOR` |
| `d` | Move to the trash, after asking |
| `y` | Copy the text |
| `u` | Undo the last deletion |
| `t` | See the trash, to restore (`u`) or delete for good (`d`) |
| `r` | Show or hide replaced memories |
| `q` | Quit |

To select text with the mouse, hold `Fn` in Terminal.app, `Option` in iTerm2 or
`Shift` in most others.

### See how they connect

<p align="center">
  <img src="docs/images/map.png" width="840" alt="The map of connections: each project has its own shape and color, and lines join related memories">
</p>

Every memory is a point, and each project has its own shape and color. Bright
lines are links that an agent saved; dim ones join memories that share uncommon
tags. Move with the arrows, and press `space` to see only what surrounds a
memory.

### Know what you have, and what it costs

<p align="center">
  <img src="docs/images/overview.png" width="840" alt="The overview: totals, a calendar of saved memories, projects, tokens sent each day and the heaviest memories">
</p>

- **Overview:** what you saved each day, your projects and topics, how many tokens
  agents receive from Cenote, the memories that weigh the most, the most read,
  and the searches that found nothing. Tokens are estimates (`≈`).
- **Review:** possible secrets, duplicates, very long memories and
  memories without tags.

The colors follow the background of your terminal, [light](docs/images/light.png) or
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
encrypted**. Set `CENOTE_DB` to use another file.

To make a copy, or to take your memories to another computer:

```sh
cenote export            # writes cenote-<date>.json here
cenote import copy.json  # there
```

A copy has the texts, tags, dates, authors and connections, but not the trash.
Importing never changes the text of a memory that you already have, and doing it
twice adds nothing.

The same file has a log of what agents searched, read and saved, for the
overview. It never leaves your computer, and entries older than a year are
deleted.

Agents are told not to save secrets, but nothing enforces it.

## 🤝 Contributing

Read the [contributing guide](CONTRIBUTING.md), the
[code of conduct](CODE_OF_CONDUCT.md). To understand the project:

- [Architecture](docs/architecture.md): how the program works.
- [Design notes](docs/design.md): why it is this way.
- [Repository guide](docs/repository.md): files, checks and releases.

## 📄 License

[MIT](LICENSE)
