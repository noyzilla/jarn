---
name: jarn-diagnostics
description: "Blast-radius-scoped defect investigation using docs/specs/ Ownership Matrix without blind full-repo scans."
---

# Skill: jarn-diagnostics

## Use When
- Investigating bugs, regressions, or failing tests.

## Procedure
1. **Localize Subsystem:** Map error/stack trace to `docs/specs/<subsystem>.md`.
2. **Bound Inspection:** Read `write_scope` and `read_only` in the spec. Restrict grep/file reads to those paths; avoid full-repo scans.
3. **Classify:**
   - **Spec-Conforming Bug:** Code violates spec -> fix code + add regression test; do NOT churn spec.
   - **Spec-Altering Defect:** Spec is wrong/incomplete -> escalate to `jarn-spec`.
4. **Reproduce (Red):** Run or design minimal failing test proving root cause.
5. **Mode Branch:**
   - `interactive`: Present concise 4-part diagnosis (Symptom, Root Cause, Affected Paths, Minimal Fix) and wait for explicit execution directive.
   - `autonomous`: Apply minimal surgical fix inside `write_scope` (if fix requires files outside `write_scope`, STOP and return `STATUS: BLOCKED`).
6. **Verify (Green):** Run subsystem `verify_cmd` + `jarn-verify.sh` until Exit 0. Commit with `fix(<scope>): <subject>` detailing root cause and regression test.
