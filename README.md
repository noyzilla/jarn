# Jarn v2 — Swarm-Native AI Development Blueprint

Language-agnostic, tool-agnostic blueprint for **Orchestrator + Subagents / AI Swarm** workflows across **Antigravity, Gemini CLI, Claude Code, and Cursor**.

## Why Jarn v2?
- **>90% Less L0 Token Overhead:** Thin, self-contained `AGENTS.md` (<= 2,500 chars) + single `always_on` rule `.agents/rules/jarn-core.md` (<= 2,500 chars) fit in ~1,200 tokens. All other rules and skills load strictly on demand in a machine-dense format.
- **Two-Axis Control (`interactive`/`autonomous` x `safe`/`fast`):**
  - `interactive` (human chat default): **Read-Only by default** — prevents AI from prematurely editing code while you think across multiple messages.
  - `autonomous` (subagents / background workers): **Zero human ceremony** — runs strictly inside `write_scope`, executes `verify_cmd` until Exit 0, and returns a structured `PASS` / `BLOCKED` report.
  - `safe` (production / multi-agent swarm) vs `fast` (solo R&D / PoC).
- **Parallel-by-Contract (Disjoint Ownership):** Scoped specs in `docs/specs/<subsystem>.md` declare `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`. Parallel subagents run safely whenever `write_scope(A) ∩ write_scope(B) == ∅`.
- **Lightweight ADRs (`docs/adr/`):** Zero-token status postfixes (`.superseded.md`, `.deprecated.md`, `.rejected.md`) plus explicit **Do-Not-Undo Invariants** preventing stateless subagents from regressing settled decisions.
- **Tool-Agnostic Automated Gates:** `.agents/scripts/jarn-verify.sh` (POSIX sh) validates branch isolation, secret safety, `write_scope`, diff hygiene, and agent file size budgets without IDE lock-in.

## Installation (`install.sh`)

Run `install.sh` from a cloned checkout or release package of `noyzilla/jarn`:

### 1. Global Skill Sync + Clean Repo (Personal / Multi-Tool Machines)
Syncs on-demand `jarn-*` skills directly into detected native AI tool homes (`~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) with zero cross-folder permission prompts and without modifying your global `GEMINI.md` / `CLAUDE.md`:

```sh
# Sync skills globally across detected AI tools
sh install.sh --global

# Sync globally AND seed a thin self-contained AGENTS.md into a project (no .agents/ clutter)
sh install.sh --global --init ./my-project --mode safe --shims
```

### 2. Local Repo Sync (Shared Team Repos & CI/CD)
Vendors `.agents/` (rules, skills, `jarn-verify.sh`, templates) + Shadow Templates (`.agents/.jarn-templates/`) with Zero-Conflict Seeding (never overwrites existing `AGENTS.md` or root docs):

```sh
# Local sync into current repo (or pass a target directory)
sh install.sh --local --mode safe

# Optional flags:
#   --mode safe|fast                Set initial Safety Profile in newly seeded AGENTS.md
#   --shims                         Create opt-in CLAUDE.md, GEMINI.md, .cursor/rules/jarn.mdc pointers (skips existing)
#   --targets gemini,claude,cursor  Override auto-detected native tool homes in --global mode
#   --gh                            Use GitHub CLI for private repositories
#   --from-local <path>             Install from a local jarn checkout (offline / testing)
```

## Architecture & Docs
- [AGENTS.md](AGENTS.md) — Thin L0 entrypoint and Subsystem Ownership Registry
- [ARCHITECTURE.md](ARCHITECTURE.md) — Swarm-Native principles and module layout
- [docs/README.md](docs/README.md) — Documentation taxonomy (`specs/`, `adr/`, `howto/`, `exp/`)
- [docs/adr/0012-swarm-native-v2-architecture.md](docs/adr/0012-swarm-native-v2-architecture.md) — Jarn v2 architectural decision & Do-Not-Undo Invariants
- [docs/howto/language-presets.md](docs/howto/language-presets.md) — Verification command presets for Go, TS/Node, Python, Rust, and Java/Kotlin
