---
name: jarn-review
description: "Role-agnostic automated gate runner for human or AI reviewers: runs jarn-verify.sh, audits write_scope/parity/ADRs, emits APPROVE or REQUEST_CHANGES."
---

# Skill: jarn-review

## Use When
- Auditing an Executor's branch or `Task Packet` output (usable by either a human reviewer or an independent Reviewer AI).

## Procedure
1. **Inspect Surface:** Run `git status --porcelain` and `git diff --stat`. Read the governing `Task Packet` (if present) and target `docs/specs/<subsystem>.md`.
2. **Run Automated Gate Script:**
   ```sh
   sh .agents/scripts/jarn-verify.sh --mode <safe|fast> [--scope "<write_scope>"] [--check-sizes] [--cmd "<verify_cmd>"]
   ```
   - Never run linters/tests for untouched stacks.
3. **Audit Parity & ADR Locks:**
   - Spec-altering -> `docs/specs/<subsystem>.md` updated in same changeset.
   - Spec-conforming bugfix -> spec unchanged; regression test added; `fix:` commit explains root cause.
   - Confirm zero violations of `Do-Not-Undo Invariants` in active (unsuffixed) `docs/adr/*.md`.
4. **Emit Reviewer Verdict:**
   ```text
   VERDICT: APPROVE | REQUEST_CHANGES
   BRANCH: <branch>
   FILES_CHANGED: <paths>
   GATES: PASS | FAIL (<command> -> EXIT <code>)
   SCOPE_PARITY: ok | violation (<details>)
   ACTION_ITEMS: <none | exact fixes to return to Executor>
   ```
   - Never emit `APPROVE` when any gate fails or an invariant is violated.
