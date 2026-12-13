---
title: "[Task Name] Swarm Plan"
status: ready_for_handoff
task_slug: "[task-slug]"
target_runner: agy-interactive
profile: safe
---

# Swarm Plan: [Task Name]

<!-- Author all .scratch/<task-slug>/ handoff files in Machine-Dense English for token efficiency and exact code-symbol alignment. -->

- **Objective**: [Concrete outcome and explicit out-of-scope boundary]
- **Integration Branch**: `feat/[task-slug]`
- **Touched Specs**: `docs/specs/[subsystem].md` (`updated` | `unchanged`)
- **Target Runner**: `agy-interactive` (`agy-interactive` | `agy-swarm` | `cloud-autonomous` | `gemini-direct`)

## Decision Context (From Consult)
- **Settled**: [Locked architectural and implementation choices agreed during consultation]
- **Rejected (Do Not Re-Propose)**: [Evaluated alternatives ruled out + 1-line rationale]
- **Watchpoints**: [Edge cases, UI states, or runtime behaviors to verify during execution]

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
sh .agents/scripts/jarn-verify.sh --mode safe --cmd "<full-verify-cmd>"
```
