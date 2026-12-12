---
id: "adr-0008"
title: "Adopt docs/adr Taxonomy for Architectural Decision Records"
status: active
tags: [adr, taxonomy, documentation, naming]
synapses: ["ARCHITECTURE.md", "docs/README.md", ".agents/rules/jarn-conventions.md", ".agents/skills/jarn-decisions/SKILL.md"]
---

# adr-0008: Adopt docs/adr Taxonomy for Architectural Decision Records

- **Date**: 2026-10-02
- **Status**: Active

## Context
Jarn originally stored decision records under `docs/decisions/`. However, `docs/adr/` is the ubiquitous convention across software engineering teams, AI coding agents, and ADR CLI tooling, offering shorter paths in token budgets and zero onboarding friction.

## Decision
Use **`docs/adr/`** (and `templates/docs/adr/`) as the canonical directory for Lightweight Architectural Decision Records (`XXXX-<slug>.md`), paired with zero-token filename status postfixes (`.superseded.md`, `.deprecated.md`, `.rejected.md`) so AI agents skip inactive records by directory listing alone without reading file contents.

## Do-Not-Undo Invariants
- **Never rename `docs/adr/` back to `docs/decisions/` or split ADRs across multiple directories:** Skills (`jarn-decisions`, `jarn-review`) and `synapses` links rely on `docs/adr/XXXX-<slug>.md`.
- **Never store inactive ADRs without a status postfix (`.superseded.md`, `.deprecated.md`, `.rejected.md`):** Unmarked obsolete ADRs pollute L2 context and mislead stateless subagents.

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: Immediate recognition by developers and AI models, shorter relative paths, and zero-token status filtering; required one-time path migration from `docs/decisions/`.
- **Rejected**: `docs/decisions/` — longer paths and non-standard naming for third-party ADR tools and community skills.
