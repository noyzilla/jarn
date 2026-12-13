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
  # resolved_to: "docs/specs/<subsystem>.md" # Set when moving high-value research to docs/archived/<slug>.md
synapses: []
---

# exp-YYMM-01: [Exploration or Cross-Machine Handoff Title]

<!-- Author in Machine-Dense English. Git-tracked for mid-consult parking (,,e) and zero-rsync cross-machine / Cloud VM handoffs. Once crystallized into Spec/ADR: `git rm` temporary notes before merging to `main`, OR `git mv` records with valuable benchmarks/historical reasoning to `docs/archived/<slug>.md` with `resolved_to` set. -->

## Problem & Context
[Architectural question, constraint, or cross-machine objective.]

## Evaluated Options & Decision State
- `[*]` **Chosen**: [Option Name] — [Approach & locked constraints]
- `[!]` **Rejected (Do Not Re-Propose)**: [Option Name] — [1-line rationale]
- `[ ]` **Open Candidate**: [Option Name] — [Pending trade-off check]

## Findings & Session Log

### YYYY-MM-DD
- [Empirical finding, benchmark, settled constraint, or watchpoint]

## Open Questions & Next Action
- [ ] [Unresolved question to resume in consultation, OR concrete execution step within `write_scope` + `verify_cmd`]
