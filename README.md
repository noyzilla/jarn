# Jarn v2 — Swarm-Native AI Development Blueprint

Language-agnostic, tool-agnostic blueprint for **Orchestrator + Subagents / AI Swarm** workflows across **Gemini App (Tasks), Antigravity (`agy`), Gemini CLI, Claude Code, and Cursor**.

## Why Jarn v2?
- **>90% Less L0 Token Overhead:** Thin, self-contained `AGENTS.md` (<= 2,500 chars) + single `always_on` rule `.agents/rules/jarn-core.md` (<= 2,500 chars) fit in ~1,200 tokens. All other rules and skills load strictly on demand in a machine-dense format.
- **Two-Axis Control + Adaptive Checkpoints & 1-to-1 `,,` Hotkeys:**
  - `interactive` (human chat default): **Source Read-Only by default** with surgical living-draft patching and native clickable checkpoints (`Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Explore ,,e`).
  - `autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`): **Zero human ceremony** — runs inside `write_scope`, executes `verify_cmd` to Exit 0, and returns `PASS` / `BLOCKED`.
  - `safe` (production / multi-agent swarm) vs `fast` (solo R&D / PoC).
- **Zero-Drift Cross-Agent Handoffs (`,,h` & `,,e`):** Machine-Dense English local `.scratch/<task>/` handoffs (`,,h` for `Gemini App` <-> `agy`) paired with git-tracked `docs/exp/` (`,,e` for mid-consult parking and zero-`rsync` cross-machine / ephemeral Cloud VM handoffs).
- **Parallel-by-Contract (Disjoint Ownership):** Scoped specs in `docs/specs/<subsystem>.md` declare `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`. Parallel subagents run safely whenever `write_scope(A) ∩ write_scope(B) == ∅`.
- **Lightweight ADRs (`docs/adr/`):** Zero-token status postfixes (`.superseded.md`, `.deprecated.md`, `.rejected.md`) plus explicit **Do-Not-Undo Invariants** preventing stateless subagents from regressing settled decisions.
- **Tool-Agnostic Automated Gates:** `.agents/scripts/jarn-verify.sh` (POSIX `sh`) validates branch isolation, secret safety, `write_scope`, diff hygiene, and agent file size budgets without IDE lock-in.

## Installation (`install.sh`)

Works like `npm`: **installs locally into `.agents/` of your project by default** (printing an automatic `[AI DIRECTIVE]` so an AI agent running the script immediately prepares your Greenfield setup, Brownfield adoption, or v1->v2 migration plan), with **`-g` (`--global`)** available for global native tool-home skill sync.

### 1. Project Install — Default (`.agents/` in Repo, Recommended)
Vendors `.agents/` (`rules/`, `skills/`, `jarn-verify.sh`, `templates/`) + git-ignored Shadow Templates (`.agents/.jarn-templates/`) with Zero-Conflict Seeding (never overwrites existing `AGENTS.md` or root docs) — works seamlessly across Gemini App Connected Folders, `agy`, CLI agents, and cloned Cloud VMs:

```sh
# Install / adopt / upgrade Jarn in the current repository (or pass [target-dir])
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh

# Or run from a local checkout with optional flags
sh install.sh [--mode safe|fast] [--shims] [--gh] [--from-local <path>] [target-dir]
```

### 2. Global Machine Sync (`-g` / `--global` — Zero `.agents/` Clean Projects)
Syncs `[jarn X.Y.Z]`-stamped `jarn-*` skills into native AI tool homes (`~/.gemini/config/skills/`, `~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`), writes the local machine bundle (`~/.jarn/` + Gemini App sandbox mirrors), installs `~/.local/bin/jarn-verify`, and optionally installs global rules (`--rules`) without modifying global `GEMINI.md` / `CLAUDE.md`:

```sh
# Sync skills, machine bundle (~/.jarn/), verifier CLI, and global rules
sh install.sh -g --rules

# Seed a complete clean project (root docs + agents-dependencies guard in AGENTS.md, zero .agents/ Jarn files)
sh install.sh -g --init ./my-project --mode safe
```

### 3. Gemini App Tasks Setup (One-Time Cloud Skill)
Gemini App Tasks does not auto-read `AGENTS.md` or local disk skills on Turn 1. If you use **Gemini App Tasks** with Connected Folders, install the lightweight, Jarn-agnostic [`agents-preflight`](docs/howto/agents-preflight/SKILL.md) skill into your Google account **once** (never store Jarn rules itself in Cloud, so fresh machines never false-pass):
- **Option 1 (UI Upload):** Open **Skills Manager** in Gemini App and upload `docs/howto/agents-preflight/SKILL.md`.
- **Option 2 (In-Chat Import):** Connect this repository in a Gemini App Task and instruct it to save `docs/howto/agents-preflight/SKILL.md` as a user skill.
- Once enabled, Gemini App checks `AGENTS.md` -> verifies `agents-dependencies` on your local disk (`$HOME/.jarn/VERSION` or `.agents/`) -> stops with an install/upgrade notice if missing, or loads `$HOME/.jarn/` locally when satisfied.

## Architecture & Docs
- [AGENTS.md](AGENTS.md) — Thin L0 entrypoint, `,,` hotkeys, and Subsystem Ownership Registry
- [ARCHITECTURE.md](ARCHITECTURE.md) — Swarm-Native principles and module layout
- [docs/README.md](docs/README.md) — Documentation taxonomy (`specs/`, `adr/`, `howto/`, `exp/`)
- [docs/adr/0012-swarm-native-v2-architecture.md](docs/adr/0012-swarm-native-v2-architecture.md) — Jarn v2 architectural decision & Do-Not-Undo Invariants
- [docs/howto/workflow-multi-agent-cheatsheet.md](docs/howto/workflow-multi-agent-cheatsheet.md) — Multi-agent routing (`Gemini App` / `agy` / `Cloud`), 1-to-1 `,,` hotkeys, and v1->v2 upgrade cheat sheet
- [docs/howto/language-presets.md](docs/howto/language-presets.md) — Verification command presets for Go, TS/Node, Python, Rust, and Java/Kotlin
