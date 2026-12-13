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

<!-- Author in Machine-Dense English. Align all identifiers with CONTEXT.md and target code symbols. -->

## Objective
[Exact, self-contained task description. Do not rely on prior chat history.]

## Context Pointers (Read Only These)
- Spec: `docs/specs/[subsystem].md`
- Decision Context & Guardrails: `.scratch/[task-slug]/plan.md` (`Settled` / `Rejected` / `Watchpoints`)
- Active ADRs: `docs/adr/XXXX-<slug>.md`

## Implementation Notes
- [Concrete symbol names, file touchpoints, data shapes, or reference patterns to follow]

## Acceptance Criteria
- [ ] [Testable behavioral assertion]
- [ ] `sh .agents/scripts/jarn-verify.sh --mode safe --scope "src/[subsystem]/*,tests/[subsystem]/*" --cmd "<verify_cmd>"` exits `0`

## Constraints
- Mutate ONLY paths in `write_scope` and never re-propose approaches listed under `Rejected` in `plan.md`.
- Child subagents NEVER execute Git write commands (`commit`, `checkout`, `merge`, `reset`, `stash`) or rename `.done.md`; report `STATUS: PASS | BLOCKED` and `DISCOVERED:` upward to Top-Level Orchestrator per `.agents/rules/jarn-gates.md`.
