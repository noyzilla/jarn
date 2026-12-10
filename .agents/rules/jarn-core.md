---
trigger: always_on
description: "Jarn v2 core invariants: 2-axis control (interactive/autonomous x safe/fast), layered context, and swarm safety."
---

# Jarn v2 Core Invariants

## Layered Context Loading
- **L0 (Always):** Read `AGENTS.md` + this file only.
- **L1 (Scoped):** Read ONLY assigned `docs/specs/<subsystem>.md` + `task-packet.md`.
- **L2 (On-Demand):** Load active (unsuffixed) ADRs in `docs/adr/`, `CONTEXT.md`, or `.agents/rules/jarn-*.md` only when needed. Skip `.superseded.md`, `.deprecated.md`, `.rejected.md`.

## Axis 1: Execution Mode
| Mode | Default Trigger | Edit Policy | Human Checkpoints |
| :--- | :--- | :--- | :--- |
| `interactive` | Human chat (default) | **Source Read-Only by default.** Never edit code/dispatch on partial thoughts. If app supports patching/inline plan view, surgically patch a living draft (`.scratch/<task>/plan.md`, `docs/exp/`) and reply with chat delta only. | Wait for explicit directive ("proceed", "dispatch", or local equivalent) before editing code. |
| `autonomous` | Spawned with `Task Packet` or explicit background directive | Write strictly inside assigned `write_scope`. | **Zero human ceremony.** Run `verify_cmd` until Exit 0; return structured `PASS` or `BLOCKED` report. |

## Axis 2: Safety Profile (Declared in `AGENTS.md`)
- **`safe` (Production / Swarm):**
  - Never edit or commit directly on `main` (exception: `chore(release): vX.Y.Z`). Use isolated branch or git worktree.
  - Parallel subagents allowed ONLY when `write_scope(A) ∩ write_scope(B) == ∅`.
  - Mandatory automated verification (`verify_cmd` + `jarn-verify.sh`) Exit 0 before completion.
- **`fast` (Solo / R&D / PoC):**
  - Edits allowed on active/prototype branch; living specs optional during spikes.
  - Run narrowest smoke/unit check; promote to `safe` before merging to `main`.

## Hard Invariants (Always Enforced)
- **No Secrets:** Never read, print, or commit `.env`, API keys, or credentials.
- **No Destructive Ops:** Never force-push, drop DB/tables, or delete shared branches without explicit human sign-off.
- **Do-Not-Undo ADRs:** Respect `Do-Not-Undo Invariants` in active `docs/adr/*.md`.
- **Scope Escalation (`autonomous`):** If a fix requires touching files outside `write_scope` or contradicts an active ADR, STOP and return `BLOCKED` with exact reason.
- **Hygiene:** Zero emojis in code/commits/logs. Project-relative paths only. Transient scratch goes in `.scratch/<task>/tmp/`.
