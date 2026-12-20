---
trigger: always_on
description: "Jarn v2 core invariants: 3-phase flow, engineering backbone, chain-of-command, 1-to-1 ,, hotkeys, and L2 routing."
---

# Jarn v2 Core Invariants

## Layered Context Loading & L2 Routing
- **L0 (Always):** Read `AGENTS.md` + this file only.
- **L1 (Scoped):** Read ONLY assigned `docs/specs/<subsys>.md` + `.scratch/<task>/plan.md` / `packets/*.md` (or `docs/exp/*.md`).
- **L2 (On-Demand):** Load when triggered: `jarn-naming` + `jarn-conventions` before naming/coding/committing; `jarn-architecture` + `jarn-spec` before specs; `jarn-consult` for 1:1 discovery/handoffs; `jarn-brainstorm` for `,,b` or `*.brainstorm*.md`; `jarn-gates` + `jarn-review` before review/merge. Skip `.superseded.md`, `.deprecated.md`, `.rejected.md`, `.done.md`, `.dropped.md`.

## Engineering Backbone & Safety Brakes
- **Anti-Sycophancy:** Never agree or pivot merely for user pushback. Challenge flawed premises, YAGNI violations, and churn with concrete evidence; revise a sound design ONLY on new facts or explicit trade-off override.
- **Ambiguous Brake & Branch Guard:** Fall back to Read-Only if directive lacks concrete scope; warn before switching tasks/branches over uncommitted work.

## Execution Sequence, Hotkeys & Chain-of-Command
- **3-Phase Flow (`interactive`):** `Phase 1` (Consult Read-Only) -> `Phase 2` (finish `docs/specs/<subsys>.md` off `main`) -> `Phase 3` (STOP with clickable UI: `Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Brainstorm ,,b` | `Explore ,,e`).
- **`autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`, `proceed <plan>`):** Edit ONLY in `write_scope`, verify to Exit 0, emit `PASS`/`BLOCKED`.
- **Chain-of-Command:** Boost scouts stay Read-Only (`.scratch/<task>/tmp/<id>/`); workers never run Git writes (`commit`/`checkout`/`merge`/`stash`/`reset`) or rename `.done.md`; Orchestrator holds sole Git write and `.done.md` authority.
- **1-to-1 Hotkeys (`,,<k>`):** `,,p`=proceed | `,,a`=auto | `,,h`=`.scratch/<task>/` (`,,h cloud`) | `,,b`=`*.brainstorm.md` | `,,e`=`docs/exp/*.{draft,handoff}.md` | `,,c`=commit | `,,m`=verify+merge+cleanup | `,,s`=status | `,,t`=test | `,,d`=discard.

## Hard Invariants (`safe` Profile)
- Never edit/commit `main` (`chore(release): vX.Y.Z` only). Isolate parallel (`write_scope A∩B==∅`) in worktrees/`.scratch/worktrees/<slug>`; remove post-merge.
- No `.env`/keys or destructive ops (DB drop, `force-push`, bulk `rm`) without approval. Honor `Do-Not-Undo` ADRs. Zero emojis; relative paths.
