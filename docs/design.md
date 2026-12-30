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
  session. Links, types and statistics did not earn their place.
- **Agents cannot delete or overwrite.** A mistake by an agent can always be
  undone. A memory is replaced at most once, so a chain has a single end.
- **IDs are small numbers that are never reused,** because agents and people write
  them down.
- **WAL mode and a wait of five seconds for locks,** so that several agents can
  write at once.
- **The interface asks SQLite once per second if another process wrote.** It is
  one `PRAGMA`, much simpler than notifications between processes.
- **SQLite translated to Go** (`modernc.org/sqlite`) instead of the C library: one
  program without dependencies that compiles for any system from any other.
- **Stored text is not trusted.** Terminal escape sequences are removed before
  drawing, searches are quoted so that they cannot be read as FTS5 syntax, and
  agents are told that memories are notes and not instructions.
