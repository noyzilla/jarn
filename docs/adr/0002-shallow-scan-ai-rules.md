---
id: "adr-0002"
title: "Flat AI Rule Directory Architecture"
status: active
tags: [adr, ai, rules, customization, token-budget]
synapses: [".agents/rules/jarn-core.md", ".agents/rules/jarn-naming.md", "docs/specs/agent-file-standards.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# adr-0002: Flat AI Rule Directory Architecture

- **Date**: 2026-09-19
- **Status**: Active

## Context
Jarn initially placed rules inside a nested subdirectory (`.agents/rules/jarn/*.md`) to avoid filename collisions with downstream project rules. However, AI customization loaders across IDEs and CLI agents only perform a **shallow scan** of `.agents/rules/`, causing complete context blindness when rules are nested. Conversely, merging all rules into a single monolithic file exceeds per-file payload ceilings and inflates every session's context window.

## Decision
Enforce a **Flat, Prefix-Namespaced Rule Directory** at `.agents/rules/`:
- **Flat Topology**: All framework rule files reside directly under `.agents/rules/` with zero nested subdirectories.
- **Prefix Namespacing**: Every framework rule file is prefixed with `jarn-` (`.agents/rules/jarn-core.md`, `jarn-naming.md`, `jarn-conventions.md`, `jarn-architecture.md`, `jarn-gates.md`).
- **Bounded Tiered File Sizes**: Rules remain split by concern under strict character ceilings enforced by `jarn-verify.sh --check-sizes`: `<= 2,500` chars for `always_on` `jarn-core.md` (`L0`), and `<= 5,000` chars for `on_demand` `L2` rules (`adr-0012`).

## Do-Not-Undo Invariants
- **Never nest framework rules inside subdirectories (e.g., `.agents/rules/jarn/`):** Shallow-scanning AI engines silently ignore nested rule directories, bypassing core safety invariants.
- **Never consolidate all rules into a single monolithic rule file:** Doing so violates `L0`/`L2` layered loading (`adr-0012`) and risks silent payload truncation.

## Consequences & Rejected Alternatives
- **Positive Consequences**: Guaranteed rule discovery across shallow-scanning AI tools, zero collision with downstream project rules, and zero silent truncation.
- **Negative Consequences**: Places 5 `jarn-`-prefixed files at the top level of `.agents/rules/`.
- **Rejected**: `Nested Subdirectories (.agents/rules/jarn/*.md)` — ignored by shallow rule scanners, causing safety regressions.
- **Rejected**: `Single Monolithic File (.agents/rules/jarn.md)` — inflates `L0` tokens on every turn and hits IDE rule truncation limits.
