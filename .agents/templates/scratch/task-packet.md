---
id: "packet-0000"
mode: autonomous
profile: safe
subsystem: "[subsystem-slug]"
branch: "feat/[task-slug]-[subsystem]"
write_scope:
  - "src/[subsystem]/**"
  - "tests/[subsystem]/**"
read_only:
  - "docs/specs/[subsystem].md"
verify_cmd: "<targeted test & lint command>"
---

# Task Packet: [Short Imperative Title]

## Objective
[Exact, self-contained task description. Do not rely on prior chat history.]

## Context Pointers (Read Only These)
- Spec: `docs/specs/[subsystem].md`
- Active ADRs: `docs/adr/XXXX-<slug>.md`

## Acceptance Criteria
- [ ] [Testable behavioral assertion 1]
- [ ] [Testable behavioral assertion 2]
- [ ] `sh .agents/scripts/jarn-verify.sh --mode safe --scope "src/[subsystem]/*,tests/[subsystem]/*" --cmd "<verify_cmd>"` exits `0`

## Constraints
- Mutate ONLY paths in `write_scope`. If edits outside `write_scope` or ADR changes are required, STOP and return `STATUS: BLOCKED`.
- Return structured report per `.agents/rules/jarn-gates.md`.
