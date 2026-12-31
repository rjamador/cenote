# Architecture

How the program works, for whoever is going to change it. The reasons behind the
main choices are in the [design notes](design.md), and how the repository is
tested and released is in the [repository guide](repository.md).

## The parts

```mermaid
flowchart TD
  main[cmd/cenote] --> tui[internal/tui]
  main --> mcpserver[internal/mcpserver]
  main --> setup[internal/setup]
  main --> store[internal/store]
  tui --> insight[internal/insight]
  tui --> setup
  tui --> text[internal/text]
  tui --> store
  mcpserver --> insight
  mcpserver --> store
  insight --> store
  main --> text
```

| Package | What it does | What it must not do |
|---|---|---|
| `cmd/cenote` | Reads the arguments and calls the rest | Hold logic of its own |
| `internal/store` | The only one that speaks SQL: schema, saving, search, trash, copies, usage log | Know who is asking |
| `internal/insight` | Works out connections, token estimates and problems from memories already loaded | Read or write the database |
| `internal/mcpserver` | The three tools for agents and their instructions | Offer a way to delete or overwrite |
| `internal/setup` | Edits the settings of each AI client, and undoes the installation | Touch anything that Cenote did not add |
| `internal/tui` | Everything that a person sees, also the output of commands | Draw stored text without `plain` |
| `internal/text` | Messages in English and Spanish | |

## What happens when an agent saves

1. The client starts `cenote mcp` and sends JSON over standard input.
2. `mcpserver` turns the call into a `store.Draft`. The author is the name that
   the client gave when it connected.
3. `store.Save` cleans the title and tags and, in one transaction, looks for an
   identical memory, inserts the new one, marks the one it replaces and adds the
   links. Triggers keep the search index up to date.
4. `mcpserver` adds a row to the usage log. If that fails, the save still counts.
5. An open interface asks `PRAGMA data_version` once per second. The number
   changed, so it reads the list again and the memory appears.

## The database

One SQLite file, `~/.cenote/memory.db`, in WAL mode. The schema is in
`migrations`, in `internal/store/store.go`.

| Table | Contents |
|---|---|
| `memories` | Title, content, tags separated by commas, author, dates (Unix seconds) and `replaced_by` |
| `memories_fts` | FTS5 index of title, content and tags. It stores no text of its own |
| `links` | Pairs of memories and their relation. Agents create `relates_to`; the interface also understands `depends_on`, `contradicts` and `supersedes` |
| `trash` | Deleted memories, as JSON, with their links. They go for good after 30 days, when a program opens the database |
| `uses` | What agents asked for: when, which client and tool, the search, and the estimated tokens of the answer. Rows last a year |

`user_version` holds how many migrations ran. To change the schema, **add** a
migration at the end; never edit one that was released. A program that finds a
newer version than it knows stops with an error, so after an update every
running `cenote mcp` has to be started again.

## Search

`matchExpr` turns what was typed into an FTS5 expression: common words are
dropped, each word is quoted, and words of three letters or more also match
longer ones. Any word is enough to match. The order is:

1. Memories of a project named in the search. A project is the first tag.
2. BM25, where the title counts four times and the tags twice.
3. The most recent.

## Connections, tokens and problems

- **Connections** are, from strongest to weakest: replacements, saved links, and
  similar tags. Similarity is the cosine of the tags weighed by how uncommon they
  are. Two memories need two tags in common, and each one proposes at most three.
- **Tokens** are estimated by counting characters, so they are good to compare
  and not to bill.
- **Duplicates** share at least 60% of their words. Only pairs with an uncommon
  word in common are compared, which finds the same ones much faster.

## The interface

`tui.go` holds the state and the keys, following Bubble Tea: `Update` changes the
model and `View` draws it. Each view has its own file.

| File | Contents |
|---|---|
| `list.go` | View 1: search box, list and reader |
| `graph.go`, `layout.go`, `canvas.go` | View 2: what the map shows, where each point goes, and drawing lines with braille characters |
| `stats.go`, `charts.go` | Views 3 and 4: overview and review, and their charts |
| `setup.go` | The menu of `cenote setup` |
| `print.go` | Output of `search`, `read`, `help` and the other commands |
| `editor.go` | Writing memories in the editor of the user |
| `art.go` | The pixel art cenote of the empty screens. Two pixels fit in a cell, and it is not drawn without colors |
| `render.go`, `theme.go` | Shared pieces: boxes, Markdown, highlights and colors |

The views other than the list share an `analysis` of all memories. It is computed
when first needed and thrown away when the database changes.

## Setup

`internal/setup/setup.go` has the list of clients: where each one keeps its
settings, how to know if it is installed, and its format. **To support another
client** that uses `mcpServers` in JSON, one line there is enough. `json.go` and
`toml.go` edit the text in place, and `replace` writes it in one step.

`cenote uninstall` disconnects the clients, deletes the program (`uninstall.go`),
undoes what the installers did to the `PATH` (`path_other.go`, `path_windows.go`)
and, only if the person asks, deletes the memories. They go last: if something
fails before, they are still there. If `install.sh` or `install.ps1` change what
they write, change those files too.

## Speed

Measured on an Apple M5 with `go test -bench . ./...`:

| Task | Time |
|---|---|
| Search 10,000 memories of 200 words | 4.4 ms |
| Review 1,000 memories of 200 words and connect them | 120 ms |
