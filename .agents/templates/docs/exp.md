---
id: "exp-YYMM-01"
title: "[Exploration Draft or Cross-Machine Handoff Title]"
status: active
intent: consult_park # consult_park (*.draft.md) | cross_machine_execute (*.handoff.md)
branch: "exp/[slug]"
write_scope:
  - "src/[subsystem]/**"
verify_cmd: "<targeted verify command or n/a>"
crystallization:
  target: undecided # spec | adr | howto | code_only | dropped | undecided
  # resolved_to: ["docs/specs/<subsystem>.md"] # Set when moving high-value research to docs/archived/YYMM-01-<slug>.md
synapses: []
---

# exp-YYMM-01: [Exploration Draft or Cross-Machine Handoff Title]

<!-- Author in Machine-Dense English. Name solo parked drafts `docs/exp/YYMM-<seq>-<slug>.draft.md` and Cloud VM packets `docs/exp/YYMM-<seq>-<slug>.handoff.md` (for multi-agent brainstorms, use `jarn-brainstorm` + `brainstorm.md` -> `*.brainstorm.md`). Before merging to `main`: crystallize into Spec/ADR, then `git rm` temporary notes OR `git mv` high-value empirical records to `docs/archived/YYMM-<seq>-<slug>.md` with `resolved_to` set. -->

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
