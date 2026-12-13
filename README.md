# Jarn v2 — Swarm-Native AI Development Blueprint

Language-agnostic, tool-agnostic blueprint for **Orchestrator + Subagents / AI Swarm** workflows across **Gemini App (Tasks), Antigravity (`agy`), Claude Code, and Cursor**.

## Why Jarn v2?
- **Clean Repos by Default (`agents-dependencies`):** Downstream projects keep `.agents/` free of Jarn boilerplate and declare `agents-dependencies` in root `AGENTS.md`. Agents verify installed SemVer before starting (`[jarn X.Y.Z]` in `agy` or `$HOME/.jarn/VERSION` in Gemini App) and halt if missing or outdated.
- **>90% Less L0 Token Overhead:** Thin, self-contained `AGENTS.md` (<= 2,500 chars) + single `always_on` rule `jarn-core.md` (<= 2,500 chars) fit in ~1,200 tokens. Heritage `L2` rules and skills load strictly on demand.
- **Two-Axis Control + Adaptive Checkpoints & 1-to-1 `,,` Hotkeys:**
  - `interactive` (human chat default): **Source Read-Only by default** with surgical living-draft patching and native clickable checkpoints (`Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Explore ,,e`).
  - `autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`): **Zero human ceremony** — runs inside `write_scope`, executes `verify_cmd` to Exit 0, and returns `PASS` / `BLOCKED`.
  - `safe` (production / multi-agent swarm) vs `fast` (solo R&D / PoC).
- **Zero-Drift Cross-Agent Handoffs (`,,h` & `,,e`):** Machine-Dense English local `.scratch/<task>/` handoffs (`,,h` for `Gemini App` <-> `agy`) paired with git-tracked `docs/exp/` (`,,e` for mid-consult parking and zero-`rsync` cross-machine / ephemeral Cloud VM handoffs).
- **Parallel-by-Contract (Disjoint Ownership):** Scoped specs in `docs/specs/<subsystem>.md` declare `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`. Parallel subagents run safely whenever `write_scope(A) ∩ write_scope(B) == ∅`.
- **Tool-Agnostic Automated Gates:** `jarn-verify` (POSIX `sh`) validates branch isolation, secret safety, `write_scope`, diff hygiene, and agent file size budgets without IDE lock-in.

## Installation (`install.sh`)

Installs **globally on your machine by default** (`-g --rules` behavior), keeping downstream repositories clean while guaranteeing every machine verifies `agents-dependencies` before working.

### 1. Global Machine Install — Default (Recommended)
Syncs `[jarn X.Y.Z]`-stamped `jarn-*` skills (`~/.gemini/config/skills/`, `~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`), global rules (`~/.gemini/config/rules/`), local machine bundle (`~/.jarn/` + Gemini App sandbox mirrors), and `~/.local/bin/jarn-verify` without modifying global `GEMINI.md` / `CLAUDE.md`:

```sh
# Install or update Jarn globally on this machine (pass --no-rules to skip global rules)
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh

# Initialize a brand-new clean project (root docs + agents-dependencies guard, zero .agents/ Jarn files)
sh install.sh --init ./my-project --mode safe

# Migrate an existing local .agents/ project to Global (syncs machine bundle first, removes Jarn files only, preserves custom .agents/ files)
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .
```

### 2. Gemini App Tasks Setup (One-Time Cloud Skill)
Gemini App Tasks does not auto-read `AGENTS.md` or local disk skills on Turn 1. If you use **Gemini App Tasks** with Connected Folders, install the lightweight, Jarn-agnostic [`agents-preflight`](docs/howto/agents-preflight/SKILL.md) skill into your Google account **once** (never store Jarn rules itself in Cloud, so fresh machines never false-pass):
- **Option 1 (UI Upload):** Open **Skills Manager** in Gemini App and upload `docs/howto/agents-preflight/SKILL.md`.
- **Option 2 (In-Chat Import):** Connect this repository in a Gemini App Task and instruct it to save `docs/howto/agents-preflight/SKILL.md` as a user skill.
- Once enabled, Gemini App checks `AGENTS.md` -> verifies `agents-dependencies` on your local disk (`$HOME/.jarn/VERSION` or `.agents/`) -> stops with an install/upgrade notice if missing, or loads `$HOME/.jarn/` locally when satisfied.

### 3. Local Project Vendor (Optional `-l` / `--local`)
Vendors `.agents/` (`rules/`, `skills/`, `jarn-verify.sh`, `templates/`) + git-ignored Shadow Templates (`.agents/.jarn-templates/`) directly inside a repository with Zero-Conflict Seeding — useful for shared team repos or ephemeral Cloud VMs:

```sh
# Vendor .agents/ into the current repository (or pass [target-dir])
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- -l

# Or run from a local checkout
sh install.sh -l [--mode safe|fast] [--shims] [--gh] [--from-local <path>] [target-dir]
```

## AI Quick Prompts
Copy any of these prompts into your AI chat inside a target project (downloads directly from GitHub, no local `install.sh` needed):

- **Migrate Local (`.agents/`) to Global:**
  `curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .` — run this, then update `AGENTS.md` (`agents-dependencies` + `jarn-verify`), Subsystem Registry, and docs.
- **Initialize a Clean Project:**
  `curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --init .` — run this, then fill `AGENTS.md` commands and Subsystem Registry from the project manifests.
- **Update Jarn & Align Docs:**
  `curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh` — run this, then run `jarn-framework-update` to align `AGENTS.md`, specs, and docs with the installed version.

## Architecture & Docs
- [AGENTS.md](AGENTS.md) — Thin L0 entrypoint, `agents-dependencies` guard, `,,` hotkeys, and Subsystem Registry
- [ARCHITECTURE.md](ARCHITECTURE.md) — Swarm-Native principles and module layout
- [docs/README.md](docs/README.md) — Documentation taxonomy (`specs/`, `adr/`, `howto/`, `exp/`)
- [docs/adr/0012-swarm-native-v2-architecture.md](docs/adr/0012-swarm-native-v2-architecture.md) — Jarn v2 architectural decision & Do-Not-Undo Invariants
- [docs/howto/workflow-multi-agent-cheatsheet.md](docs/howto/workflow-multi-agent-cheatsheet.md) — Multi-agent routing (`Gemini App` / `agy` / `Cloud`), 1-to-1 `,,` hotkeys, and v1->v2 upgrade cheat sheet
- [docs/howto/language-presets.md](docs/howto/language-presets.md) — Verification command presets for Go, TS/Node, Python, Rust, and Java/Kotlin
