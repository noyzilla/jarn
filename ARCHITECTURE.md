# System Architecture (Jarn v2)

## Overview
Jarn v2 is a **Swarm-Native, Tool-Agnostic AI Development Blueprint** designed for Orchestrator + Subagents workflows across multiple AI surfaces (Gemini App Tasks, Antigravity `agy`, Gemini CLI, Claude Code, and Cursor).

## Architectural Principles
- **Layered Context Loading (`L0`/`L1`/`L2`)**: Keep `L0` (`AGENTS.md` `<= 2,500` chars + `jarn-core.md` `<= 3,000` chars) under ~1,200 tokens (`<= 5,000` chars combined); load subsystem specs (`L1`), active ADRs/`L2` rules (`<= 6,000` chars), skills (`<= 6,000` chars), and one-hop `references/*.md` (`<= 8,000` chars) strictly on demand ([adr-0012](docs/adr/0012-swarm-native-v2-architecture.md)).
- **3-Phase Sequence, Engineering Backbone & Two-Axis Control**: Separate **Execution Mode** (`interactive` Read-Only discovery -> finish Spec off `main` -> clickable `Phase 3` checkpoint with 1-to-1 `,,` hotkeys and anti-sycophancy `Engineering Backbone`, vs `autonomous` Chain-of-Command execution) from **Safety Profile** (`safe` production/swarm vs `fast` R&D/PoC).
- **Multi-Agent Brainstorming (`jarn-brainstorm` / `,,b`)**: Self-driving `docs/exp/YYMM-<seq>-<slug>.brainstorm.md` task plans enforce `Independent First` (`r1-review-*`), `Cross-Critique` (`r2-critique-*`), `Evidence over Opinion` tags (`[FACT]`/`[EVIDENCE]`/`[ASSUMPTION]`/`[OPINION]`), non-flattened `.brainstorm.synthesis.md`, and `Owner Decision Log` before crystallizing into `docs/specs/`, `docs/adr/`, and `docs/archived/`.
- **Parallel-by-Contract (Disjoint Ownership)**: Enable safe concurrent subagent execution whenever subsystem `write_scope` boundaries are disjoint (`write_scope(A) ∩ write_scope(B) == ∅`).
- **Automated Verification Gates**: Replace manual human ceremonies with machine-verifiable checks (`jarn verify` including `--pre-merge` `docs/exp/` crystallization guard, subsystem `verify_cmd`, Exit Code `0`).
- **Global-First Single-Binary Distribution**: Machine setup downloads the static `jarn` Go binary via thin `install.sh` (or Windows `.exe` from GitHub Releases) and runs `jarn sync` to write `[jarn X.Y.Z]`-stamped skills, `~/.gemini/config/rules/`, `$HOME/.jarn/` + Gemini App sandbox mirrors, and a POSIX `~/.local/bin/jarn-verify` shim (non-Windows). Downstream projects stay free of `.agents/` Jarn bloat, managed via `jarn init <dir>` and `jarn clean [dir]` (enforced via `agents-dependencies` frontmatter in `AGENTS.md`).
- **Linear Version Lifecycle**: Forward development on `main` with SemVer tags ([adr-0006](docs/adr/0006-linear-version-lifecycle.md)).

## Core Modules
- **Thin Root Entry (`AGENTS.md`)**: Declarative `agents-dependencies` frontmatter + 1-line Preflight Guard, Safety Profile, Subsystem Ownership Registry, and core verify commands.
- **Layered Rules (`.agents/rules/`)**: One `always_on` core rule (`jarn-core.md`) + four `on_demand` rules (`jarn-naming.md`, `jarn-conventions.md`, `jarn-architecture.md`, `jarn-gates.md`).
- **On-Demand Skills (`.agents/skills/`)**: Machine-dense runbooks (`jarn-consult`, `jarn-brainstorm`, `jarn-spec`, `jarn-decisions`, `jarn-diagnostics`, `jarn-review`, `jarn-release`, `jarn-summary`) stamped with `[jarn X.Y.Z]` on install/release.
- **Single-Binary Go CLI (`cmd/jarn/`, `internal/`)**: Zero-dependency `CGO_ENABLED=0` Go binary embedding `.agents/` and `templates/` via `//go:embed`, providing `version`, `doctor`, `update` (SHA-256 verified GitHub Release self-update + global `sync`), `sync`, `init`, `clean`, and `verify` (branch/mode, secret/key safety, rename-aware `write_scope`, `--pre-merge` `docs/exp/` crystallization, root/scratch hygiene, tiered size budgets, and Agent Skills frontmatter checks).
- **Machine Bootstrap Installer (`install.sh`)**: Thin pure POSIX `sh` Day-0 bootstrapper that detects OS/arch (`darwin`/`linux`, `arm64`/`amd64`), verifies SHA-256 against `checksums.txt`, installs `jarn` into `~/.local/bin/`, and invokes `jarn sync` (`--targets`, `--no-rules`, `--gh`, `--from-local`).

## System Documentation
See [docs/README.md](docs/README.md) for taxonomy:
- `docs/specs/` — Scoped Subsystem Specs & Ownership/Blast-Radius Matrix
- `docs/adr/` — Lightweight ADRs with `Do-Not-Undo Invariants`
- `docs/howto/` — Operational runbooks and stack presets
- `docs/exp/` & `docs/archived/` — Active multi-agent brainstorms (`.brainstorm.md` / `,,b`), solo drafts (`.draft.md` / `,,e`), Cloud handoffs (`.handoff.md`), and preserved historical research
