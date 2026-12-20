---
title: "Installer and Asset Distribution"
status: active
owner: "installer"
tags: [spec, installer, distribution, release, ci, global, preflight, brainstorm, v2]
synapses: ["CONTEXT.md", "install.sh", ".agents/scripts/jarn-verify.sh", "README.md", ".github/workflows/ci.yml", ".github/workflows/release.yml", "docs/adr/0003-shadow-merge-architecture.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Spec: Installer and Asset Distribution

- **Last Verified**: 2026-12-20

## Domain Vocabulary
- **Canonical Terms**: `Zero-Conflict Seeding` (copy missing root files without overwriting existing ones), `Shadow Templates` (`.agents/.jarn-templates/`), `Machine Jarn Bundle` (`$HOME/.jarn/`), `Global Home Sync` (`install.sh` default / `-g`).
- **Forbidden Synonyms**: `overwrite mode`, `.pending-merge`, `cloud jarn bundle`.

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `install.sh`, `.agents/scripts/*`, `templates/**`, `.github/workflows/*.yml`, `README.md`, `docs/specs/installer-asset-distribution.md`
- **`read_only`**: `AGENTS.md`, `docs/specs/agent-file-standards.md`, `docs/adr/0003-shadow-merge-architecture.md`, `docs/adr/0012-swarm-native-v2-architecture.md`
- **Inbound Callers**: Developers running `install.sh` locally or via `curl | sh`, `jarn-framework-update` skill, Turn-1 `agents-dependencies` Preflight Guards checking `[jarn X.Y.Z]` / `$HOME/.jarn/VERSION`, and GitHub Actions CI/Release workflows.
- **Outbound Dependencies**: POSIX `sh`, `tar`, `curl` / `gh` CLI, `git`, and GitHub Releases API.
- **`interface_contract`**: `install.sh` CLI flags (`-g|--global` default with `--rules`, `--no-rules`, `-l|--local` optional project vendor, `--clean [dir]` local-to-global cleanup, `--targets`, `--init`, `--mode`, `--shims`, `--gh`, `--from-local`), `[jarn ${SEMVER}]` skill description version stamping, `$HOME/.jarn/` + `~/.gemini/users/*/.jarn/` local machine bundle, `--init <dir>` full clean project seeding (zero `.agents/` Jarn files, stamping `agents-dependencies.jarn: "^${SEMVER}"`), `.agents/scripts/jarn-verify.sh` CLI gates (including `--pre-merge`), and `jarn.tar.gz` archive layout
- **`verify_cmd`**: `sh -n install.sh .agents/scripts/jarn-verify.sh`

## Scope & Domain Rules
- **Purpose**: Governs POSIX `sh` installation (`-g|--global` with `--rules` as machine-wide default for `agy` and `Gemini App Tasks`, or `-l|--local` optional per-project `.agents/` vendoring), version stamping for zero-script Turn-1 preflight verification, full clean-project `--init` seeding, CI/Release automation, and tool-agnostic verification (`jarn-verify.sh`).
- **Invariants**:
  - **Root Entrypoint & Pure POSIX `sh`**: `install.sh` and `.agents/scripts/jarn-verify.sh` MUST execute under pure POSIX `sh` (`set -eu`, `shellcheck -s sh` clean) with zero Python/Node bootstrap dependencies and zero separate cloud-skill build scripts.
  - **Global Machine Default (`-g` + `--rules`) & Optional Local (`-l|--local`)**: Running `install.sh` without scope flags MUST perform global machine sync (`-g` + `--rules`) so downstream projects stay clean without `.agents/` Jarn bloat while `AGENTS.md` `agents-dependencies` enforces presence and SemVer. Passing `-l|--local` explicitly vendors `.agents/` (`rules/`, `skills/`, `scripts/jarn-verify.sh`, `templates/`, `.jarn-version`, and git-ignored `.agents/.jarn-templates/`) and seeds missing root baseline files from `templates/` — including `templates/.editorconfig` and English-only `templates/.gitignore` — without overwriting existing project files.
  - **Asset Distribution Hierarchy**:
    - **Tier 1 (Release Asset)**: Fetch `jarn.tar.gz` from GitHub Releases (`releases/download/${VERSION}/jarn.tar.gz`).
    - **Tier 2 (Tarball Fallback)**: Seamlessly fall back to repository tarball (`repos/${REPO}/tarball/${VERSION}`) if `jarn.tar.gz` is absent, or copy directly from `--from-local <dir>` (resolving real SemVer from `templates/AGENTS.md`).
  - **Payload Purity & Skill Version Stamping (`[jarn X.Y.Z]`)**:
    - `jarn.tar.gz` MUST package strictly `.agents/` and `templates/` (excluding `.DS_Store`, `.agents/.jarn-templates`, and `.agents/.jarn-version`), bundling `VERSION` and all 14 reference templates (`AGENTS.md`, `ARCHITECTURE.md`, `docs-README.md`, `spec.md`, `adr.md`, `exp.md`, `brainstorm.md`, `brainstorm-round.md`, `brainstorm-synthesis.md`, `architecture.md`, `design.md`, `howto.md`, `plan.md`, `task-packet.md`) under `jarn-framework-update/assets/`, AND bundling per-skill templates directly into `jarn-spec/assets/spec.md`, `jarn-decisions/assets/adr.md`, `jarn-consult/assets/{plan,task-packet,exp}.md`, and `jarn-brainstorm/assets/{brainstorm,brainstorm-round,brainstorm-synthesis}.md`.
    - Whenever `install.sh` syncs `jarn-*/SKILL.md` (globally or via `-l`) and during release packaging, it MUST stamp `[jarn ${SEMVER}] ` (where `${SEMVER}` strips any leading `v` from `${VERSION}`) at the start of each skill's `description:` frontmatter field so AI agents with native skill catalogs (`agy`) immediately compare the installed SemVer against `agents-dependencies` in memory without running shell commands.
  - **Global Machine Sync (Default / `-g|--global`, `--rules` / `--no-rules`, & Gemini App Sandbox Mirroring)**:
    - Sync `jarn-*` skills (stamped with `[jarn ${SEMVER}]` + full `assets/templates/`) into `~/.gemini/config/skills/` (`agy` App & CLI) and `~/.gemini/skills/` (if targeted), `~/.claude/skills/`, `~/.cursor/skills/`, and install executable `~/.local/bin/jarn-verify`.
    - Global rules (`--rules`, enabled by default in global mode unless `--no-rules` is passed) sync `jarn-*.md` rules into `~/.gemini/config/rules/` (replacing only `jarn-*.md` files), while **never** modifying global `~/.gemini/GEMINI.md` or `~/.claude/CLAUDE.md` (`ADR-0012` invariant).
    - **Machine Bundle & Gemini App Sandbox Mirror (`$HOME/.jarn/`)**: In global mode for target `gemini`, sync a complete machine bundle (`VERSION` containing `${SEMVER}`, `rules/`, `skills/`, `templates/`, `scripts/jarn-verify.sh`) into `${HOME}/.jarn/` AND mirror it into every existing `${HOME}/.gemini/users/*/.jarn/` directory so `Gemini App Tasks` (whose Cloud `agents-preflight` skill checks `$HOME/.<name>/VERSION`) resolves `jarn` and loads `L2` rules/skills/templates + `jarn-verify.sh` locally on disk with zero lookup instructions inside `AGENTS.md`.
  - **Full Clean Project Initialization (`install.sh --init <dir>`)**:
    - When `--init <dir>` is passed in global mode, `install.sh` MUST zero-conflict seed the entire clean starter template tree from `templates/` (`AGENTS.md` stamped with `${SAFETY_MODE}` and `jarn: "^${SEMVER}"` in `agents-dependencies`, `ARCHITECTURE.md`, `CONTEXT.md`, `CONTRIBUTING.md`, `TASK.md`, `CHANGELOG.md`, `README.md`, `.editorconfig`, `.gitignore`, and `docs/`, plus optional `--shims` and `git init -q` if absent) into `<dir>` while writing **zero `.agents/` files** into `<dir>`. Also support reading both `agents-dependencies` (`jarn: "^X.Y.Z"`) and legacy `**Jarn**: \`vX.Y.Z\`` when inspecting existing `AGENTS.md` files during upgrades.
  - **Hardened Verification Gates (`jarn-verify.sh`) & CI (`.github/workflows/ci.yml`)**:
    - `jarn-verify.sh` enforces `safe` branch isolation, expanded secret/private-key detection, rename-aware `--scope` validation (`orig -> dest`), `--pre-merge` (and `safe`-mode `main`) `docs/exp/` crystallization validation, Zero Root/Scratch loose-file hygiene, and tiered `--check-sizes` budgets (`2,500` `AGENTS.md` / `3,000` `jarn-core.md` / `5,000` L0 combined / `6,000` L2 rules / `6,000` skills / `8,000` references).

## State Machine / Flow
- **Flow**: `Parse Flags (-g default with --rules | -l|--local optional)` -> `Acquire Payload & Resolve SemVer` -> `Branch by Scope`:
  - `global` (default / `-g`): Detect/filter targets (`gemini,claude,cursor`) -> Sync stamped `jarn-*` skills + 14 `assets/templates/` -> Install `~/.local/bin/jarn-verify` -> Sync `${HOME}/.jarn/` and mirror to `${HOME}/.gemini/users/*/.jarn/` -> Sync `jarn-*.md` to `~/.gemini/config/rules/` (unless `--no-rules`) -> If `--init <dir>`, zero-conflict seed full `templates/` tree into `<dir>` without `.agents/` (plus optional `--shims`).
  - `local` (`-l|--local`): Purge legacy v1 framework files (preserving user `.scratch/*/issues/`) -> Sync `.agents/` (with `[jarn ${SEMVER}]` skill stamps) + `.agents/.jarn-templates/` -> Zero-conflict seed missing root files -> Stamp `.agents/.jarn-version` -> Emit scenario-specific `[AI NEXT STEP]`.
- **Failure / Rollback**: Temporary extraction directories (`mktemp -d`) are trapped on `EXIT INT TERM`; failed downloads abort with non-zero exit code before mutating target directories.

## Interface & Data Contracts
- **CLI Usage (`install.sh`)**:
  - Global machine sync (default): `sh install.sh [-g|--global] [--clean [target-dir]] [--rules|--no-rules] [--targets gemini,claude,cursor] [--init <dir>] [--mode safe|fast] [--shims] [--gh] [--from-local <dir>]`
  - Local project vendor (optional): `sh install.sh -l|--local [--mode safe|fast] [--shims] [--gh] [--from-local <dir>] [target-dir]`
- **CLI Usage (`jarn-verify.sh`)**:
  - `sh .agents/scripts/jarn-verify.sh [--mode safe|fast] [--pre-merge] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]`
- **Release Packaging Contract (`.github/workflows/release.yml`)**:
  - Pre-package gate: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
  - Archive only: build `dist/jarn.tar.gz` (`.agents` + `templates`), hash in `dist/checksums.txt`, and attach `dist/jarn.tar.gz` + `dist/checksums.txt` via `gh release upload` (zero separate `jarn-SKILL.md` release asset).
- **Errors**: Exit `2` on invalid CLI flags/modes; Exit `1` on unresolved release tags, missing download payloads, or failed verification gates.

## Acceptance & Verification
- **Happy Path**: `sh -n install.sh .agents/scripts/jarn-verify.sh` and `jarn-verify.sh --check-sizes` exit `0`; `install.sh` (default global) stamps `[jarn ${SEMVER}]` in synced skill descriptions, populates `$HOME/.jarn/` + `~/.gemini/users/*/.jarn/`, and `install.sh --init <dir>` seeds a complete clean project without `.agents/`.
- **Edge / Error Path**: Unknown flags or invalid `--mode` values fail fast with Exit `2`; ceiling overruns, leaked key files, loose `.scratch/` files, uncrystallized `docs/exp/*.md` under `--pre-merge`, or Thai characters in `.agents/` fail `jarn-verify.sh` with Exit `1`.
- **Automated Command**: Run `sh -n install.sh .agents/scripts/jarn-verify.sh`; MUST exit `0`.
