---
title: "Installer and Asset Distribution"
status: active
owner: "installer"
tags: [spec, installer, distribution, release, v2]
synapses: ["CONTEXT.md", "install.sh", "docs/adr/0003-shadow-merge-architecture.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Spec: Installer and Asset Distribution

- **Last Verified**: 2026-12-13

## Ownership Matrix (Swarm Contract)
- **`write_scope`**: `install.sh`, `.agents/scripts/*`, `templates/**`, `docs/specs/installer-asset-distribution.md`
- **`read_only`**: `AGENTS.md`, `docs/specs/agent-file-standards.md`, `docs/adr/0003-shadow-merge-architecture.md`, `docs/adr/0012-swarm-native-v2-architecture.md`
- **`interface_contract`**: `install.sh` CLI flags (`--global`, `--local`, `--targets`, `--init`, `--mode`, `--shims`, `--gh`, `--from-local`), `.agents/scripts/jarn-verify.sh` CLI flags, and `jarn.tar.gz` release archive layout
- **`verify_cmd`**: `sh -n install.sh .agents/scripts/jarn-verify.sh`

## Scope & Domain Rules
- **Purpose**: Governs POSIX `sh` installation, native tool-home skill synchronization (`--global`), vendored repository setup (`--local`), release tarball packaging (`jarn.tar.gz`), and tool-agnostic automated verification (`jarn-verify.sh`).
- **Invariants**:
  - **Root Entrypoint & Pure POSIX `sh`**: `install.sh` at repository root and `.agents/scripts/jarn-verify.sh` MUST execute under pure POSIX `sh` (`set -eu`) with zero Python/Node bootstrap dependencies (legacy `scripts/jarn.sh` is prohibited).
  - **Asset Distribution Hierarchy**:
    - **Tier 1 (Release Asset)**: Fetch `jarn.tar.gz` from GitHub Releases (`releases/download/${VERSION}/jarn.tar.gz`).
    - **Tier 2 (Tarball Fallback)**: Seamlessly fall back to repository tarball (`repos/${REPO}/tarball/${VERSION}`) if `jarn.tar.gz` is absent, or copy directly from `--from-local <dir>` for offline/CI runs.
  - **Payload Purity**: `jarn.tar.gz` MUST package strictly `.agents/` and `templates/` (excluding `.DS_Store`, `.git/`, CI workflows, and repo-internal scratch artifacts).
  - **Global Home Safety (`--global`)**: Syncing skills to native AI tool homes (`~/.gemini/skills/`, `~/.gemini/antigravity/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) MUST replace only `jarn-*` skill directories and bundle `jarn-framework-update/assets/` (`VERSION` + reference templates) without touching global `GEMINI.md` or `CLAUDE.md`.
  - **Zero-Conflict Seeding & Legacy Cleanup (`--local`)**: Remove obsolete v1 files (`hooks.json`, `hook-guard.sh`, `jarn-framework-update.sh`, nested `.agents/rules/jarn/`), vendor `.agents/` + git-ignored Shadow Templates (`.agents/.jarn-templates/`), and seed root templates ONLY when absent in target project.

## State Machine / Flow
- **Flow**: `Parse Flags` -> `Acquire Payload (--from-local | Tier 1 jarn.tar.gz | Tier 2 Tarball)` -> `Branch by Scope`:
  - `--global`: Detect/filter targets (`gemini,claude,cursor`) -> Sync `jarn-*` skills + bundled `assets/` -> Optionally seed thin `AGENTS.md` (`--init <dir>`) and `--shims`.
  - `--local`: Clean legacy v1 `.agents/` artifacts -> Sync `.agents/` (`rules/`, `skills/`, `scripts/jarn-verify.sh`, `templates/`) -> Populate `.agents/.jarn-templates/` -> Zero-conflict seed missing root files -> Stamp `.agents/.jarn-version`.
- **Failure / Rollback**: Temporary extraction directories (`mktemp -d`) are trapped on `EXIT INT TERM`; failed downloads abort with non-zero exit code before mutating target directories.

## Interface & Data Contracts
- **CLI Usage (`install.sh`)**:
  - Global sync: `sh install.sh --global [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]`
  - Local sync: `sh install.sh [--local] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]`
- **CLI Usage (`jarn-verify.sh`)**:
  - `sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]`
- **Release Packaging Contract**:
  - `COPYFILE_DISABLE=1 tar --exclude='.DS_Store' --exclude='*/.DS_Store' -czf dist/jarn.tar.gz -C . .agents templates`
  - Attached as `jarn.tar.gz` on `vX.Y.Z` GitHub Releases (automated via Release Please + `.github/workflows/release.yml`).
- **Errors**: Exit `2` on invalid CLI flags/modes; Exit `1` on unresolved release tags, missing download payloads, or failed verification gates.

## Acceptance & Verification
- **Happy Path**: `sh -n install.sh .agents/scripts/jarn-verify.sh` exits `0`; `install.sh --global` and `install.sh --local` complete cleanly from `--from-local .` in isolated temp directories without overwriting pre-existing `AGENTS.md` or `README.md`.
- **Edge / Error Path**: Unknown flags or invalid `--mode` values fail fast with Exit `2`; size or Thai-character violations in `.agents/` fail `jarn-verify.sh --check-sizes` with Exit `1`.
- **Automated Command**: Run `sh -n install.sh .agents/scripts/jarn-verify.sh`; MUST exit `0`.
