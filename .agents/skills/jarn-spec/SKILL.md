---
name: jarn-spec
description: "Author or update Scoped Subsystem Specs (docs/specs/<subsystem>.md) with Ownership Matrix, Interface Contracts, and verify_cmd."
---

# Skill: jarn-spec

## Use When
- Adding a subsystem, changing business rules/formulas, or modifying API/DB/interface contracts (Spec-Altering).
- Skip for spec-conforming bugfixes or pure internal refactors.

## Procedure
- **Locate or Name:** Check `docs/specs/`. Update existing `docs/specs/<subsystem>.md` in place; never create transient task specs (`add-xyz.md`).
- **Lock Contracts First:** Define `write_scope`, `read_only`, `interface_contract`, data schemas, and `verify_cmd` before implementation.
- **Verify Disjoint Ownership:** Check sibling specs in `docs/specs/` so `write_scope` does not overlap unless explicitly serialized.
- **Synthesize (Global-Safe Template):** Follow `.agents/templates/docs/spec.md` (fallback: `../jarn-framework-update/assets/templates/spec.md` when `.agents/templates/` is absent in `-g` global repos) for Ownership Matrix, Invariants, State Machine, Contracts, Acceptance + `verify_cmd`.
- **Align Mode:**
  - `interactive`: Present proposed spec + `write_scope`; wait for Phase 3 checkpoint before writing/dispatching implementation.
  - `autonomous`: Update spec in lockstep with code within assigned `write_scope`.

## Output Check
- `write_scope`, `read_only`, `interface_contract`, and `verify_cmd` are non-empty and concrete.
- `AGENTS.md` Subsystem Registry updated if a new subsystem was added.
- `git diff --check` exits 0.
