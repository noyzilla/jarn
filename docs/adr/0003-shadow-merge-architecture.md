---
id: "adr-0003"
title: "Zero-Conflict Seeding and Shadow Merge Architecture"
status: active
tags: [adr, installer, deployment, zero-conflict, v2]
synapses: ["install.sh", "docs/specs/installer-asset-distribution.md", ".agents/skills/jarn-framework-update/SKILL.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# adr-0003: Zero-Conflict Seeding and Shadow Merge Architecture

- **Date**: 2026-09-19
- **Status**: Active

## Context
Adopting or updating Jarn in an existing (brownfield) repository risks overwriting customized root documentation (`AGENTS.md`, `README.md`, `ARCHITECTURE.md`) and project commands. Legacy approaches using separate `init.sh` / updater scripts and `.pending-merge` files in the repository root caused file clutter, dangling merge artifacts, and fragmented bootstrap flows.

## Decision
Implement a **Unified POSIX `sh` Installer (`install.sh`) with Zero-Conflict Seeding and AI-Driven Shadow Merge**:
- **Unified Entrypoint**: `install.sh` handles greenfield seeding, brownfield adoption, local `.agents/` updates (`--local`), and native tool-home skill sync (`--global`, added in `adr-0012`).
- **Zero-Conflict Seeding**: Root templates (`AGENTS.md`, `README.md`, `docs/`, etc.) are seeded ONLY when absent; existing project files are never overwritten by `install.sh`.
- **Hidden Reference Baselines**: In `--local` mode, `install.sh` stages clean upstream templates into git-ignored `.agents/.jarn-templates/` (and in `--global` mode bundles core reference templates into `jarn-framework-update/assets/templates/`).
- **AI-Driven Semantic Migration**: Structural doc upgrades are applied surgically by the `jarn-framework-update` skill comparing project docs against reference templates and `MIGRATIONS.md`, preserving project-specific commands and subsystem registries.

## Do-Not-Undo Invariants
- **Never overwrite pre-existing root project files (`AGENTS.md`, `README.md`, `docs/*`) inside `install.sh`:** Destructive overwrites wipe out project-specific verification commands and subsystem ownership tables.
- **Never reintroduce `.pending-merge` files into the project root:** Reference baselines belong strictly in git-ignored `.agents/.jarn-templates/` or skill `assets/`.
- **Never add Python, Node.js, or compiled binary requirements to `install.sh`:** Bootstrap must remain pure POSIX `sh` (`curl`/`tar`/`gh`).

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: 100% safety for existing user files, zero root clutter, and semantic AI-assisted migrations; keeps a small git-ignored template copy on disk and relies on `jarn-framework-update` for major doc schema migrations.
- **Rejected**: `Direct File Overwrites` — causes data loss in brownfield projects.
- **Rejected**: `Root .pending-merge Files` — pollutes `git status` and leaves dangling files when left unresolved.
- **Rejected**: `Compiled / Python / Node CLI Installer` — breaks zero-dependency bootstrap on minimal hosts and ephemeral cloud VMs.
