---
name: jarn-diagnostics
description: "Blast-radius-scoped defect investigation with expected-reason Red verification, spec-incompleteness escalation, and 4-part fix commit logbooks."
---

# Skill: jarn-diagnostics

## Use When
- Investigating runtime errors, regressions, defect reports, or failing tests.

## Procedure
- **Localize Subsystem & Bound Inspection:** Map the symptom/stack trace to `docs/specs/<subsystem>.md`. Read its `write_scope`, `read_only`, `Inbound Callers`, and `Outbound Dependencies`. Restrict file reads and `grep` strictly to that blast radius; avoid blind full-repo scans.
- **Classify & Escalate Incomplete Specs:**
  - **Spec-Conforming Bug:** Implementation deviated from an already-correct spec -> fix code + add regression test; do NOT churn `docs/specs/`.
  - **Spec-Altering Defect:** Spec itself is wrong or missing an edge case -> escalate to `jarn-spec`.
  - **Out-of-Matrix Root Cause:** If root cause lies outside the spec's declared `write_scope` / blast radius, flag the spec's Ownership Matrix as incomplete (or report `STATUS: BLOCKED` + `DISCOVERED:` in `autonomous` worker mode).
- **Reproduce & Verify Expected Failure (Red):** Run or design a minimal reproducer (Boost/Scout subagents keep source Read-Only and place throwaway repros strictly in `.scratch/<task>/tmp/<agent-id>/`). Confirm the test fails **for the exact expected defect reason**, not due to syntax or test-setup errors.
- **Mode Branch & Chain-of-Command:**
  - `interactive`: Present concise 4-part diagnosis (`Symptom`, `Empirical Root Cause`, `Blast Radius & Affected Paths`, `Minimal Surgical Fix + verify_cmd`) and pause at `Phase 3` checkpoint (`,,p` | `,,a` | `,,h` | `,,e`).
  - `autonomous`: Apply minimal surgical fix inside `write_scope` preserving surrounding code style. Child workers never run `git commit`; report `Executor Return Contract` upward.
- **Verify (Green) & Authoritative `fix:` Commit Logbook:**
  - Confirm reproducer and subsystem `verify_cmd` + `jarn-verify.sh` exit `0`.
  - When Top-Level Orchestrator commits a spec-conforming fix, structure `fix(<scope>): <subject>` body as an engineering logbook detailing: **Symptom**, **Empirical Root Cause**, **Surgical Fix Applied**, and **Regression Test Added**.
