---
title: "Installer and Asset Distribution"
status: active
owner: "installer"
tags: [spec, installer, distribution, release, ci, global, v2]
synapses: ["CONTEXT.md", "install.sh", ".agents/scripts/jarn-verify.sh", ".agents/scripts/build-gemini-skill.sh", "README.md", ".github/workflows/ci.yml", ".github/workflows/release.yml", "docs/adr/0003-shadow-merge-architecture.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Spec: Installer and Asset Distribution

- **Last Verified**: 2026-12-13

## Ownership Matrix (Swarm Contract)
- **`write_scope`**: `install.sh`, `.agents/scripts/*`, `templates/**`, `.github/workflows/*.yml`, `README.md`, `docs/specs/installer-asset-distribution.md`
- **`read_only`**: `AGENTS.md`, `docs/specs/agent-file-standards.md`, `docs/adr/0003-shadow-merge-architecture.md`, `docs/adr/0012-swarm-native-v2-architecture.md`
- **`interface_contract`**: `install.sh` CLI flags (`-l|--local` default, `-g|--global`, `--rules`, `--targets`, `--init`, `--mode`, `--shims`, `--gh`, `--from-local`), scenario-aware `[AI NEXT STEP]` stdout blocks, `.agents/scripts/jarn-verify.sh` CLI flags & tiered size checks, `.agents/scripts/build-gemini-skill.sh` compiled release skill (`dist/jarn-SKILL.md`), CI/Release workflows, and `jarn.tar.gz` archive layout
- **`verify_cmd`**: `sh -n install.sh .agents/scripts/jarn-verify.sh`

## Scope & Domain Rules
- **Purpose**: Governs POSIX `sh` installation (defaulting to local `.agents/` vendoring like `npm install`, with `-g|--global` for native tool-home sync like `npm install -g`), scenario-aware `[AI NEXT STEP]` handoffs for safe v1-to-v2 project upgrades, compiled single-file cloud skill packaging (`dist/jarn-SKILL.md`), CI/Release automation, and tool-agnostic verification (`jarn-verify.sh`).
- **Invariants**:
  - **Root Entrypoint & Pure POSIX `sh`**: `install.sh`, `.agents/scripts/jarn-verify.sh`, and `.agents/scripts/build-gemini-skill.sh` MUST execute under pure POSIX `sh` (`set -eu`, `shellcheck -s sh` clean) with zero Python/Node bootstrap dependencies.
  - **Local-First Default (`-l|--local`)**: Running `install.sh` without scope flags MUST install `.agents/` (`rules/`, `skills/`, `scripts/jarn-verify.sh`, `templates/`, and git-ignored `.agents/.jarn-templates/`) into the target project directory for Clone-and-Run portability across Connected Folders, IDEs, and ephemeral Cloud VMs.
  - **Asset Distribution Hierarchy**:
    - **Tier 1 (Release Asset)**: Fetch `jarn.tar.gz` from GitHub Releases (`releases/download/${VERSION}/jarn.tar.gz`).
    - **Tier 2 (Tarball Fallback)**: Seamlessly fall back to repository tarball (`repos/${REPO}/tarball/${VERSION}`) if `jarn.tar.gz` is absent, or copy directly from `--from-local <dir>` (resolving real SemVer from `templates/AGENTS.md`).
  - **Payload Purity & Pre-Stamped Release Assets**: `jarn.tar.gz` MUST package strictly `.agents/` and `templates/` (excluding `.DS_Store`, `.agents/.jarn-templates`, and `.agents/.jarn-version`), with `jarn-framework-update/assets/VERSION` and reference `assets/templates/` pre-bundled during release packaging after passing `jarn-verify.sh --check-sizes`.
  - **Zero-Conflict Seeding, Safe v1 Cleanup & Scenario-Aware `[AI NEXT STEP]`**:
    - Purge obsolete v1 framework files (`hooks.json`, `hook-guard.sh`, `jarn-framework-update.sh`, nested `.agents/rules/jarn/`, static `0000-template.md`), while **never** deleting user in-flight `.scratch/<task>/issues/*.md` tasks.
    - Detect active `main` branch (`safe`-mode branch gate warning), legacy `REVIEW.md`/`DESIGN.md`, and in-flight `.scratch/*/issues/` counts, and emit a structured `[AI NEXT STEP]` block routing the AI agent through `jarn-framework-update` (`chore/jarn-v2-upgrade` branch first -> surgical migration plan -> Adaptive Checkpoint `[,,p] Proceed | [,,a] Auto`).
  - **Global Home Sync (`-g|--global` & Optional `--rules`)**:
    - For target `gemini`, sync `jarn-*` skills (including bundled `jarn-framework-update/assets/templates/` for global template resolution) into **both** `~/.gemini/config/skills/` (Antigravity App & CLI) and `~/.gemini/skills/` (Gemini CLI), plus `~/.gemini/antigravity/skills/` if present; sync `~/.claude/skills/` and `~/.cursor/skills/` when targeted, and install executable `jarn-verify` to `~/.local/bin/jarn-verify`.
    - When `--rules` is passed alongside `-g` (`sh install.sh -g --rules`), additionally sync `jarn-*.md` rules into `~/.gemini/config/rules/` (replacing only `jarn-*.md` files) for workstations adopting Jarn globally across workspaces, while **never** modifying global `~/.gemini/GEMINI.md` or `~/.claude/CLAUDE.md` (`ADR-0012` invariant).
  - **Compiled Cloud Companion Skill (`dist/jarn-SKILL.md`, Zero Dual Source in Git)**:
    - Never maintain a separate hand-edited global `SKILL.md` in git. Instead, `.agents/scripts/build-gemini-skill.sh` compiles a lean (`<= 4,500` chars), English-only `dist/jarn-SKILL.md` (`name: jarn` YAML frontmatter) at release/build time for cloud/mobile accounts that cannot read local `~/.gemini/` directories, attached to GitHub Releases and documented in `README.md`.
  - **Hardened Verification Gates (`jarn-verify.sh`) & CI (`.github/workflows/ci.yml`)**:
    - `jarn-verify.sh` enforces `safe` branch isolation, expanded secret/private-key file detection (`.env`, `.pem`, `.key`, `.p12`, `id_rsa`, `id_ed25519`, `credentials.json`), rename-aware `--scope` validation (`orig -> dest`), Zero Root/Scratch loose-file hygiene, and tiered `--check-sizes` budgets (`2,500` L0 / `5,000` L2 rules / `5,500` skills).
    - Every push to `main` and pull request MUST pass `jarn-verify.sh --check-sizes` and `shellcheck -s sh` on all POSIX scripts.

## State Machine / Flow
- **Flow**: `Parse Flags (-l default | -g [--rules])` -> `Acquire Payload & Resolve SemVer` -> `Branch by Scope`:
  - `local` (default): Purge legacy v1 framework files (preserving user `.scratch/*/issues/`) -> Sync `.agents/` + `.agents/.jarn-templates/` -> Zero-conflict seed missing root files -> Detect active branch, legacy `REVIEW.md`/`DESIGN.md`, & `AGENTS.md` stamp -> Stamp `.agents/.jarn-version` -> Emit scenario-specific `[AI NEXT STEP]` (`greenfield` | `brownfield` | `update-upgrade` | `update-same`).
  - `global` (`-g`): Detect/filter targets (`gemini,claude,cursor`) -> Sync `jarn-*` skills + bundled `assets/templates/` (`~/.gemini/config/skills/` + `~/.gemini/skills/`) -> Install `~/.local/bin/jarn-verify` -> If `--rules`, sync `jarn-*.md` to `~/.gemini/config/rules/` -> Optionally seed thin `AGENTS.md` (`--init <dir>`) and `--shims`.
- **Failure / Rollback**: Temporary extraction directories (`mktemp -d`) are trapped on `EXIT INT TERM`; failed downloads abort with non-zero exit code before mutating target directories.

## Interface & Data Contracts
- **CLI Usage (`install.sh`)**:
  - Local project install (default): `sh install.sh [-l|--local] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]`
  - Remote one-liner: `curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh`
  - Global skill (& optional rule) sync: `sh install.sh -g [--rules] [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]`
- **CLI Usage (`jarn-verify.sh` & `build-gemini-skill.sh`)**:
  - `sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]`
  - `sh .agents/scripts/build-gemini-skill.sh [output-path]` (defaults to `dist/jarn-SKILL.md`; verifies `<= 4,500` chars and zero Thai/emojis)
- **Release Packaging Contract (`.github/workflows/release.yml`)**:
  - Pre-package gate: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh .agents/scripts/build-gemini-skill.sh"`
  - Archive & Cloud Skill: build `dist/jarn.tar.gz` (`.agents` + `templates`) and `dist/jarn-SKILL.md` (`releases/latest/download/jarn-SKILL.md`), hash both in `dist/checksums.txt`, and attach all three via `gh release upload`.
- **Errors**: Exit `2` on invalid CLI flags/modes; Exit `1` on unresolved release tags, missing download payloads, or failed verification gates.

## Acceptance & Verification
- **Happy Path**: `sh -n` on all scripts and `jarn-verify.sh --check-sizes` exit `0`; `install.sh -g` syncs `~/.gemini/config/skills/`, `~/.gemini/skills/`, and `~/.local/bin/jarn-verify` cleanly (plus `~/.gemini/config/rules/` when `--rules` is specified).
- **Edge / Error Path**: Unknown flags or invalid `--mode` values fail fast with Exit `2`; ceiling overruns, leaked key files, loose `.scratch/` files, or Thai characters in `.agents/` fail `jarn-verify.sh` with Exit `1`.
- **Automated Command**: Run `sh -n install.sh .agents/scripts/jarn-verify.sh`; MUST exit `0`.
