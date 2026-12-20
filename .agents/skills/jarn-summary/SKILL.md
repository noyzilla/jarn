---
name: jarn-summary
description: "Interactive-mode synthesizer of agreed scope, active specs, zero-token packet and brainstorm/exp status, open decisions, and next actions."
---

# Skill: jarn-summary

## Use When
- `interactive` mode only: user asks to summarize current scope, task state, active brainstorm progress, or next steps after discussion (`,,s`).
- Never load in `autonomous` subagent runs.

## Procedure
- **Zero-Token Filename Scan First:**
  - List `.scratch/<task>/packets/` filenames (`ls`) to count pending (`.md`), `.done.md`, `.blocked.md`, `.deferred.md`, and `.dropped.md` packets without reading completed bodies.
  - List `docs/exp/` filenames (`ls`) to classify active `.brainstorm.md` tasks (counting completed `.brainstorm.r1-review-*`, `.brainstorm.r2-critique-*`, `.brainstorm.r*-focus-*`, and `.brainstorm.synthesis.md` children), `.draft.md` parked drafts, and `.handoff.md` Cloud packets.
- **Gather Remaining State:** Check recent conversation agreements, touched `docs/specs/`, `.scratch/<task>/plan.md` (including `Discovered & Deferred Backlog`), root `TASK.md`, and `git status -sb`.
- **Emit Concise Digest (zero emojis):**
  - **Agreed Scope:** Confirmed requirements, revisions, and target `docs/specs/` files.
  - **Task / Brainstorm Status:** Packet counts (`done`, `blocked`, `deferred`, `ready`), active `docs/exp/` brainstorm round progress (`R1`/`R2`/`Synthesis`/`Awaiting Owner`), and `Discovered & Deferred` queue.
  - **Open Decisions:** Unresolved trade-offs or blockers needing human/Owner input.
  - **Next Action:** Single concrete next step or explicit directive needed to proceed/dispatch.
