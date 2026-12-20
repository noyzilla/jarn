---
name: jarn-brainstorm
description: "Multi-agent proposal brainstorming and structured design review (,,b): self-driving *.brainstorm.md plans, blind R1 reviews, R2 cross-critique, non-flattened synthesis, Owner Decision Log, and Spec/ADR crystallization."
---

# Skill: jarn-brainstorm

## Use When
- Multi-agent proposal evaluation, structured design review, hypothesis stress-testing, or empirical peer critique (`,,b`, `docs/exp/*.brainstorm*.md`, `docs/exp/*.brainstorm.*.md`).
- Distinct from 1:1 scoping (`jarn-consult`) and post-code Git diff audits (`jarn-review`).

## Core Invariants (Always Apply)
- **Independent First (Same-Round Blindness):** In round `r<N>`, read `< r<N>` ONLY. NEVER open, read, or grep sibling `*.brainstorm.r<N>-*.md` files even if already on disk (`seen_reviews: []` mandatory in `r1`).
- **Challenge, Not Agree:** Stress-test premises and verify claims empirically against code/data (throwaways in `.scratch/tmp/<exp-id>/<step>/`). Bare agreement without independent verification is banned.
- **Evidence over Opinion:** Tag every claim `[FACT]`, `[EVIDENCE]`, `[ASSUMPTION]`, or `[OPINION]`.
- **Consolidate, Don't Flatten:** Synthesis preserves `Converged`, `Contested` (side-by-side dissent), and `Unresolved` without mutating `<stem>.brainstorm.md` or deleting `.brainstorm.r*.md` prematurely.
- **Owner Has Final Authority:** Consensus is advisory, never mandatory. Final dispositions (`ACCEPTED` | `AMENDED` | `REJECTED` | `DEFERRED`) belong to the Proposal Owner in `Owner Decision Log`.
- **Bounded Discussion:** Enforce `brainstorm.max_rounds` (default `3`) and **Zero-Delta Stop** (`new_evidence: false`).

## Slot Resolution
- Explicit arg (`<file> ,,b opus`) -> unambiguous model-family match in unclaimed `reviewers` -> sole remaining unclaimed slot -> clickable picker.

## Route Table (Read ONE Matching Leaf Only)
Files share prefix `docs/exp/<stem>.brainstorm.` (`<stem>` = `YYMM-<seq>-<slug>`). Resolve next step from `<stem>.brainstorm.md` frontmatter + `ls docs/exp/<stem>.brainstorm.*.md` (inspect filenames ONLY before confirming allowed reads):

| State / Condition | Read Leaf File | Template / Output |
| :--- | :--- | :--- |
| `<stem>.brainstorm.md` absent (open new topic) | `references/init-proposal.md` | `assets/brainstorm.md` -> `docs/exp/<stem>.brainstorm.md` |
| `r1-review-*`, `r2-critique-*`, or `r<N>-focus-*` (`N <= max_rounds`) | `references/round-protocol.md` | `assets/brainstorm-round.md` |
| `rounds` complete (or Zero-Delta Stop) & `.synthesis.md` absent/stale | `references/synthesis.md` | `assets/brainstorm-synthesis.md` |
| Orchestrator spawning parallel workers | `references/orchestrator-dispatch.md` | `ROUND_STATUS` return contract |
| Owner submits final decision on `.synthesis.md` | `references/crystallization.md` | `docs/specs/`, `docs/adr/`, `docs/archived/` |
