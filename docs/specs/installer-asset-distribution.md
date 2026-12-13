---
title: "Installer and Asset Distribution"
status: active
owner: "installer"
tags: [spec, installer, distribution, release, ci, v2]
synapses: ["CONTEXT.md", "install.sh", ".github/workflows/ci.yml", ".github/workflows/release.yml", "docs/adr/0003-shadow-merge-architecture.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Spec: Installer and Asset Distribution

- **Last Verified**: 2026-12-13

## Ownership Matrix (Swarm Contract)
- **`write_scope`**: `install.sh`, `.agents/scripts/*`, `templates/**`, `.github/workflows/*.yml`, `docs/specs/installer-asset-distribution.md`
- **`read_only`**: `AGENTS.md`, `docs/specs/agent-file-standards.md`, `docs/adr/0003-shadow-merge-architecture.md`, `docs/adr/0012-swarm-native-v2-architecture.md`
- **`interface_contract`**: `install.sh` CLI flags (`-l|--local` default, `-g|--global`, `--targets`, `--init`, `--mode`, `--shims`, `--gh`, `--from-local`), scenario-aware `[AI NEXT STEP]` stdout blocks, `.agents/scripts/jarn-verify.sh` CLI flags, CI/Release workflows, and `jarn.tar.gz` archive layout
- **`verify_cmd`**: `sh -n install.sh .agents/scripts/jarn-verify.sh`

## Scope & Domain Rules
- **Purpose**: Governs POSIX `sh` installation (defaulting to local `.agents/` vendoring like `npm install`, with `-g|--global` for native tool-home skill sync like `npm install -g`), scenario-aware `[AI NEXT STEP]` handoffs for safe v1->v2 project upgrades, CI/Release automation, and tool-agnostic verification (`jarn-verify.sh`).
- **Invariants**:
  - **Root Entrypoint & Pure POSIX `sh`**: `install.sh` and `.agents/scripts/jarn-verify.sh` MUST execute under pure POSIX `sh` (`set -eu`, `shellcheck -s sh` clean) with zero Python/Node bootstrap dependencies.
  - **Local-First Default (`-l|--local`)**: Running `install.sh` without scope flags MUST install `.agents/` (`rules/`, `skills/`, `scripts/jarn-verify.sh`, `templates/`, and git-ignored `.agents/.jarn-templates/`) into the target project directory for Clone-and-Run portability across Connected Folders, IDEs, and ephemeral Cloud VMs.
  - **Asset Distribution Hierarchy**:
    - **Tier 1 (Release Asset)**: Fetch `jarn.tar.gz` from GitHub Releases (`releases/download/${VERSION}/jarn.tar.gz`).
    - **Tier 2 (Tarball Fallback)**: Seamlessly fall back to repository tarball (`repos/${REPO}/tarball/${VERSION}`) if `jarn.tar.gz` is absent, or copy directly from `--from-local <dir>` (resolving real SemVer from `templates/AGENTS.md`).
  - **Payload Purity & Pre-Stamped Release Assets**: `jarn.tar.gz` MUST package strictly `.agents/` and `templates/` (excluding `.DS_Store`, `.agents/.jarn-templates`, and `.agents/.jarn-version`), with `jarn-framework-update/assets/VERSION` and reference `assets/templates/` pre-bundled during release packaging after passing `jarn-verify.sh --check-sizes`.
  - **Zero-Conflict Seeding, Safe v1 Cleanup & Scenario-Aware `[AI NEXT STEP]`**:
    - Purge obsolete v1 framework files (`hooks.json`, `hook-guard.sh`, `jarn-framework-update.sh`, nested `.agents/rules/jarn/`, static `0000-template.md`), while **never** deleting user in-flight `.scratch/<task>/issues/*.md` tasks.
    - Detect active `main` branch (`safe`-mode branch gate warning), legacy `REVIEW.md`/`DESIGN.md`, and in-flight `.scratch/*/issues/` counts, and emit a structured `[AI NEXT STEP]` block routing the AI agent through `jarn-framework-update` (`chore/jarn-v2-upgrade` branch first -> 7-point surgical migration plan -> Adaptive Checkpoint `[,,p] Proceed | [,,a] Auto`).
  - **Global Home Safety (`-g|--global`)**: Syncing skills to native AI tool homes (`~/.gemini/skills/`, `~/.gemini/antigravity/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) MUST replace only `jarn-*` skill directories without touching global `GEMINI.md` or `CLAUDE.md`.
  - **CI Gate (`.github/workflows/ci.yml`)**: Every push to `main` and pull request MUST pass `jarn-verify.sh --check-sizes` and `shellcheck -s sh install.sh .agents/scripts/jarn-verify.sh`.

## State Machine / Flow
- **Flow**: `Parse Flags (-l default | -g)` -> `Acquire Payload & Resolve SemVer` -> `Branch by Scope`:
  - `local` (default): Purge legacy v1 framework files (preserving user `.scratch/*/issues/`) -> Sync `.agents/` + `.agents/.jarn-templates/` -> Zero-conflict seed missing root files -> Detect active branch, legacy `REVIEW.md`/`DESIGN.md`, & `AGENTS.md` stamp -> Stamp `.agents/.jarn-version` -> Emit scenario-specific `[AI NEXT STEP]` (`greenfield` | `brownfield` | `update-upgrade` | `update-same`).
  - `global` (`-g`): Detect/filter targets (`gemini,claude,cursor`) -> Sync `jarn-*` skills + bundled `assets/` -> Optionally seed thin `AGENTS.md` (`--init <dir>`) and `--shims`.
- **Failure / Rollback**: Temporary extraction directories (`mktemp -d`) are trapped on `EXIT INT TERM`; failed downloads abort with non-zero exit code before mutating target directories.

## Interface & Data Contracts
- **CLI Usage (`install.sh`)**:
  - Local project install (default): `sh install.sh [-l|--local] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]`
  - Remote one-liner: `curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh`
  - Global skill sync: `sh install.sh -g [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]`
- **CLI Usage (`jarn-verify.sh`)**:
  - `sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]`
- **Release Packaging Contract (`.github/workflows/release.yml`)**:
  - Pre-package gate: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
  - Archive: `COPYFILE_DISABLE=1 tar --exclude='.DS_Store' --exclude='*/.DS_Store' --exclude='.agents/.jarn-templates' --exclude='.agents/.jarn-version' -czf dist/jarn.tar.gz .agents templates`
- **Errors**: Exit `2` on invalid CLI flags/modes; Exit `1` on unresolved release tags, missing download payloads, or failed verification gates.

## Acceptance & Verification
- **Happy Path**: `sh -n install.sh .agents/scripts/jarn-verify.sh` and `jarn-verify.sh --check-sizes` exit `0`; `install.sh` detects `main` branch, legacy `REVIEW.md`/`DESIGN.md`, and `.scratch/*/issues/` accurately without losing user files.
- **Edge / Error Path**: Unknown flags or invalid `--mode` values fail fast with Exit `2`; size or Thai-character violations in `.agents/` fail `jarn-verify.sh --check-sizes` with Exit `1`.
- **Automated Command**: Run `sh -n install.sh .agents/scripts/jarn-verify.sh`; MUST exit `0`.
