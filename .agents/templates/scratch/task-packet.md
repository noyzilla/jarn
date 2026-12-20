---
id: "packet-0001"
mode: autonomous
profile: safe
subsystem: "[subsystem-slug]"
branch: "feat/[task-slug]"
write_scope:
  - "src/[subsystem]/**"
  - "tests/[subsystem]/**"
read_only:
  - "docs/specs/[subsystem].md"
  - ".scratch/[task-slug]/plan.md"
verify_cmd: "<targeted test & lint command>"
---

# Task Packet: [Short Imperative Title]

<!-- Author in Machine-Dense English. Must be 100% cold-start self-contained for zero-context runners (agy, Codex, Claude Code, Cloud VM) with zero reliance on prior chat history. -->

## Objective
[Exact, self-contained task description and explicit out-of-scope boundary. Do not rely on prior chat history.]

## Context Pointers (Read Only These)
- Spec: `docs/specs/[subsystem].md`
- Decision Context & Guardrails: `.scratch/[task-slug]/plan.md` (`Settled` / `Rejected` / `Watchpoints`)
- Active ADRs: `docs/adr/XXXX-<slug>.md`

## Implementation Notes
- [Exact file paths and concrete symbol/type/function signatures to add or modify]
- [Data/schema deltas, edge-case invariants, and reference patterns to follow]

## Acceptance Criteria
- [ ] [Testable behavioral assertion]
- [ ] `jarn-verify --mode safe --scope "src/[subsystem]/*,tests/[subsystem]/*" --cmd "<verify_cmd>"` exits `0`

## Constraints
- Mutate ONLY paths in `write_scope` and never re-propose approaches listed under `Rejected` in `plan.md`.
- Child subagents NEVER execute Git write commands (`commit`, `checkout`, `merge`, `reset`, `stash`) or rename `.done.md`; report `STATUS: PASS | BLOCKED` and `DISCOVERED:` upward to Top-Level Orchestrator per `jarn-gates`.
