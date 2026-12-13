---
name: jarn-summary
description: "Interactive-mode synthesizer of agreed scope, active specs, zero-token packet status, open decisions, and next actions."
---

# Skill: jarn-summary

## Use When
- `interactive` mode only: user asks to summarize current scope, task state, or next steps after discussion (`,,s`).
- Never load in `autonomous` subagent runs.

## Procedure
- **Zero-Token Filename Scan First:** List `.scratch/<task>/packets/` filenames (`ls`) to count pending (`.md`), `.done.md`, `.blocked.md`, `.deferred.md`, and `.dropped.md` packets without reading completed bodies.
- **Gather Remaining State:** Check recent conversation agreements, touched `docs/specs/`, `.scratch/<task>/plan.md` (including `Discovered & Deferred Backlog`), root `TASK.md`, and `git status -sb`.
- **Emit Concise Digest (zero emojis):**
  - **Agreed Scope:** Confirmed requirements, revisions, and target `docs/specs/` files.
  - **Task / Wave Status:** Counts and statuses of packets (`done`, `blocked`, `deferred`, `ready`) plus `Discovered & Deferred` queue.
  - **Open Decisions:** Unresolved trade-offs or blockers needing human input.
  - **Next Action:** Single concrete next step or explicit directive needed to proceed/dispatch.
