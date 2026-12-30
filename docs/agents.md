# Guide for agents

`cenote mcp` is an MCP server over standard input and output. When a client
connects, the server sends it the rules for using the memory, so most agents need
nothing else.

## Tools

| Tool | Input | Output |
|---|---|---|
| `search` | `query`, `tag`, `include_replaced`, `limit` (10 by default, 50 at most); all optional | Best matches first, with `id`, `title`, `snippet`, `tags` and `updated`. Without `query`, the most recent ones |
| `read` | `id` | The full text, its `author`, dates and `related` memories |
| `save` | `title`, `content`; optional `tags`, `replaces` and `related` | The `id`, and `created: false` if the same memory already existed |

- `replaced_by` in a result means that the memory is outdated: read the one with
  that `id`.
- To correct a memory, save the new version with `replaces` set to the old `id`.
  A memory can be replaced once, so there is always a single current version.
- `related` is a list of the `id`s of other memories that help to understand this one.
- The first tag should be the project: the terminal interface groups by it.
- The author is the name that the client gives when it connects.
- There is no tool to delete. People do that in the terminal interface.

## A reminder for your instructions file

If an agent forgets to use its memory, paste this in your `AGENTS.md` or
`CLAUDE.md`:

```markdown
## Memory

Use the `cenote` MCP server as long-term memory.

- Before proposing a design or debugging a recurring error, `search` it.
- After an important decision, a hard bug or a preference of mine, `save` it with
  the reasons, exact names and the project as a tag.
- If it changes an earlier memory, set `replaces`.
- Never save secrets.
```
