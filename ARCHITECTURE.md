# System Architecture (Jarn v2)

## Overview
Jarn v2 is a **Swarm-Native, Tool-Agnostic AI Development Blueprint** designed for Orchestrator + Subagents workflows across multiple AI surfaces (Gemini App Tasks, Antigravity `agy`, Gemini CLI, Claude Code, and Cursor).

## Architectural Principles
- **Layered Context Loading (`L0`/`L1`/`L2`)**: Keep `L0` (`AGENTS.md` + `jarn-core.md`) under ~1,200 tokens (`<= 5,000` chars combined); load subsystem specs (`L1`) and active ADRs/heritage `L2` rules (`<= 5,000` chars) and skills (`<= 5,500` chars) strictly on demand ([adr-0012](docs/adr/0012-swarm-native-v2-architecture.md)).
- **3-Phase Sequence, Engineering Backbone & Two-Axis Control**: Separate **Execution Mode** (`interactive` Read-Only discovery -> finish Spec off `main` -> clickable `Phase 3` checkpoint with 1-to-1 `,,` hotkeys and anti-sycophancy `Engineering Backbone`, vs `autonomous` Chain-of-Command execution) from **Safety Profile** (`safe` production/swarm vs `fast` R&D/PoC).
- **Parallel-by-Contract (Disjoint Ownership)**: Enable safe concurrent subagent execution whenever subsystem `write_scope` boundaries are disjoint (`write_scope(A) ∩ write_scope(B) == ∅`).
- **Automated Verification Gates**: Replace manual human ceremonies with machine-verifiable checks (`jarn-verify.sh`, subsystem `verify_cmd`, Exit Code `0`).
- **Local-First + `-g` Machine Bundle Distribution**: Default to vendoring `.agents/` per project (`sh install.sh`, like `npm install`) for Clone-and-Run portability, while supporting `-g|--global` machine-wide sync (`~/.gemini/config/skills/`, `~/.gemini/skills/`, `$HOME/.jarn/` + Gemini App sandbox mirrors, `~/.claude/skills/`, `~/.cursor/skills/`, `~/.local/bin/jarn-verify`, and opt-in `--rules`) paired with declarative `agents-dependencies` frontmatter in `AGENTS.md` (zero Cloud Jarn skill drift).
- **Linear Version Lifecycle**: Forward development on `main` with SemVer tags ([adr-0006](docs/adr/0006-linear-version-lifecycle.md)).

## Core Modules
- **Thin Root Entry (`AGENTS.md`)**: Declarative `agents-dependencies` frontmatter + 1-line Preflight Guard, self-contained `L0` invariants, 1-to-1 `,,` hotkeys, Safety Profile, Subsystem Ownership Registry, and core verify commands.
- **Layered Rules (`.agents/rules/`)**: One `always_on` core rule (`jarn-core.md`) + four `on_demand` rules (`jarn-naming.md`, `jarn-conventions.md`, `jarn-architecture.md`, `jarn-gates.md`).
- **On-Demand Skills (`.agents/skills/`)**: Machine-dense runbooks (`jarn-consult`, `jarn-spec`, `jarn-decisions`, `jarn-diagnostics`, `jarn-review`, `jarn-release`, `jarn-framework-update`, `jarn-summary`) stamped with `[jarn X.Y.Z]` on install/release.
- **Tool-Agnostic Verifier (`.agents/scripts/jarn-verify.sh`)**: Pure POSIX `sh` verifier validating branch/mode, secret/key safety, rename-aware `write_scope`, root/scratch hygiene, and tiered size budgets.
- **Unified Installer (`install.sh`)**: Pure POSIX `sh` installer defaulting to local `.agents/` setup + Shadow Templates (emitting scenario-aware `[AI NEXT STEP]` blocks), plus `-g|--global [--rules]`, full clean-repo `--init <dir>`, `--shims`, and `--mode safe|fast`.

## System Documentation
See [docs/README.md](docs/README.md) for taxonomy:
- `docs/specs/` — Scoped Subsystem Specs & Ownership/Blast-Radius Matrix
- `docs/adr/` — Lightweight ADRs with `Do-Not-Undo Invariants`
- `docs/howto/` — Operational runbooks and stack presets
- `docs/exp/` & `docs/archived/` — Git-tracked explorations (`,,e`), cross-machine handoffs, and preserved historical research
