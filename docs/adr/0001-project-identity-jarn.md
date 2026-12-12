---
id: "adr-0001"
title: "Adopt Jarn as AI-Driven Software Development Blueprint Identity"
status: active
tags: [adr, identity, branding, cli]
synapses: ["AGENTS.md", "README.md", "CONTEXT.md"]
---

# adr-0001: Adopt Jarn as AI-Driven Software Development Blueprint Identity

- **Date**: 2026-09-18
- **Status**: Active

## Context
Building complex software with AI coding agents and multi-agent swarms requires a shared, reproducible blueprint embedding execution invariants, safety guardrails, living specifications, and automated verification gates. The framework needed a distinct, memorable identity and short namespace prefix to avoid collisions in downstream repositories.

## Decision
Adopt **Jarn (`jarn`)** as the official project identity, rule/skill namespace prefix, and blueprint identifier:
- **Name**: Jarn (Thai: "จารย์" — an approachable, knowledgeable mentor identity).
- **Namespace Prefix**: `jarn` (4-character lowercase identifier used across `.agents/rules/jarn-*`, `.agents/skills/jarn-*`, `.agents/scripts/jarn-verify.sh`, and `jarn.tar.gz`).
- **Role**: Swarm-Native AI Software Development Blueprint (`noyzilla/jarn`).

## Do-Not-Undo Invariants
- **Never drop or rename the `jarn-` prefix on framework rules, skills, or scripts:** Downstream projects place their own custom rules and skills in `.agents/rules/` and `.agents/skills/`; the `jarn-` prefix prevents file collisions and lets `install.sh` safely clean/sync framework-owned files without touching user assets.

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: Distinct developer identity, compact 4-char prefix ergonomics, and deterministic ownership separation during `install.sh` updates; required one-time migration from legacy generic placeholders.
- **Rejected**: `Generic Baseline Template` — lacked namespace isolation, making skill sync and framework updates collision-prone in brownfield repos.
