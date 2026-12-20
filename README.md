# Jarn v2 — Swarm-Native AI Development Blueprint

Language-agnostic, tool-agnostic blueprint for **Orchestrator + Subagents / AI Swarm** workflows across **Gemini App (Tasks), Antigravity (`agy`), Claude Code, and Cursor**.

## Why Jarn v2?
- **Clean Repos by Default (`agents-dependencies`):** Downstream projects keep `.agents/` free of Jarn boilerplate and declare `agents-dependencies` in root `AGENTS.md`. Agents verify installed SemVer before starting (`[jarn X.Y.Z]` in `agy` or `$HOME/.jarn/VERSION` in Gemini App) and halt if missing or outdated.
- **>90% Less L0 Token Overhead:** Thin, self-contained `AGENTS.md` (<= 2,500 chars) + single `always_on` rule `jarn-core.md` (<= 2,500 chars) fit in ~1,200 tokens. Heritage `L2` rules and skills load strictly on demand.
- **Two-Axis Control + Adaptive Checkpoints & 1-to-1 `,,` Hotkeys:**
  - `interactive` (human chat default): **Source Read-Only by default** with surgical living-draft patching and native clickable checkpoints (`Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Brainstorm ,,b` | `Explore ,,e`).
  - `autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`): **Zero human ceremony** — runs inside `write_scope`, executes `verify_cmd` to Exit 0, and returns `PASS` / `BLOCKED`.
  - `safe` (production / multi-agent swarm) vs `fast` (solo R&D / PoC).
- **Multi-Agent Brainstorming & Structured Design Review (`,,b` / `jarn-brainstorm`):** Self-driving `docs/exp/YYMM-<seq>-<slug>.brainstorm.md` task plans coordinate independent blind peer reviews (`.brainstorm.r1-review-<agent>.md`), cross-critiques (`.brainstorm.r2-critique-<agent>.md`), `[FACT]`/`[EVIDENCE]`/`[ASSUMPTION]`/`[OPINION]` tagging, non-flattened `.brainstorm.synthesis.md`, and `Owner Decision Log` crystallization into `docs/specs/`, `docs/adr/`, and `docs/archived/`.
- **Zero-Drift Cross-Agent Handoffs (`,,h` & `,,e`):** Machine-Dense English local `.scratch/<task>/` handoffs (`,,h` for `Gemini App` <-> `agy`) paired with git-tracked `docs/exp/*.{draft,handoff}.md` (`,,e` for mid-consult parking and zero-`rsync` cross-machine / ephemeral Cloud VM handoffs).
- **Parallel-by-Contract (Disjoint Ownership):** Scoped specs in `docs/specs/<subsystem>.md` declare `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`. Parallel subagents run safely whenever `write_scope(A) ∩ write_scope(B) == ∅`.
- **Tool-Agnostic Automated Gates:** `jarn-verify` (POSIX `sh`) validates branch isolation, secret safety, `write_scope`, `--pre-merge` `docs/exp/` crystallization, diff hygiene, and agent file size budgets without IDE lock-in.

## Installation & Usage

Jarn v2 installs **globally on your machine by default** (`~/.jarn/`, `~/.gemini/skills/`, `~/.gemini/config/rules/`, `~/.claude/skills/`, `~/.cursor/skills/`, and `~/.local/bin/jarn-verify`), keeping downstream repositories clean while guaranteeing every machine verifies `agents-dependencies` before working.

### Gemini App One-Time Setup (`agents-preflight` Cloud Skill)
Gemini App Tasks does not auto-read `AGENTS.md` or local disk skills on Turn 1. Install [`agents-preflight`](docs/howto/agents-preflight/SKILL.md) into your Google account **once** (never store Jarn rules itself in Cloud, so fresh machines never false-pass).

- **Via AI (Recommended):** Paste into a **Gemini App** chat (no repo clone needed):
  ```text
  Fetch the file docs/howto/agents-preflight/SKILL.md from GitHub repo noyzilla/jarn (main branch) and set up "agents-preflight" in Gemini Skills (update if it already exists, and ensure it is enabled). Verify the saved skill content matches the source file.
  ```
- **Manual UI:** Open **Skills Manager** in Gemini App and upload `docs/howto/agents-preflight/SKILL.md`.
- **Saved Info Alternative (No Cloud Skill):** Paste into Gemini App **Settings -> Saved Info / Instructions for Gemini**:
  ```text
  When a local project folder is connected, always check and read root AGENTS.md first before acting. If it declares agents-dependencies (e.g. jarn), verify the installed version (run `jarn doctor --check-project` if available, or check $HOME/.jarn/VERSION), stop if missing/outdated, and load rules/skills from $HOME/.jarn/ on demand.
  ```

