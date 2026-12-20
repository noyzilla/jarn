---
name: jarn-decisions
description: "Create, supersede, deprecate, or reject Lightweight ADRs in docs/adr/ with Architectural Threshold Check, Do-Not-Undo Invariants, origin_exp provenance, and two-way lifecycle links."
---

# Skill: jarn-decisions

## Use When
- Macro architectural choices, cross-subsystem patterns, new core dependencies, engineering locks crystallized from `jarn-brainstorm`, or retiring an active ADR.
- Skip for single-subsystem details (record in `docs/specs/<subsystem>.md` or commit logbook instead).

## Procedure
- **Architectural Threshold Check (Filter ADR Bloat):** Confirm at least one holds before creating an ADR:
  - Affects multiple subsystems or fundamental system topology.
  - Costly or difficult to reverse once adopted, or establishes a cross-cutting `Do-Not-Undo` rule from empirical/brainstorm findings.
  - Evaluates multiple competing technologies, protocols, or infrastructure choices.
- **List Existing & Allocate ID:** List `docs/adr/` filenames only (skip `.superseded.md`, `.deprecated.md`, `.rejected.md` unless auditing history) and allocate the next zero-padded 4-digit ID (`XXXX-<path-slug>.md`).
- **Draft Lightweight ADR (Skill-Bundled Template):** Use `assets/adr.md` (fallback: `.agents/templates/docs/adr.md`). MUST include:
  - `## Do-Not-Undo Invariants`: Explicit `Never <prohibited regression>: <why>` locks for stateless subagents.
  - Explicit **Positive Consequences** AND **Negative Consequences / Trade-offs** (never omit technical debt or operational costs), plus rejected alternatives with 1-line rationale.
  - **Brainstorm / Exploration Provenance (When Applicable):** Set `origin_exp: "exp-YYMM-<seq>"` and link `docs/archived/YYMM-<seq>-<slug>.md` two-way in `synapses` (while keeping `docs/archived/` out of `docs/specs/` `synapses` so coding subagents load only lean ADRs).
- **Mode Gate:** In `interactive` mode, align on Decision, Do-Not-Undo Invariants, and trade-offs before merging implementation.
- **Lifecycle Transitions (Git Rename & Two-Way Linking):**
  - **Superseded:** `git mv docs/adr/XXXX-slug.md docs/adr/XXXX-slug.superseded.md`, set `superseded_by: "adr-YYYY"` + link replacement ADR inside the old file, AND link the superseded ADR inside the new ADR's `synapses` and `Context`.
  - **Deprecated:** `git mv ... .deprecated.md` and record retirement rationale.
  - **Rejected:** `git mv ... .rejected.md` and preserve evaluation/rejection rationale so future agents never re-propose it.
- **Verify:** Confirm only active ADRs lack status postfixes; run `git diff --check`; commit with `docs(adr): <subject>`.
