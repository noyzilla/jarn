# System Architecture (Jarn v2)

## Overview
Jarn v2 is a **Swarm-Native, Tool-Agnostic AI Development Blueprint** designed for Orchestrator + Subagents workflows across multiple AI surfaces (Gemini App Tasks, Antigravity `agy`, Gemini CLI, Claude Code, and Cursor).

## Architectural Principles
- **Layered Context Loading (L0/L1/L2)**: Keep L0 (`AGENTS.md` + `jarn-core.md`) under ~1,200 tokens; load subsystem specs (`L1`) and active ADRs/rules (`L2`) strictly on demand ([adr-0012](docs/adr/0012-swarm-native-v2-architecture.md)).
- **Two-Axis Control + Adaptive Checkpoints**: Separate **Execution Mode** (`interactive` read-only alignment with clickable checkpoints and 1-to-1 `,,` hotkeys vs `autonomous` background execution) from **Safety Profile** (`safe` production/swarm vs `fast` R&D/PoC).
- **Parallel-by-Contract (Disjoint Ownership)**: Enable safe concurrent subagent execution whenever subsystem `write_scope` boundaries are disjoint (`write_scope(A) ∩ write_scope(B) == ∅`).
- **Automated Verification Gates**: Replace manual human ceremonies with machine-verifiable checks (`jarn-verify.sh`, subsystem `verify_cmd`, Exit Code 0).
- **Local-First + `-g` Hybrid Distribution**: Default to vendoring `.agents/` per project (`sh install.sh`, like `npm install`) for Clone-and-Run portability across Connected Folders, IDEs, and Cloud VMs, while supporting `-g|--global` native tool-home skill sync (`~/.gemini/skills/`, `~/.gemini/antigravity/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) for external repos.
- **Linear Version Lifecycle**: Forward development on `main` with SemVer tags ([adr-0006](docs/adr/0006-linear-version-lifecycle.md)).

## Core Modules
- **Thin Root Entry (`AGENTS.md`)**: Self-contained L0 invariants, 1-to-1 `,,` hotkeys, Safety Profile, Subsystem Ownership Registry, and core verify commands.
- **Layered Rules (`.agents/rules/`)**: One `always_on` core rule (`jarn-core.md`) + three compact on-demand rules (`jarn-gates.md`, `jarn-conventions.md`, `jarn-architecture.md`).
- **On-Demand Skills (`.agents/skills/`)**: Machine-dense runbooks (`jarn-spec`, `jarn-review`, `jarn-decisions`, `jarn-diagnostics`, `jarn-release`, `jarn-framework-update`, `jarn-consult`, `jarn-summary`).
- **Tool-Agnostic Verifier (`.agents/scripts/jarn-verify.sh`)**: POSIX `sh` automated gate runner validating branch/mode, secret safety, `write_scope`, diff hygiene, and agent file size budgets.
- **Unified Installer (`install.sh`)**: Pure POSIX `sh` installer defaulting to local `.agents/` project setup + Shadow Templates (emitting scenario-aware `[AI DIRECTIVE]` blocks for Greenfield setup, Brownfield adoption, and Framework upgrades), plus `-g|--global`, `--shims`, and `--mode safe|fast`.

## System Documentation
See [docs/README.md](docs/README.md) for taxonomy:
- `docs/specs/` — Scoped Subsystem Specs & Ownership Matrix
- `docs/adr/` — Lightweight ADRs with `Do-Not-Undo Invariants`
- `docs/howto/` — Operational runbooks and stack presets
- `docs/exp/` — Git-tracked explorations (`,,e`) and cross-machine Git handoffs (`git rm` pre-`main` merge)
