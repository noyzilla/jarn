---
trigger: always_on
description: "Jarn v2 core invariants: 2-axis control, adaptive checkpoints, 1-to-1 ,, hotkeys, layered context, and swarm safety."
---

# Jarn v2 Core Invariants

## Layered Context Loading
- **L0 (Always):** Read `AGENTS.md` + this file only.
- **L1 (Scoped):** Read ONLY assigned `docs/specs/<subsystem>.md` + `.scratch/<task>/plan.md` / `packets/*.md` (or `docs/exp/*.md`).
- **L2 (On-Demand):** Load active (unsuffixed) `docs/adr/*.md`, `CONTEXT.md`, or `.agents/rules/jarn-*.md` only when needed. Skip `.superseded.md`, `.deprecated.md`, `.rejected.md`.

## Axis 1: Execution Mode, Checkpoints & Hotkeys
- **`interactive` (default):** **Source Read-Only.** Patch living drafts (`.scratch/<task>/plan.md`, `docs/exp/`) surgically; reply with chat delta only. When plan settles (if no hotkey passed), use native clickable choice UI first, else `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`.
- **`autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`, `proceed <plan>`):** Zero ceremony. Write inside `write_scope`, run `verify_cmd` to Exit 0, return `PASS`/`BLOCKED`.
- **1-to-1 Hotkeys (`,,<k>`, case-insensitive, standalone or trailing):**
  - `,,p` Proceed (edit + `verify_cmd`, pause pre-commit) | `,,a` Auto (`autonomous` to Exit 0 + atomic commits)
  - `,,h` Local Handoff (English `.scratch/<task>/plan.md` + `packets/`; `,,h cloud` for cloud; resume via `resume|proceed <plan>`)
  - `,,e` Explore / Cross-Machine Git Handoff (English `docs/exp/YYMM-<seq>-<slug>.md` on non-`main` branch; `git rm` pre-`main` merge)
  - `,,c` Commit | `,,m` Verify + Merge + cleanup | `,,s` Status | `,,t` Test | `,,d` Discard (`git restore .`)

## Axis 2: Safety Profile (`AGENTS.md`)
- **`safe` (Prod / Swarm):** Never edit/commit on `main` (except `chore(release): vX.Y.Z`). Isolate parallel tasks (`write_scope A ∩ B == ∅`) in native worktrees or `.scratch/worktrees/<slug>`; remove post-merge. Require `verify_cmd` + `jarn-verify.sh` Exit 0.
- **`fast` (Solo / R&D):** Prototype edits allowed; promote to `safe` pre-`main` merge.

## Hard Invariants
- **No Secrets / Destructive Ops:** Never touch `.env`/keys or force-push/drop DB without explicit sign-off.
- **ADR Locks & Scope:** Respect `Do-Not-Undo` in active `docs/adr/*.md`. In `autonomous`, STOP (`BLOCKED`) if edits outside `write_scope` are required.
- **Hygiene:** Zero emojis in code/commits/logs. Project-relative paths only. Throwaways in `.scratch/<task>/tmp/`.
