# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/), and the
project follows [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-31

### Added

- Installers for macOS, Linux and Windows: one line, without Go.
- `cenote export` and `cenote import`: copy your memories, or take them to another
  computer.
- A trash that keeps deleted memories for 30 days, with undo, `cenote trash` and
  `cenote restore`.
- `cenote uninstall`: removes Cenote without a network, and asks before deleting the
  memories.
- `cenote`: terminal interface to browse, search, write, edit and delete
  memories, for light and dark terminals.
- A map of how memories connect, an overview with tokens and use, and a review of
  memories that need attention.
- `cenote setup`: a menu to connect the AI clients found on the computer.
- `cenote mcp`: MCP server with the tools `search`, `read` and `save`.
- `cenote search` and `cenote read`: find and read memories from the command line.
- `cenote help`: every command.
- A pixel art cenote when there is nothing to list, with an offering for each memory
  (up to seven).
- Messages in English and Spanish, chosen by the system or with `CENOTE_LANG`.

[Unreleased]: https://github.com/rjamador/cenote/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/rjamador/cenote/releases/tag/v0.1.0
