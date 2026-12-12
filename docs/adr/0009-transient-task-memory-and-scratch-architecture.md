---
id: "adr-0009"
title: "Transient Task Memory and .scratch Directory Architecture"
status: active
tags: [adr, scratch, packets, handoff, worktrees, v2]
synapses: ["ARCHITECTURE.md", "AGENTS.md", "docs/specs/transient-task-memory.md", ".agents/rules/jarn-conventions.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# adr-0009: Transient Task Memory and .scratch Directory Architecture

- **Date**: 2026-10-02
- **Status**: Active

## Context
Tracking active in-flight sub-tasks inside a single git-tracked root `TASK.md` or dropping temporary scripts, mock payloads, and cross-agent handoff notes in the repository root causes token bloat, git diff noise, pre-merge cleanup overhead, and mid-flight agent derailment.

## Decision
Establish a git-ignored **Transient Task Memory Architecture** under `.scratch/`:
- **Workspace Layout**:
  - `.scratch/tmp/`: Task-agnostic throwaway scripts, release note drafts, and logs.
  - `.scratch/worktrees/<slug>/`: Sandbox-safe isolated git worktrees for parallel tasks and Swarm waves (`safe` mode).
  - `.scratch/<task-slug>/plan.md`: Branch mission objective, `Decision Context` (`Settled`, `Rejected`, `Watchpoints`), `target_runner`, and parallel wave manifest.
  - `.scratch/<task-slug>/packets/XXXX-<slug>.md`: Self-contained `Task Packet` units with explicit `write_scope` and `verify_cmd`.
  - `.scratch/<task-slug>/tmp/`: Branch-specific throwaway scripts, mock payloads, and trace logs.
- **Machine-Dense English Handoffs (`,,h` vs `,,e`)**: Regardless of interactive chat language, `.scratch/<task-slug>/plan.md` and `packets/*.md` (`,,h` local handoffs) are authored strictly in Machine-Dense English (`en`) to minimize subword token usage and eliminate code-symbol drift across tools; cross-machine / Cloud VM handoffs pair with git-tracked `docs/exp/YYMM-<seq>-<slug>.md` (`,,e`, removed via `git rm` pre-`main` merge).
- **Zero-Token Filename Lifecycle Postfixes**: `.md` (ready), `.done.md` (verified Exit `0`), `.blocked.md` (`blocked_by` declared; max block depth = 2, DAG only), `.deferred.md` (moved to root `TASK.md`), and `.dropped.md` (cancelled).
- **Never Derail Workflow**: Mid-flight discoveries outside the active step are queued as new `packets/XXXX-<slug>.md` files rather than derailing current packet verification.

## Do-Not-Undo Invariants
- **Never remove `.scratch/` from `.gitignore` or commit transient `.scratch/` files to Git:** Permanent contracts belong in `docs/specs/` and macro backlog items in root `TASK.md`.
- **Never place temporary scripts, payloads, or logs in the project root or outside a `tmp/` subdirectory:** Enforces Zero Root Pollution and clean `git status`.
- **Never author `.scratch/<task-slug>/` AI-to-AI handoff packets in non-English prose:** Preserves token efficiency and direct alignment with English codebase identifiers.

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: Pristine `git status`, zero cleanup commits before merge, deterministic local cross-agent handoffs (`,,h` between `Gemini App` and `agy`), and zero-token packet status scanning; cross-machine / Cloud VM handoffs use git-tracked `docs/exp/` (`,,e`, removed via `git rm` pre-`main` merge) or SSH/`rsync` (`,,h cloud`) without tracking `.scratch/` in Git.
- **Rejected**: `Monolithic Git-Tracked Root TASK.md for Sub-Tasks` — causes diff churn, merge conflicts across waves, and pre-merge cleanup ceremonies.
- **Rejected**: `Ad-Hoc Root Scratch Files` — pollutes working tree and risks committing throwaway scripts or mock credentials.
