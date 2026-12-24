---
id: "exp-YYMM-01"
title: "[Brainstorm Proposal & Task Title]"
status: active
intent: brainstorm
branch: "exp/YYMM-01-[slug]"
brainstorm:
  owner: "[proposer-agent]"
  reviewers: ["agy/gemini-carbon-high", "agy/claude-opus-high"] # <harness>/<model-family>[-<tier>]; filename slug replaces / with --
  rounds: ["r1", "r2"] # r1 = Independent Review, r2 = Cross-Critique; r3+ = Scoped Focus
  max_rounds: 3
  focus_next: []       # Populated only when opening a scoped r3+ round (e.g. ["P1", "P3"])
  repro_dir: ".scratch/tmp/exp-YYMM-01"
target_spec: "docs/specs/[subsystem].md"
target_adr: undecided  # true | false | undecided
write_scope:
  - "src/[subsystem]/**"
  - "docs/specs/[subsystem].md"
verify_cmd: "<targeted verify command or n/a>"
crystallization:
  target: spec         # spec | adr | spec_and_adr | dropped
  # resolved_to: ["docs/specs/[subsystem].md"] # Set on Owner Decision & Close before git mv to docs/archived/YYMM-01-[slug].md
synapses:
  - "docs/specs/[subsystem].md"
---

# exp-YYMM-01: [Brainstorm Proposal & Task Title]

<!-- [JARN-BRAINSTORM] Self-driving Brainstorm Task Spec (`docs/exp/YYMM-<seq>-<slug>.brainstorm.md`). Load skill `jarn-brainstorm` (`,,b`) and infer next action from `brainstorm` frontmatter + `ls docs/exp/YYMM-<seq>-<slug>.brainstorm.*.md`:
- Independent First (Same-Round Blindness): In `r<N>`, NEVER read sibling `*.brainstorm.r<N>-*.md` files.
- Challenge, Not Agree & Evidence over Opinion: Verify claims against code/data in `.scratch/tmp/exp-YYMM-01/<step>/`; tag every claim `[FACT]`, `[EVIDENCE]`, `[ASSUMPTION]`, or `[OPINION]`.
- Write Lock: Keep application source code and this root `.brainstorm.md` file Read-Only during `r1..rN` and `synthesis`; mutate this file ONLY during `Owner Decision & Close`. -->

## Target Deliverable & Brainstorm Exit Criteria
- **Target Engineering Spec**: `docs/specs/[subsystem].md` ([Exact sections/contracts under review])
- **Potential ADR Scope**: [Cross-cutting `Do-Not-Undo` invariant candidate, or `none`]
- **Brainstorm Exit Criteria**:
  - [Empirical metric, invariant, or code reality check required before modifying `target_spec`]

## Problem & Context
[Architectural problem, dataset/codebase baseline, and boundaries.]

## Proposals & Hypotheses
- `[ ]` **`P1` ([Short Title])**: [Falsifiable proposal] — *Falsification Gate*: [Metric/condition that disproves `P1`]
- `[ ]` **`P2` ([Short Title])**: [Falsifiable proposal] — *Falsification Gate*: [Metric/condition that disproves `P2`]
- `[*]` **`P3` ([Locked Invariant])**: [Baseline constraint to preserve] — *Basis*: `[FACT]` / `[EVIDENCE]`

## Baseline Evidence & Caveats (`owner`, Immutable)
- **Repro Artifacts**: `.scratch/tmp/exp-YYMM-01/task-[owner]/`
- `[FACT]` [Verified code path, schema, or system constraint]
- `[EVIDENCE]` [Baseline metrics, table, and sample size `n`]
- `[ASSUMPTION]` [Known methodological caveat or untested premise for reviewers to stress-test]

<!-- Populated ONLY on Owner Decision & Close (merged from `.brainstorm.synthesis.md` before `git rm *.brainstorm.*.md` and `git mv` to `docs/archived/YYMM-01-[slug].md`):

## Consolidation Map (Non-Flattened)
- **Converged**:
- **Contested (Preserved Dissent)**:
- **Unresolved**:

## Owner Decision Log (Final Authority)
| ID | Disposition (`ACCEPTED` \| `AMENDED` \| `REJECTED` \| `DEFERRED`) | Final Decision & Overridden Dissent Rationale | Crystallized To |
| :--- | :---: | :--- | :--- |
-->
