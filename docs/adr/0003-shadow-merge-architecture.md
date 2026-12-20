---
id: "adr-0003"
title: "Zero-Conflict Seeding and Shadow Merge Architecture"
status: active
tags: [adr, installer, deployment, zero-conflict, v2]
synapses: ["install.sh", "docs/specs/installer-asset-distribution.md", "docs/specs/jarn-cli.md", "docs/adr/0012-swarm-native-v2-architecture.md", "docs/adr/0013-jarn-go-cli.md"]
---

# adr-0003: Zero-Conflict Seeding and Shadow Merge Architecture

- **Date**: 2026-09-19
- **Status**: Active

## Context
Adopting or updating Jarn in an existing (brownfield) repository risks overwriting customized root documentation (`AGENTS.md`, `README.md`, `ARCHITECTURE.md`) and project commands. Legacy approaches using separate `init.sh` / updater scripts and `.pending-merge` files in the repository root caused file clutter, dangling merge artifacts, and fragmented bootstrap flows.

## Decision
Implement **Zero-Conflict Seeding with Pure POSIX `sh` Day-0 Bootstrap (`install.sh`) and Single-Binary CLI Lifecycle (`jarn`, evolved via `adr-0012` and `adr-0013`)**:
- **Day-0 Bootstrap & Self-Update**: `install.sh` bootstraps `~/.local/bin/jarn` and invokes `jarn sync` on fresh POSIX hosts; already-installed machines self-update via `jarn update` (SHA-256 verified binary swap + `jarn sync`), while `jarn clean` strips legacy repo-local `.agents/` Jarn files.
- **Zero-Conflict Seeding**: Root templates (`AGENTS.md`, `README.md`, `docs/`, etc.) are seeded ONLY when absent (`jarn init`); existing project files are never overwritten by `install.sh`, `jarn init`, or `jarn update`.
- **Global Reference Baselines**: Clean upstream templates live in `$HOME/.jarn/templates/` and per-skill `assets/` (never as `.pending-merge` files in the project root), allowing AI agents to align project docs surgically while preserving project-specific commands and subsystem registries.

## Do-Not-Undo Invariants
- **Never overwrite pre-existing root project files (`AGENTS.md`, `README.md`, `docs/*`) inside `install.sh`:** Destructive overwrites wipe out project-specific verification commands and subsystem ownership tables.
- **Never reintroduce `.pending-merge` files into the project root:** Reference baselines belong strictly in `$HOME/.jarn/templates/`, git-ignored `.agents/.jarn-templates/`, or skill `assets/`.
- **Never add Python, Node.js, or compiled binary requirements to `install.sh`:** Bootstrap must remain pure POSIX `sh` (`curl`/`tar`/`gh`).

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: 100% safety for existing user files, zero root clutter, and deterministic `jarn update` / `jarn init` / `jarn clean` lifecycle backed by `$HOME/.jarn/templates/`.
- **Rejected**: `Direct File Overwrites` — causes data loss in brownfield projects.
- **Rejected**: `Root .pending-merge Files` — pollutes `git status` and leaves dangling files when left unresolved.
- **Rejected**: `Compiled / Python / Node CLI Installer` — breaks zero-dependency bootstrap on minimal hosts and ephemeral cloud VMs.
