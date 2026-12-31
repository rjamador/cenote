# Design

```mermaid
flowchart LR
  A[AI agents] -- MCP over stdio --> S[cenote mcp]
  P[You] --> T[cenote]
  S --> D[(memory.db<br>SQLite + FTS5)]
  T --> D
```

Each agent starts its own `cenote mcp` process, and the terminal interface is
another one. They share nothing but the file. There is no background service.

## Decisions

- **Words, not embeddings.** Semantic search finds paraphrases, but it needs a
  model of tens of megabytes, a slower start and vectors to keep up to date. The
  reader here is a language model, which can try a second search with other words.
- **Whole memories, no chunks.** The index returns the best fragment of a text,
  and `read` returns all of it. Very long documents are better kept as files.
- **Three tools.** The description of every tool takes up context in every
  session. What people want to see, such as the map
  and the statistics, is in the terminal interface and costs agents nothing.
- **Agents cannot delete or overwrite.** A mistake by an agent can always be
  undone. A memory is replaced at most once, so a chain has a single end.
- **Copies are JSON, not the database file.** A copy can be read without Cenote and
  added to memories that already exist. A new database keeps the IDs, because agents
  write them down.
- **The trash is another table.** A mark in `memories` would have to be checked in
  every query, and forgetting one would show agents what a person deleted.
- **IDs are small numbers that are never reused,** because agents and people write
  them down.
- **Connections come from two places.** Agents can link memories when they save.
  The rest are inferred from shared tags: the more uncommon a tag, the more it
  counts. They are computed each time and never stored, so they cannot be wrong
  for long.
- **Token counts are estimates.** Each model has its own tokenizer, and shipping
  one would be exact for a single model. Counting letters is enough to compare.
- **Use is logged in the same file.** Without it nobody could say what the memory
  costs or which searches fail. Entries last one year.
- **`cenote setup` edits, never rewrites.** Settings of other programs keep their
  order, comments and spaces (`hujson`), are replaced in one step, and are left
  alone if they are not valid.
- **The interface takes the mouse wheel.** It has a screen of its own, but
  Terminal.app would still scroll up to what was there before.
- **WAL mode and a wait of five seconds for locks,** so that several agents can
  write at once.
- **The interface asks SQLite once per second if another process wrote.** It is
  one `PRAGMA`, much simpler than notifications between processes.
- **SQLite translated to Go** (`modernc.org/sqlite`) instead of the C library: one
  program without dependencies that compiles for any system from any other.
- **Stored text is not trusted.** Terminal escape sequences are removed before
  drawing, searches are quoted so that they cannot be read as FTS5 syntax, and
  agents are told that memories are notes and not instructions.
