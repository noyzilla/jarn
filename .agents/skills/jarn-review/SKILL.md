---
name: jarn-review
description: "Role-agnostic automated gate runner for human or AI reviewers: runs jarn-verify.sh (--pre-merge before merge), audits write_scope/parity/ADRs/No-Slop/TASK.md, emits APPROVE or REQUEST_CHANGES."
---

# Skill: jarn-review

## Use When
- Auditing an Executor's branch or `Task Packet` output before merge (`,,m`), usable by either a human reviewer or an independent Reviewer AI.
- For pre-code multi-agent proposal brainstorming (`docs/exp/*.brainstorm*.md`), use `jarn-brainstorm` (`,,b`) instead.

## Procedure
- **Inspect Surface:** Run `git status --porcelain` and `git diff --stat`. Read the governing `Task Packet` (if present) and target `docs/specs/<subsystem>.md`.
- **Run Automated Gate Script:**
  ```sh
  sh .agents/scripts/jarn-verify.sh --mode <safe|fast> [--pre-merge] [--scope "<write_scope>"] [--check-sizes] [--cmd "<verify_cmd>"]
  ```
  - Pass `--pre-merge` before merging to `main` (`,,m`) so uncrystallized `docs/exp/*.md` or unclosed `*.brainstorm.*.md` files block premature merges.
  - Never run linters/tests for untouched stacks (`Targeted Verification Invariant`).
- **Audit Parity, Quality, Accountability & ADR Locks:**
  - **Spec & Scope Parity:** Spec-altering changes update `docs/specs/<subsystem>.md` in lockstep; zero unrequested flags/shims or unapproved dependencies (`No Spec, No Code`). Spec-conforming bugfixes leave spec unchanged, add a regression test, and include a 4-part `fix:` logbook commit.
  - **Tests & UI Verification:** Companion unit/contract tests cover new/modified domain or API logic; frontend/UI changes verified via E2E or Browser Visual Verification (skipped for headless CLI/backend repos).
  - **No AI Slop & Code Hygiene:** Zero speculative scaffolding, unconnected helpers, dead commented-out code, debug logs, sequential numbered comments (`// 1.`), positional doc references (`"section above"`), or `Do-Not-Undo Invariants` violations in active `docs/adr/*.md`.
  - **`TASK.md` Quality Bar (if touched):** Backlog entries specify concrete affected modules/files/contracts (no vague placeholders).
- **Emit Reviewer Verdict:**
  ```text
  VERDICT: APPROVE | REQUEST_CHANGES
  BRANCH: <branch>
  FILES_CHANGED: <paths>
  GATES: PASS | FAIL (<command> -> EXIT <code>)
  SCOPE_PARITY: ok | violation (<details>)
  ACTION_ITEMS: <none | exact fixes to return to Executor>
  ```
  - Never emit `APPROVE` when any gate fails or an invariant is violated.