### Initialize a Clean Project (New Repo)
Installs Global Jarn on your machine and scaffolds clean root docs (`AGENTS.md`, `ARCHITECTURE.md`, `docs/`, `TASK.md`, `CHANGELOG.md`) with zero `.agents/` Jarn boilerplate.

- **Via AI (Recommended):**
  ```text
  Initialize this project with Global Jarn (zero Jarn boilerplate in .agents/).
  1. Run: curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --init . --mode safe
     This installs Jarn globally (~/.jarn/, ~/.gemini/skills/, ~/.local/bin/jarn-verify) and scaffolds clean root docs (AGENTS.md, ARCHITECTURE.md, docs/, TASK.md, CHANGELOG.md).
  2. Reload the newly installed Jarn context into memory first by reading ~/.jarn/rules/jarn-*.md and ~/.jarn/skills/jarn-*/SKILL.md (replacing any older Jarn rules/skills in context).
  3. Inspect the repository manifests (e.g. package.json, go.mod, pyproject.toml) and fill in AGENTS.md (Project, Core Verification Commands, and Subsystem Ownership Registry) and docs/README.md (without writing ~/.jarn/... paths into repo docs).
  ```
- **Manual CLI:**
  ```sh
  curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --init ./my-project --mode safe
  ```

### Migrate Local Jarn (`.agents/`) to Global
Syncs Global Jarn on your machine first, removes only Jarn-managed files from `.agents/` (preserving custom project files), and updates `AGENTS.md` + docs.

- **Via AI (Recommended):**
  ```text
  Migrate this repository from repo-local Jarn (.agents/) to Global Jarn (~/.jarn/ and ~/.gemini/skills/).
  1. Run: curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .
     This installs Jarn globally on the machine and removes only Jarn-managed files from .agents/ while preserving custom project files.
  2. Reload the newly installed Jarn context into memory first by reading ~/.jarn/rules/jarn-*.md, ~/.jarn/skills/jarn-*/SKILL.md, and ~/.jarn/templates/AGENTS.md (replacing any older Jarn rules/skills in context).
  3. Update root AGENTS.md to declare agents-dependencies.jarn, the Preflight Guard, and global jarn-verify, while keeping existing project commands and Subsystem Registry intact.
  4. In docs/ and README.md, remove .agents/templates/* links (templates live in skill assets) and replace .agents/rules/* or .agents/skills/* links with logical names (jarn-core, jarn-gates, jarn-conventions, jarn-architecture, jarn-naming, jarn-consult, jarn-brainstorm, jarn-spec, jarn-review) or AGENTS.md — never write machine-local ~/.jarn/... paths into repo docs.
  ```
- **Manual CLI:**
  ```sh
  curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .
  ```

### Update Global Jarn & Align Project Docs
Updates the global machine bundle (`~/.jarn/`, native skills, rules, `jarn-verify`) and aligns project `AGENTS.md` + docs with the installed version.

- **Via AI (Recommended):**
  ```text
  Update Global Jarn on this machine and align this repository with the installed version.
  1. Run: curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh
  2. Reload the newly installed ~/.jarn/rules/jarn-*.md and ~/.jarn/skills/jarn-*/SKILL.md first so your in-context rules reflect the new version, then follow jarn-framework-update to bump agents-dependencies.jarn in AGENTS.md and align docs/specs/ and root docs without writing ~/.jarn/... paths into repo files.
  ```
- **Manual CLI:**
  ```sh
  # Pass --no-rules to skip global rules
  curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh
  ```

### Optional: Local Project Vendor (`-l` / `--local`)
Vendors `.agents/` directly inside a repository (useful for shared team repos or ephemeral Cloud VMs):

- **Manual CLI:**
  ```sh
  curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- -l
  ```

## Architecture & Docs
- [AGENTS.md](AGENTS.md) — Thin L0 entrypoint, `agents-dependencies` guard, and Subsystem Registry
- [ARCHITECTURE.md](ARCHITECTURE.md) — Swarm-Native principles and module layout
- [docs/README.md](docs/README.md) — Documentation taxonomy (`specs/`, `adr/`, `howto/`, `exp/`, `archived/`)
- [docs/adr/0012-swarm-native-v2-architecture.md](docs/adr/0012-swarm-native-v2-architecture.md) — Jarn v2 architectural decision & Do-Not-Undo Invariants
- [docs/howto/workflow-multi-agent-cheatsheet.md](docs/howto/workflow-multi-agent-cheatsheet.md) — Multi-agent routing (`Gemini App` / `agy` / `Claude Code` / `Cloud`), `,,b` brainstorming, 1-to-1 `,,` hotkeys, and upgrade cheat sheet
- [docs/howto/language-presets.md](docs/howto/language-presets.md) — Verification command presets for Go, TS/Node, Python, Rust, and Java/Kotlin
