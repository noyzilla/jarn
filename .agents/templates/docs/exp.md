---
id: "exp-YYMM-01"
title: "[Exploration or Cross-Machine Handoff Title]"
status: active
intent: consult_park # consult_park | cross_machine_execute
branch: "exp/[slug]"
write_scope:
  - "src/[subsystem]/**"
verify_cmd: "<targeted verify command or n/a>"
crystallization:
  target: undecided # spec | adr | howto | code_only | dropped | undecided
  # resolved_to: "docs/specs/<subsystem>.md"
synapses: []
---

# exp-YYMM-01: [Exploration or Cross-Machine Handoff Title]

<!-- Author in Machine-Dense English. Git-tracked for mid-consult parking (,,e) and zero-rsync cross-machine / Cloud VM handoffs. Delete via `git rm` once crystallized before merging to `main`. -->

## Problem & Context
[Architectural question, constraint, or cross-machine objective.]

## Evaluated Options & Decision State
- `[*]` **Chosen**: [Option Name] — [Approach & locked constraints]
- `[!]` **Rejected (Do Not Re-Propose)**: [Option Name] — [1-line rationale]
- `[ ]` **Open Candidate**: [Option Name] — [Pending trade-off check]

## Findings & Session Log

### YYYY-MM-DD
- [Empirical finding, settled constraint, or watchpoint]

## Open Questions & Next Action
- [ ] [Unresolved question to resume in consultation, OR concrete execution step within `write_scope` + `verify_cmd`]
