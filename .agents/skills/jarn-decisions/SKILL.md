---
name: jarn-decisions
description: "Create, supersede, deprecate, or reject Lightweight ADRs in docs/adr/ with Do-Not-Undo Invariants and zero-token status postfixes."
---

# Skill: jarn-decisions

## Use When
- Macro architectural choices, cross-subsystem patterns, new core dependencies, or retiring an active ADR.
- Skip for single-subsystem details (put in `docs/specs/<subsystem>.md`).

## Procedure
1. **List Existing:** List `docs/adr/` filenames only. Ignore `.superseded.md`, `.deprecated.md`, `.rejected.md` unless auditing history.
2. **Allocate ID:** Next zero-padded 4-digit ID (`XXXX-<kebab-slug>.md`).
3. **Draft Lightweight ADR:** Use `.agents/templates/docs/adr.md`. MUST include `## Do-Not-Undo Invariants` stating what stateless subagents must never refactor away and why.
4. **Mode Gate:** In `interactive` mode, present Context, Decision, Do-Not-Undo Invariants, and rejected alternatives; wait for explicit approval before writing.
5. **Lifecycle Transitions (Git Rename):**
   - Superseded: `git mv docs/adr/XXXX-slug.md docs/adr/XXXX-slug.superseded.md` + link replacement ADR.
   - Deprecated: `git mv ... .deprecated.md`.
   - Rejected: `git mv ... .rejected.md` (preserve rejection rationale).
6. **Verify:** Confirm only active ADRs lack status postfixes; run `git diff --check`; commit with `docs(adr): <subject>`.
