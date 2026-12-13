---
name: jarn-decisions
description: "Create, supersede, deprecate, or reject Lightweight ADRs in docs/adr/ with Do-Not-Undo Invariants and zero-token status postfixes."
---

# Skill: jarn-decisions

## Use When
- Macro architectural choices, cross-subsystem patterns, new core dependencies, or retiring an active ADR.
- Skip for single-subsystem details (put in `docs/specs/<subsystem>.md`).

## Procedure
- **List Existing:** List `docs/adr/` filenames only. Ignore `.superseded.md`, `.deprecated.md`, `.rejected.md` unless auditing history.
- **Allocate ID:** Next zero-padded 4-digit ID (`XXXX-<kebab-slug>.md`).
- **Draft Lightweight ADR (Global-Safe Template):** Use `.agents/templates/docs/adr.md` (fallback: `../jarn-framework-update/assets/templates/adr.md` in `-g` global repos). MUST include `## Do-Not-Undo Invariants` stating what stateless subagents must never refactor away and why.
- **Mode Gate:** In `interactive` mode, present Context, Decision, Do-Not-Undo Invariants, and rejected alternatives; wait for explicit approval before writing.
- **Lifecycle Transitions (Git Rename):**
  - Superseded: `git mv docs/adr/XXXX-slug.md docs/adr/XXXX-slug.superseded.md` + link replacement ADR.
  - Deprecated: `git mv ... .deprecated.md`.
  - Rejected: `git mv ... .rejected.md` (preserve rejection rationale).
- **Verify:** Confirm only active ADRs lack status postfixes; run `git diff --check`; commit with `docs(adr): <subject>`.
