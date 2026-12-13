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
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --init ./my-project --mode safe

# Migrate an existing local .agents/ project to Global (syncs machine bundle first, removes Jarn files only, preserves custom .agents/ files)
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .
```

### 2. Gemini App Tasks Setup (One-Time Cloud Skill)
Gemini App Tasks does not auto-read `AGENTS.md` or local disk skills on Turn 1. If you use **Gemini App Tasks** with Connected Folders, install the lightweight, Jarn-agnostic [`agents-preflight`](docs/howto/agents-preflight/SKILL.md) skill into your Google account **once** (never store Jarn rules itself in Cloud, so fresh machines never false-pass).

Copy and paste this prompt into a **Gemini App** chat (no repo clone needed):

```text
Fetch the file docs/howto/agents-preflight/SKILL.md from GitHub repo noyzilla/jarn (main branch) and set up "agents-preflight" in Gemini Skills (update if it already exists, and ensure it is enabled). Verify the saved skill content matches the source file.
```

Once enabled, Gemini App checks `AGENTS.md` -> verifies `agents-dependencies` on your local disk (`$HOME/.jarn/VERSION` or `.agents/`) -> stops with an install/upgrade notice if missing, or loads `$HOME/.jarn/` locally when satisfied.

### 3. Local Project Vendor (Optional `-l` / `--local`)
Vendors `.agents/` (`rules/`, `skills/`, `jarn-verify.sh`, `templates/`) + git-ignored Shadow Templates (`.agents/.jarn-templates/`) directly inside a repository with Zero-Conflict Seeding — useful for shared team repos or ephemeral Cloud VMs:

```sh
# Vendor .agents/ into the current repository (or pass [target-dir])
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- -l
```

## AI Quick Prompts
Copy any of these self-contained prompts into your AI chat inside a target project (downloads from GitHub; works even if the AI has no prior Jarn context):

- **Migrate Local Jarn (`.agents/`) to Global:**
  ```text
  Migrate this repository from repo-local Jarn (.agents/) to Global Jarn (~/.jarn/ and ~/.gemini/skills/).
  1. Run: curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .
     This installs Jarn globally on the machine and removes only Jarn-managed files from .agents/ while preserving custom project files.
  2. Read ~/.jarn/templates/AGENTS.md and ~/.jarn/skills/jarn-framework-update/SKILL.md.
  3. Update root AGENTS.md to declare agents-dependencies.jarn, the Preflight Guard, and global jarn-verify, while keeping existing project commands and Subsystem Registry intact.
  4. Fix any broken .agents/jarn-* path references in docs/ or README.md.
  ```
- **Initialize a Clean Project with Global Jarn:**
  ```text
  Initialize this project with Global Jarn (zero Jarn boilerplate in .agents/).
  1. Run: curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --init . --mode safe
     This installs Jarn globally (~/.jarn/, ~/.gemini/skills/, ~/.local/bin/jarn-verify) and scaffolds clean root docs (AGENTS.md, ARCHITECTURE.md, docs/, TASK.md, CHANGELOG.md).
  2. Inspect the repository manifests (e.g. package.json, go.mod, pyproject.toml) and fill in AGENTS.md (Project, Core Verification Commands, and Subsystem Ownership Registry) and docs/README.md.
  ```
- **Update Global Jarn & Align Project Docs:**
  ```text
  Update Global Jarn on this machine and align this repository with the installed version.
  1. Run: curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh
  2. Read ~/.jarn/skills/jarn-framework-update/SKILL.md and follow it to bump agents-dependencies.jarn in AGENTS.md and align docs/specs/ and root docs with the installed version.
  ```

## Architecture & Docs
- [AGENTS.md](AGENTS.md) — Thin L0 entrypoint, `agents-dependencies` guard, `,,` hotkeys, and Subsystem Registry
- [ARCHITECTURE.md](ARCHITECTURE.md) — Swarm-Native principles and module layout
- [docs/README.md](docs/README.md) — Documentation taxonomy (`specs/`, `adr/`, `howto/`, `exp/`)
- [docs/adr/0012-swarm-native-v2-architecture.md](docs/adr/0012-swarm-native-v2-architecture.md) — Jarn v2 architectural decision & Do-Not-Undo Invariants
- [docs/howto/workflow-multi-agent-cheatsheet.md](docs/howto/workflow-multi-agent-cheatsheet.md) — Multi-agent routing (`Gemini App` / `agy` / `Cloud`), 1-to-1 `,,` hotkeys, and v1->v2 upgrade cheat sheet
- [docs/howto/language-presets.md](docs/howto/language-presets.md) — Verification command presets for Go, TS/Node, Python, Rust, and Java/Kotlin
