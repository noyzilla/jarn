---
name: jarn-brainstorm
description: "Multi-agent proposal brainstorming and structured design review (,,b): self-driving *.brainstorm.md plans, blind R1 reviews, R2 cross-critique, non-flattened synthesis, Owner Decision Log, and Spec/ADR crystallization."
---

# Skill: jarn-brainstorm

## Use When
- Multi-agent proposal evaluation, structured design review, hypothesis stress-testing, or empirical peer critique (`,,b`, `docs/exp/*.brainstorm.md`, `docs/exp/*.brainstorm.*.md`).
- Distinct from 1:1 scoping (`jarn-consult`) and post-code Git diff audits (`jarn-review`).

## Core Invariants
- **Independent First (Same-Round Blindness):** In round `r<N>`, read `< r<N>` ONLY. NEVER open, read, or grep sibling `*.brainstorm.r<N>-*.md` files even if already on disk (`seen_reviews: []` mandatory in `r1`).
- **Challenge, Not Agree:** Stress-test premises and verify claims empirically against code/data (throwaways in `.scratch/tmp/<exp-id>/<step>/`). Bare agreement without independent verification is banned; `r2` critiques weak reasoning or untested assumptions in `r1` files as well as the root proposal.
- **Evidence over Opinion:** Tag every claim `[FACT]` (verified code/schema), `[EVIDENCE]` (reproducible test/query metric + sample `n`), `[ASSUMPTION]` (unverified premise + falsification check), or `[OPINION]` (trade-off preference).
- **Consolidate, Don't Flatten:** Synthesis writes `<stem>.brainstorm.synthesis.md` grouping findings into `Converged`, `Contested` (competing `[EVIDENCE]` and dissent side-by-side), and `Unresolved` without mutating `<stem>.brainstorm.md` or deleting `.brainstorm.r*.md` prematurely.
- **Owner Has Final Authority:** Consensus is advisory, never mandatory. The Proposal Owner decides final dispositions (`ACCEPTED` | `AMENDED` | `REJECTED` | `DEFERRED`), logged with overridden dissent rationale in `Owner Decision Log`.
- **Bounded Discussion:** Enforce `brainstorm.max_rounds` (default `3`) and **Zero-Delta Stop** — halt new rounds and escalate to Owner Decision whenever a round adds zero net-new `[FACT]`/`[EVIDENCE]` (`new_evidence: false`) or reaches `max_rounds`.

## Namespace & Self-Driving State Machine
Files share prefix `docs/exp/<stem>.brainstorm.` (`<stem>` = `YYMM-<seq>-<slug>`). Resolve the next step from `<stem>.brainstorm.md` frontmatter + `ls docs/exp/<stem>.brainstorm.*.md` (inspect filenames ONLY before confirming allowed reads):
- **Initial Proposal (`<stem>.brainstorm.md` absent):** Switch off `main` (`exp/<stem>`) and write `docs/exp/<stem>.brainstorm.md` via `assets/brainstorm.md` (fallback: `.agents/templates/docs/brainstorm.md`), setting `target_spec`, `Brainstorm Exit Criteria`, `brainstorm.{owner,reviewers,rounds,max_rounds,repro_dir}`, and falsifiable proposals (`P1..Pn`).
- **Round `r1` (`r1-review-<agent>.md` absent & no `r2` started):** Read ONLY `<stem>.brainstorm.md`, `target_spec`, active ADRs, and code/data. Write ONLY `docs/exp/<stem>.brainstorm.r1-review-<agent>.md` via `assets/brainstorm-round.md` (`seen_reviews: []`).
- **Round `r2` (all `reviewers` `r1-review-*` exist & `r2-critique-<agent>.md` absent):** Read `<stem>.brainstorm.md` + all `*.brainstorm.r1-review-*.md` (never `*.r2-*`). Write ONLY `docs/exp/<stem>.brainstorm.r2-critique-<agent>.md`.
- **Synthesis (`rounds` complete or consolidate requested, & `.synthesis.md` absent/stale):** Read root + all `.brainstorm.r*.md`; write `docs/exp/<stem>.brainstorm.synthesis.md` via `assets/brainstorm-synthesis.md` and pause for Owner Decision.
- **Scoped Focus (`r<N>-focus-<agent>`, `N >= 3`):** Run ONLY when `focus_next` / `open_focus_next` is non-empty AND `N <= max_rounds`; write `docs/exp/<stem>.brainstorm.r<N>-focus-<agent>.md`, then refresh `.synthesis.md`.
- **Owner Decision & Close (Owner decides on `.synthesis.md`):**
  - Merge `Consolidation Map` + `Owner Decision Log` into `<stem>.brainstorm.md`; `git rm docs/exp/<stem>.brainstorm.r*.md docs/exp/<stem>.brainstorm.synthesis.md`.
  - Author/update `target_spec` (`docs/specs/<subsys>.md`) + any warranted `docs/adr/XXXX-<slug>.md` (`origin_exp` + two-way `synapses` with archived record; keep `docs/archived/` out of `Spec` `synapses`).
  - Run `git mv docs/exp/<stem>.brainstorm.md docs/archived/<stem>.md` (`crystallization.resolved_to` set), commit, and present `Phase 3` checkpoint (`,,p` | `,,a` | `,,h`).

## Slot Resolution, Commits & Orchestrator Dispatch
- **Agent Slot (`<agent>`):** Explicit arg (`<file> ,,b opus`) -> unambiguous model-family match in unclaimed `reviewers` -> sole remaining unclaimed slot -> clickable picker.
- **Standalone Turn:** Run `jarn-verify --scope "docs/exp/<target-file>"`, commit (`docs(exp): add <exp-id> <step> [<agent>]`), show clickable **Stage Choice UI** (auto-dispatch via Bridge/Subagents, consolidate, scoped `r3`, or Owner Decision), and emit 1-line fenced `text` trigger: `docs/exp/<stem>.brainstorm.md ,,b`.
- **Parallel Orchestrator Dispatch:** Workers write ONLY `docs/exp/<stem>.brainstorm.<step>.md` and `.scratch/tmp/<exp-id>/<step>/**` with **zero Git write commands** and return:
  ```text
  ROUND_STATUS: PASS | BLOCKED
  ROUND_FILE: docs/exp/<stem>.brainstorm.<step>.md
  NEW_EVIDENCE: true | false
  CONTESTED_IDS: <comma-separated IDs or none>
  BLOCKER: <none | exact reason>
  ```
  Orchestrator runs `jarn-verify --scope`, commits the wave once, enforces Zero-Delta Stop, writes `.synthesis.md`, and pauses at **Owner Decision**.
