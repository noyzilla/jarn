---
trigger: on_demand
description: "Role-agnostic AI team gates (Planner/Executor/Reviewer), automated verification, and handoff contracts."
---

# Jarn v2 Automated Verification Gates

## Role-Agnostic Team Model (Human or AI)
Any role below may be filled by a human engineer or an independent AI agent:
- **Planner / Orchestrator:** Aligns scope (`interactive`), authors `docs/specs/` and `.scratch/<task>/plan.md` + `packets/XXXX-<slug>.md`.
- **Executor / Worker:** Runs `autonomous` inside `write_scope`, executes `verify_cmd` to Exit 0, emits Executor Return Contract.
- **Reviewer / Auditor:** Independent human or AI reviewer running `jarn-review` + `jarn-verify.sh`, emitting `APPROVE` or `REQUEST_CHANGES`. Only irreversible destructive ops (force-push, DB drop, secret access) require explicit human sign-off.

## Pre-Completion Gate (Machine-Verifiable)
1. **Branch & Mode Gate (`safe`):** Active branch != `main` (except `chore(release)`).
2. **Scope Gate:** Every modified path in `git status --porcelain` matches declared `write_scope`.
3. **Automated Test & Lint Gate:** Subsystem `verify_cmd` exits 0. Never run checks for untouched stacks.
4. **Hygiene Gate:** `git diff --check` exits 0; zero `.env`/secret files staged; zero emojis in diffs.
5. **Code-Spec Parity & ADR Lock:**
   - Spec-altering -> update `docs/specs/<subsystem>.md` in same changeset.
   - Spec-conforming bugfix -> spec unchanged; regression test added; `fix:` commit explains root cause.
   - Zero violations of `Do-Not-Undo Invariants` in active `docs/adr/*.md`.

## Executor Return Contract (`autonomous`)
```text
STATUS: PASS | BLOCKED
BRANCH: <branch-or-worktree>
FILES_CHANGED: <project-relative paths>
VERIFICATION: <exact command> -> EXIT <code (0)>
SPEC_PARITY: updated | unchanged (conforming) | n/a (fast)
BLOCKER: <none | exact reason>
```

## Reviewer Verdict Contract (Human or AI)
```text
VERDICT: APPROVE | REQUEST_CHANGES
GATES: PASS | FAIL (<exact command & exit code>)
SCOPE_PARITY: ok | violation (<details>)
ACTION_ITEMS: <none | concrete fixes for Executor loop>
```
