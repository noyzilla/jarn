---
name: jarn-spec
description: "Author or update Scoped Subsystem Specs (docs/specs/<subsystem>.md) with Data-First contracts, Ownership & Blast-Radius Matrix, Domain Vocabulary, and verify_cmd."
---

# Skill: jarn-spec

## Use When
- Adding a subsystem, changing business rules/formulas, or modifying API/DB/interface contracts (Spec-Altering).
- Skip for spec-conforming bugfixes or pure internal refactors.

## Procedure
- **Locate or Name:** Check `docs/specs/`. Update existing `docs/specs/<subsystem>.md` in place; never create transient task specs (`add-xyz.md`).
- **Data-First Design Invariant:** Settle data structures, core types, ID formats, state machines, and access patterns BEFORE defining procedural logic. Never defer data structure design to the coding phase.
- **Align Domain Vocabulary:** Match `CONTEXT.md` canonical identifiers and record subsystem-specific `Canonical Terms` and `Forbidden Synonyms` so subagents never invent conflicting field names.
- **Map Ownership & Blast-Radius Matrix:**
  - `write_scope`: Exact paths/globs a subagent for this subsystem may mutate (verify disjointness against sibling specs in `docs/specs/`).
  - `read_only`: External contracts/ADRs the subagent reads without mutating.
  - `Inbound Callers`: Upstream controllers, CLI commands, workers, or services invoking this subsystem.
  - `Outbound Dependencies`: Downstream DB tables, caches, queues, libraries, or sub-modules called.
  - `interface_contract` & `verify_cmd`: Concrete input/output/error contracts and deterministic Exit-0 verification command.
- **Synthesize (Skill-Bundled Template):** Follow `assets/spec.md` (fallback: `.agents/templates/docs/spec.md`).
- **Inline Comment Iteration (`Phase 2`, Off `main`):** Never paste spec excerpts into chat for multi-round review; apply targeted line patches and reply with a 2-4 line delta summary:
  - **Minor / Localized (`<=2` open issues):** Edit `docs/specs/<subsystem>.md` directly in place for Markdown Preview Inline Comments; temporary `[OPEN]` markers (1 question per unsettled section) are allowed while iterating, but MUST be stripped before `Phase 3` / commit.
  - **Major Rewrite / `>2` Open Issues / Multi-Session Draft:** Leave `docs/specs/<subsystem>.md` untouched until settled; stage only the proposed contract deltas (linking the target spec in `synapses`) in `docs/exp/YYMM-<seq>-<slug>.draft.md` with `[LOCKED]` / `[OPEN]` section tags, then crystallize into `docs/specs/<subsystem>.md` once all sections are `[LOCKED]` and remove/archive the draft before merge.
- **No Spec Drift Invariant & Mode Alignment:**
  - `interactive`: Write/update the spec on an isolated branch (`safe` mode) in `Phase 2`, then STOP at `Phase 3` checkpoint before editing application code.
  - Once approved, implementation MUST match the spec; never re-architect data models mid-coding without stopping to revise the spec first.

## Output Check
- Data schemas, `write_scope`, `read_only`, `Inbound Callers`, `Outbound Dependencies`, `interface_contract`, and `verify_cmd` are concrete and non-empty.
- Zero leftover `[OPEN]` / `[LOCKED]` review tags or Q&A scaffolding remain in the committed `docs/specs/<subsystem>.md`.
- `AGENTS.md` Subsystem Registry updated if a new subsystem was added; `git diff --check` exits 0.
