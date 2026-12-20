---
id: "exp-YYMM-01"
title: "[Exploration Draft or Cold-Start Cross-Machine Handoff Title]"
status: active
intent: consult_park # consult_park (*.draft.md) | cross_machine_execute (*.handoff.md)
branch: "exp/[slug]"
target_runner: any # any | codex | agy-swarm | claude-code | cloud-autonomous
write_scope:
  - "src/[subsystem]/**"
  - "tests/[subsystem]/**"
read_only:
  - "docs/specs/[subsystem].md"
verify_cmd: "<targeted verify command or n/a>"
crystallization:
  target: undecided # spec | adr | howto | code_only | dropped | undecided
  # resolved_to: ["docs/specs/<subsystem>.md"] # Set when moving high-value research to docs/archived/YYMM-01-<slug>.md
synapses: []
---

# exp-YYMM-01: [Exploration Draft or Cold-Start Cross-Machine Handoff Title]

<!-- Author in Machine-Dense English. Name solo parked drafts `docs/exp/YYMM-<seq>-<slug>.draft.md` and cold-start execution packets `docs/exp/YYMM-<seq>-<slug>.handoff.md` (for multi-agent brainstorms, use `jarn-brainstorm` + `brainstorm.md` -> `*.brainstorm.md`). `*.handoff.md` files MUST be 100% self-contained with zero reliance on prior chat history. Before merging to `main`: crystallize into Spec/ADR, then `git rm` temporary notes OR `git mv` high-value empirical records to `docs/archived/YYMM-<seq>-<slug>.md` with `resolved_to` set. -->

## Problem & Objective
[Self-contained problem statement, concrete execution or exploration goal, and explicit out-of-scope boundary. Do not rely on prior chat history.]

## Context Pointers & Decision State
- **Read-Only Specs & ADRs**: `docs/specs/[subsystem].md`, `docs/adr/XXXX-<slug>.md`
- `[*]` **Settled / Chosen**: [Locked approach, architectural boundaries, and constraints]
- `[!]` **Rejected (Do Not Re-Propose)**: [Option Name] — [1-line technical rationale]
- `[ ]` **Open Candidate / Watchpoints**: [Edge cases to verify, or pending trade-off check for `*.draft.md`]

## Implementation Touchpoints & Contracts
<!-- Required for `*.handoff.md` (`cross_machine_execute`); optional for `*.draft.md`. -->
- **Files & Symbols**: [Exact project-relative file paths and struct/function/interface signatures to touch]
- **Data & Interface Deltas**: [Input/output schemas, error contracts, and state invariants]

## Acceptance Criteria & Verification
<!-- Required for `*.handoff.md` (`cross_machine_execute`); optional for `*.draft.md`. -->
- [ ] [Testable behavioral assertion]
- [ ] `jarn-verify --mode safe --scope "src/[subsystem]/*,tests/[subsystem]/*" --cmd "<verify_cmd>"` exits `0`

## Findings & Next Action

### YYYY-MM-DD
- [Empirical finding, benchmark, or next concrete consultation/execution action]
