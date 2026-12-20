# Jarn v2 — Swarm-Native AI Development Blueprint

Language-agnostic, tool-agnostic blueprint for **Orchestrator + Subagents / AI Swarm** workflows across **Gemini App (Tasks), Antigravity (`agy`), Codex, and Claude Code**.

## Why Jarn v2?
- **Clean Repos by Default (`agents-dependencies`):** Downstream projects keep `.agents/` free of Jarn boilerplate and declare `agents-dependencies` in root `AGENTS.md`. Agents verify installed SemVer before starting (`jarn doctor --check-project` / `[jarn X.Y.Z]` / `$HOME/.jarn/VERSION`) and halt if missing or outdated.
- **>90% Less L0 Token Overhead:** Thin, self-contained `AGENTS.md` (<= 2,500 chars) + single `always_on` rule `jarn-core.md` (<= 3,000 chars; combined L0 <= 5,000 chars) fit in ~1,200 tokens. Heritage `L2` rules (<= 6,000 chars), skills (<= 6,000 chars), and one-hop `references/*.md` (<= 8,000 chars) load strictly on demand.
- **Two-Axis Control + Adaptive Checkpoints & 1-to-1 `,,` Hotkeys:**
  - `interactive` (human chat default): **Source Read-Only by default** with surgical living-draft patching and native clickable checkpoints (`Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Brainstorm ,,b` | `Explore ,,e`).
  - `autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`): **Zero human ceremony** — runs inside `write_scope`, executes `verify_cmd` to Exit 0, and returns `PASS` / `BLOCKED`.
  - `safe` (production / multi-agent swarm) vs `fast` (solo R&D / PoC).
- **Multi-Agent Brainstorming & Structured Design Review (`,,b` / `jarn-brainstorm`):** Self-driving `docs/exp/YYMM-<seq>-<slug>.brainstorm.md` task plans coordinate independent blind peer reviews (`.brainstorm.r1-review-<agent>.md`), cross-critiques (`.brainstorm.r2-critique-<agent>.md`), `[FACT]`/`[EVIDENCE]`/`[ASSUMPTION]`/`[OPINION]` tagging, non-flattened `.brainstorm.synthesis.md`, and `Owner Decision Log` crystallization into `docs/specs/`, `docs/adr/`, and `docs/archived/`.
- **Zero-Drift Cross-Agent Handoffs (`,,h` & `,,e`):** Machine-Dense English cold-start `.scratch/<task>/` handoffs (`,,h` for `Gemini App` <-> `agy`) paired with git-tracked `docs/exp/*.{draft,handoff}.md` (`,,e` for mid-consult parking and cross-machine / ephemeral Cloud VM handoffs).
- **Parallel-by-Contract (Disjoint Ownership):** Scoped specs in `docs/specs/<subsystem>.md` declare `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`. Parallel subagents run safely whenever `write_scope(A) ∩ write_scope(B) == ∅`.
- **Single-Binary Go CLI (`jarn`, ADR-0013):** Zero-dependency static binary (`CGO_ENABLED=0`) bundles rules, skills, and templates via `//go:embed` and runs `doctor`, `sync`, `init`, `clean`, and `verify` deterministically across macOS, Linux/WSL2, and Windows.

## Installation

### 1. Install `jarn` CLI on Your Machine
Installs the prebuilt `jarn` binary to `~/.local/bin/jarn` and syncs the global bundle (`~/.jarn/`, native skill homes, rules, and `~/.local/bin/jarn-verify` shim).

- **macOS / Linux / WSL2:**
  ```sh
  # Pass --targets gemini,claude,cursor or --no-rules if needed
  curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh
  ```
- **Windows (Native):** Download `jarn-windows-amd64.exe` (or `arm64`) from GitHub Releases (`noyzilla/jarn`), place it on your `PATH` as `jarn.exe`, and run `jarn sync`.

### 2. Install `agents-preflight` into Gemini App (One-Time)
Gemini App Tasks does not auto-read `AGENTS.md` or local disk skills on Turn 1. Install [`agents-preflight`](docs/howto/agents-preflight/SKILL.md) into your Google account **once** (never store Jarn rules itself in Cloud, so fresh machines never false-pass).

- **Via AI (Recommended):** Paste into a **Gemini App** chat (no repo clone needed):
  ```text
  Fetch the file docs/howto/agents-preflight/SKILL.md from GitHub repo noyzilla/jarn (main branch) and set up "agents-preflight" in Gemini Skills (update if it already exists, and ensure it is enabled). Verify the saved skill content matches the source file.
  ```
