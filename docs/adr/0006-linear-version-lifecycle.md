---
id: "adr-0006"
title: "Linear Version Lifecycle and Disjoint-Scope Concurrency"
status: active
tags: [adr, git, versioning, concurrency, swarm]
synapses: ["ARCHITECTURE.md", "AGENTS.md", ".agents/rules/jarn-core.md", ".agents/rules/jarn-architecture.md", ".agents/skills/jarn-release/SKILL.md"]
---

# adr-0006: Linear Version Lifecycle and Disjoint-Scope Concurrency

- **Date**: 2026-09-27
- **Status**: Active

## Context
Long-lived parallel release tracks and unbounded multi-agent concurrency cause severe context drift, moving-target hallucinations, and merge collisions when multiple AI subagents mutate overlapping files simultaneously.

## Decision
Couple a **Linear Version Lifecycle** on `main` with **Disjoint-Scope Concurrency (`Parallel-by-Contract`)**:
1. **Single Canonical Trunk (`main`)**: Development and SemVer tags advance monotonically forward on `main` (via Conventional Commits / `release-please` or `jarn-release`). Hotfixes branch from `main`, pass automated verification gates, and merge forward; parallel maintenance branches exist only as explicit external-SLA exceptions.
2. **Isolated Feature Branches & Worktrees (`safe` profile)**: Active changes run on short-lived branches (`feat/<slug>`, `fix/<slug>`, `docs/<slug>`) or isolated worktrees (tool-native worktrees or `.scratch/worktrees/<slug>`), never directly on `main` (except `chore(release)`).
3. **Parallel-by-Contract (`write_scope` Disjointness)**: Concurrent subagent execution in a Swarm wave is permitted if and only if declared subsystem/packet `write_scope` boundaries do not intersect:
   `write_scope(Packet_A) ∩ write_scope(Packet_B) == ∅`
   Tasks touching overlapping files, shared schemas, or coupled contracts MUST run in sequential waves.

## Do-Not-Undo Invariants
- **Never maintain parallel long-lived development/version branches (`develop`, `v1-maint`, etc.) by default:** `main` must remain the single stationary source of truth for AI context loading.
- **Never dispatch concurrent subagents with intersecting `write_scope` globs:** Overlapping writes cause silent regressions and worktree merge conflicts; serialize dependent packets across waves instead.

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: Stationary baseline on `main`, deterministic SemVer automation, and collision-free parallel Swarm waves; requires upfront `write_scope` decomposition in `docs/specs/` and `plan.md` before parallel dispatch.
- **Rejected**: `Multi-Track Long-Lived Branching (GitFlow)` — creates branch drift and duplicates context overhead for AI agents.
- **Rejected**: `Unbounded Trunk Parallelism` — concurrent agent edits without `write_scope` disjointness cause race conditions and broken builds.
