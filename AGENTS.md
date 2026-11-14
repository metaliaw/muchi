# Project Instructions

This project uses the shared Dove Canon working checkout.
The source lives at `../../cangrejometralleta/dove-canon`, on local `main`.
It includes unpublished commits and working-tree changes.

Read its `RULES.md`, `VALUES.md` and `PATTERNS.md` indexes first.
Read rule bodies only when the current task invokes them.
Resolve links under `.agents/agents` and `.agents/skills` to their physical
source before following relative references.
Commands and edits target this project, not the shared source.

## Local overrides

- DeLaCase is off here, for good. Write with standard capitalization in both
  languages; do not apply it or suggest it.
- The product name is written MUCHI, in capitals.
- The frontend is React. Vue is history, recorded in
  [docs/web-migration.md](docs/web-migration.md).

Dove lives in `.agents/agents/dove.md`.
The Codex adapter lives in `.codex/agents/dove.toml`.
Project-specific skills alongside the shared links remain local.
