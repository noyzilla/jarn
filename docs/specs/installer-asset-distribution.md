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
- **`interface_contract`**: `install.sh` CLI flags (`-l|--local` default, `-g|--global`, `--targets`, `--init`, `--mode`, `--shims`, `--gh`, `--from-local`), scenario-aware `[AI DIRECTIVE]` stdout blocks, `.agents/scripts/jarn-verify.sh` CLI flags, and `jarn.tar.gz` release archive layout
- **`verify_cmd`**: `sh -n install.sh .agents/scripts/jarn-verify.sh`

## Scope & Domain Rules
- **Purpose**: Governs POSIX `sh` installation (defaulting to local `.agents/` vendoring like `npm install`, with `-g|--global` for native tool-home skill sync like `npm install -g`), scenario-aware `[AI DIRECTIVE]` handoffs for AI-driven project adoption/upgrades, release tarball packaging (`jarn.tar.gz`), and tool-agnostic verification (`jarn-verify.sh`).
- **Invariants**:
  - **Root Entrypoint & Pure POSIX `sh`**: `install.sh` at repository root and `.agents/scripts/jarn-verify.sh` MUST execute under pure POSIX `sh` (`set -eu`) with zero Python/Node bootstrap dependencies (legacy `scripts/jarn.sh` is prohibited).
  - **Local-First Default (`-l|--local`)**: Running `install.sh` without scope flags MUST install `.agents/` (`rules/`, `skills/`, `scripts/jarn-verify.sh`, `templates/`, and git-ignored `.agents/.jarn-templates/`) into the target project directory, ensuring Clone-and-Run portability across Connected Folders, IDEs, and ephemeral Cloud VMs.
  - **Asset Distribution Hierarchy**:
    - **Tier 1 (Release Asset)**: Fetch `jarn.tar.gz` from GitHub Releases (`releases/download/${VERSION}/jarn.tar.gz`).
    - **Tier 2 (Tarball Fallback)**: Seamlessly fall back to repository tarball (`repos/${REPO}/tarball/${VERSION}`) if `jarn.tar.gz` is absent, or copy directly from `--from-local <dir>` (resolving real SemVer from `templates/AGENTS.md`).
  - **Payload Purity**: `jarn.tar.gz` MUST package strictly `.agents/` and `templates/` (excluding `.DS_Store`, `.git/`, CI workflows, and repo-internal scratch artifacts).
  - **Zero-Conflict Seeding, Legacy Cleanup & Scenario-Aware `[AI DIRECTIVE]`**:
    - Purge obsolete v1 artifacts (`hooks.json`, `hook-guard.sh`, `jarn-framework-update.sh`, nested `.agents/rules/jarn/`, legacy static `scratch/issues/0000-template.md`).
    - Seed root templates ONLY when absent in target project; never overwrite pre-existing user files.
    - Detect `greenfield`, `brownfield`, `update-upgrade` (including drift where `.agents/.jarn-version` matches but `AGENTS.md` lacks the target `- **Jarn**:` stamp), or `update-same`, and print a structured `[AI DIRECTIVE]` instructing the AI agent to invoke `jarn-framework-update` and pause at an Adaptive Checkpoint (`[,,p] Proceed | [,,a] Auto`).
  - **Global Home Safety (`-g|--global`)**: Syncing skills to native AI tool homes (`~/.gemini/skills/`, `~/.gemini/antigravity/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) MUST replace only `jarn-*` skill directories and bundle `jarn-framework-update/assets/` (`VERSION` + reference templates) without touching global `GEMINI.md` or `CLAUDE.md`.

## State Machine / Flow
- **Flow**: `Parse Flags (-l default | -g)` -> `Acquire Payload & Resolve SemVer` -> `Branch by Scope`:
  - `local` (default): Purge legacy v1 artifacts -> Sync `.agents/` + `.agents/.jarn-templates/` -> Zero-conflict seed missing root files -> Compare `.agents/.jarn-version` & `AGENTS.md` stamp -> Stamp `.agents/.jarn-version` -> Emit scenario-specific `[AI DIRECTIVE]` (`greenfield` | `brownfield` | `update-upgrade` | `update-same`).
  - `global` (`-g`): Detect/filter targets (`gemini,claude,cursor`) -> Sync `jarn-*` skills + bundled `assets/` -> Optionally seed thin `AGENTS.md` (`--init <dir>`, emitting `[AI DIRECTIVE]` if an older `AGENTS.md` was preserved) and `--shims`.
- **Failure / Rollback**: Temporary extraction directories (`mktemp -d`) are trapped on `EXIT INT TERM`; failed downloads abort with non-zero exit code before mutating target directories.

## Interface & Data Contracts
- **CLI Usage (`install.sh`)**:
  - Local project install (default): `sh install.sh [-l|--local] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]`
  - Remote one-liner: `curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh`
  - Global skill sync: `sh install.sh -g [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]`
- **CLI Usage (`jarn-verify.sh`)**:
  - `sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]`
- **Release Packaging Contract**:
  - `COPYFILE_DISABLE=1 tar --exclude='.DS_Store' --exclude='*/.DS_Store' -czf dist/jarn.tar.gz -C . .agents templates`
  - Attached as `jarn.tar.gz` on `vX.Y.Z` GitHub Releases (automated via Release Please + `.github/workflows/release.yml`).
- **Errors**: Exit `2` on invalid CLI flags/modes; Exit `1` on unresolved release tags, missing download payloads, or failed verification gates.

## Acceptance & Verification
- **Happy Path**: `sh -n install.sh .agents/scripts/jarn-verify.sh` exits `0`; running `sh install.sh --from-local . <tmp>` handles `greenfield`, `brownfield`, `update-upgrade` (v1 `AGENTS.md`), and `update-same` accurately with matching `[AI DIRECTIVE]` outputs, and `sh install.sh -g --from-local .` syncs native skill homes cleanly.
- **Edge / Error Path**: Unknown flags or invalid `--mode` values fail fast with Exit `2`; size or Thai-character violations in `.agents/` fail `jarn-verify.sh --check-sizes` with Exit `1`.
- **Automated Command**: Run `sh -n install.sh .agents/scripts/jarn-verify.sh`; MUST exit `0`.
