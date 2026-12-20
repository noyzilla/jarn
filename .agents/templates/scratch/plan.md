---
title: "[Task Name] Swarm Plan"
status: ready_for_handoff
task_slug: "[task-slug]"
target_runner: agy-interactive
profile: safe
---

# Swarm Plan: [Task Name]

<!-- Author all .scratch/<task-slug>/ handoff files in Machine-Dense English for cold-start zero-context execution (zero reliance on prior chat history). -->

- **Objective**: [Concrete outcome and explicit out-of-scope boundary]
- **Integration Branch**: `feat/[task-slug]`
- **Touched Specs**: `docs/specs/[subsystem].md` (`committed` | `unchanged` — commit settled Phase 2 spec updates before spawning Git worktrees so `HEAD` holds the spec and `git status --porcelain` starts clean for `--scope` gates)
- **Target Runner**: `agy-interactive` (`agy-interactive` | `agy-swarm` | `codex` | `claude-code` | `cloud-autonomous` | `gemini-direct`)

## Decision Context (From Consult)
- **Settled**: [Locked architectural choices, exact data/interface shapes, and implementation boundaries]
- **Rejected (Do Not Re-Propose)**: [Evaluated alternatives ruled out + 1-line rationale]
- **Watchpoints**: [Edge cases, invariants, UI states, or runtime behaviors to verify during execution]

## Parallel Waves (Disjoint `write_scope` Required per Wave)

### Wave 1 (Parallel)
- [ ] `packets/0001-<sub-a>.md` — `write_scope: src/a/**,tests/a/**`
- [ ] `packets/0002-<sub-b>.md` — `write_scope: src/b/**,tests/b/**`

### Wave 2 (Depends on Wave 1)
- [ ] `packets/0003-<integration>.md` — `write_scope: src/api/**` (depends: `0001`, `0002`)

## Discovered & Deferred Backlog
- None (Orchestrator queues out-of-scope `DISCOVERED:` items reported by workers here without derailing active waves).

## Integration Verification
```sh
# Cross-subsystem integration/contract command run by Orchestrator after merging waves
jarn-verify --mode safe --cmd "<full-verify-cmd>"
```