- **Manual UI:** Open **Skills Manager** in Gemini App and upload `docs/howto/agents-preflight/SKILL.md`.
- **Saved Info Alternative (No Cloud Skill):** Paste into Gemini App **Settings -> Saved Info / Instructions for Gemini**:
  ```text
  Whenever a local project folder is connected (or right after connecting one), read root AGENTS.md first via view_file before editing or running tasks. If it declares agents-dependencies (e.g. jarn), verify $HOME/.jarn/VERSION via view_file, stop if missing/outdated, read $HOME/.jarn/rules/jarn-core.md immediately, and in safe mode switch off `main` to an isolated branch before any file edit.
  ```

## Usage (`jarn` CLI)

Once `jarn` is installed on your machine, use it directly on any project:

```sh
jarn update                          # Self-update jarn CLI from GitHub Releases + sync global bundle
jarn update --check                  # Check whether a newer jarn release is available
jarn init ./my-project --mode safe   # Seed clean root docs (zero .agents/ Jarn boilerplate)
jarn clean .                         # Remove vendored Jarn files from .agents/ (keep custom files)
jarn doctor --check-project          # Verify global install + AGENTS.md agents-dependencies
jarn verify --check-sizes            # Run branch, secret, hygiene, size, and purity gates
jarn sync                            # Re-sync global bundle, rules, and stamped skills
jarn version                         # Print installed CLI version
```

### Initialize a Clean Project (Via AI)
```text
Initialize this project with Global Jarn (zero Jarn boilerplate in .agents/).
- Run: jarn init . --mode safe
- Read ~/.jarn/rules/jarn-*.md and ~/.jarn/skills/jarn-*/SKILL.md so the installed Jarn context is loaded.
- Inspect the repository manifests (e.g. package.json, go.mod, pyproject.toml) and fill in AGENTS.md (Project, Core Verification Commands, and Subsystem Ownership Registry) and docs/README.md (without writing ~/.jarn/... paths into repo docs).
```

### Migrate Local Jarn (`.agents/`) to Global (Via AI)
```text
Migrate this repository from repo-local Jarn (.agents/) to Global Jarn.
- Run: jarn clean .
- Read ~/.jarn/rules/jarn-*.md, ~/.jarn/skills/jarn-*/SKILL.md, and ~/.jarn/templates/AGENTS.md.
- Update root AGENTS.md to declare agents-dependencies.jarn, the Preflight Guard, and `jarn verify`, while keeping existing project commands and Subsystem Registry intact.
- In docs/ and README.md, remove .agents/templates/* links and replace .agents/rules/* or .agents/skills/* links with logical names (jarn-core, jarn-gates, jarn-conventions, jarn-architecture, jarn-naming, jarn-consult, jarn-brainstorm, jarn-spec, jarn-review) or AGENTS.md — never write machine-local ~/.jarn/... paths into repo docs.
```

### Update `jarn` on an Installed Machine
Run `jarn update` directly from any terminal (works across macOS, Linux, WSL2, and Windows; verifies SHA-256 and syncs `~/.jarn/` + all tool homes in one step):
```sh
jarn update
```
Downstream projects read `$HOME/.jarn/` automatically and need no per-repo update unless you want to raise the minimum `agents-dependencies.jarn` floor in `AGENTS.md` (compare against `~/.jarn/templates/AGENTS.md` and run `jarn verify`).

## Architecture & Docs
- [AGENTS.md](AGENTS.md) — Thin L0 entrypoint, `agents-dependencies` guard, and Subsystem Registry
- [ARCHITECTURE.md](ARCHITECTURE.md) — Swarm-Native principles and module layout
- [docs/README.md](docs/README.md) — Documentation taxonomy (`specs/`, `adr/`, `howto/`, `exp/`, `archived/`)
- [docs/adr/0012-swarm-native-v2-architecture.md](docs/adr/0012-swarm-native-v2-architecture.md) — Jarn v2 architectural decision & Do-Not-Undo Invariants
- [docs/adr/0013-jarn-go-cli.md](docs/adr/0013-jarn-go-cli.md) — Single-binary Go CLI architectural decision
- [docs/specs/jarn-cli.md](docs/specs/jarn-cli.md) — `jarn` CLI specification
- [docs/howto/workflow-multi-agent-cheatsheet.md](docs/howto/workflow-multi-agent-cheatsheet.md) — Multi-agent routing (`Gemini App` / `agy` / `Codex` / `Claude Code`), `,,b` brainstorming, and 1-to-1 `,,` hotkeys
- [docs/howto/language-presets.md](docs/howto/language-presets.md) — Verification command presets for Go, TS/Node, Python, Rust, and Java/Kotlin
