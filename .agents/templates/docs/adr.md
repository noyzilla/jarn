---
id: "adr-0000"
title: "[Decision Title]"
status: active
# origin_exp: "exp-YYMM-01" # Optional two-way link to docs/archived/YYMM-01-<slug>.md brainstorm/exploration record
# superseded_by: "adr-XXXX" # Uncomment and link replacement ADR when renamed to .superseded.md
tags: [adr]
synapses: ["ARCHITECTURE.md"]
---

# adr-0000: [Decision Title]

- **Date**: [YYYY-MM-DD]
- **Status**: Active

## Context & Problem Statement
[2-4 sentences: architectural problem, decision drivers, constraints, and why this cross-subsystem choice is needed now.]

## Decision
[Clear statement of the chosen architectural approach, protocol, or dependency.]

## Do-Not-Undo Invariants
- **Never [prohibited refactor or regression]:** [Why — prevents stateless subagents from undoing this decision.]

## Consequences & Trade-offs
- **Positive Consequences**: [Capabilities enabled, simplicity, safety, or performance gained]
- **Negative Consequences**: [Technical debt, operational cost, constraints, or migration burden accepted]

## Rejected Alternatives
- **`[Alternative Option 1]`**: [Evaluated approach and 1-line reason for rejection]
- **`[Alternative Option 2]`**: [Evaluated approach and 1-line reason for rejection]
