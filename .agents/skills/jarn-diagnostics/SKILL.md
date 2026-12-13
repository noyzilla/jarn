---
name: jarn-diagnostics
description: "Blast-radius-scoped defect investigation using docs/specs/ Ownership Matrix without blind full-repo scans."
---

# Skill: jarn-diagnostics

## Use When
- Investigating bugs, regressions, or failing tests.

## Procedure
- **Localize Subsystem:** Map error/stack trace to `docs/specs/<subsystem>.md`.
- **Bound Inspection:** Read `write_scope` and `read_only` in the spec. Restrict grep/file reads to those paths; avoid blind full-repo scans.
- **Classify:**
  - **Spec-Conforming Bug:** Code violates spec -> fix code + add regression test; do NOT churn spec.
  - **Spec-Altering Defect:** Spec is wrong/incomplete -> escalate to `jarn-spec`.
- **Reproduce (Red):** Run or design minimal failing test proving root cause (Boost/Scout subagents place temporary repros strictly in `.scratch/<task>/tmp/<agent-id>/` and stay Source Read-Only).
- **Mode Branch & Chain-of-Command:**
  - `interactive`: Present concise 4-part diagnosis (`Symptom`, `Root Cause`, `Affected Paths`, `Minimal Fix + verify_cmd`) and wait at Phase 3 checkpoint (`,,p` | `,,a` | `,,h` | `,,e`).
  - `autonomous`: Apply minimal surgical fix inside `write_scope` (STOP and return `STATUS: BLOCKED` if outside `write_scope`). Child workers never run `git commit`; report `Executor Return Contract` upward so Top-Level Orchestrator commits `fix(<scope>): <subject>`.
- **Verify (Green):** Run subsystem `verify_cmd` + `jarn-verify.sh` until Exit 0.
