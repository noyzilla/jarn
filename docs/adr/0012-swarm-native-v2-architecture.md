---
id: "adr-0012"
title: "Jarn v2 Swarm-Native Architecture"
status: active
tags: [architecture, swarm, multi-agent, v2, distribution]
synapses: ["AGENTS.md", "ARCHITECTURE.md", "docs/adr/0004-consult-phase.superseded.md", "docs/adr/0005-event-driven-handoff.superseded.md", "docs/adr/0007-two-tier-review-and-working-tree-loop.superseded.md", "docs/adr/0011-global-installation-architecture.rejected.md"]
---

# adr-0012: Jarn v2 Swarm-Native Architecture

- **Date**: 2026-12-10
- **Status**: Active

## Context & Problem Statement
Jarn v1 was designed for a single-agent interactive chat loop: 8 `always_on` rules (~54 KB / ~14,000+ tokens), mandatory human-gated ceremony (Inquiry shortcuts, per-subtask commit confirmations, serial execution by default), and Antigravity-specific hook tool names. In Orchestrator + Subagent / AI Swarm workflows across multiple AI tools (Antigravity, Gemini CLI, Claude Code, Cursor), this creates severe token bloat, blocks parallel subagents, and breaks tool portability.

## Decision
Upgrade Jarn to **v2 (Swarm-Native Blueprint)** with six core invariants:
1. **Layered Context Loading (L0/L1/L2):** Shrink `AGENTS.md` (<= 2,500 chars) and a single `always_on` rule `.agents/rules/jarn-core.md` (<= 2,500 chars) so L0 fits in ~1,200 tokens. Move all other rules and skills to on-demand loading in a machine-dense format.
2. **Two-Axis Control (`interactive`/`autonomous` x `safe`/`fast`):**
   - `interactive` (default for human chat): Read-Only by Default to prevent premature edits while the user thinks across multiple messages; requires an explicit execution directive before editing or dispatching subagents.
   - `autonomous` (subagents / background workers with a `Task Packet`): Zero human ceremony; writes strictly within `write_scope`, runs `verify_cmd` to Exit 0, and returns `PASS` or `BLOCKED`.
   - `safe` (production / multi-agent) vs `fast` (solo / R&D / PoC) profile declared in `AGENTS.md`.
3. **Scoped Subsystem Specs & Disjoint Ownership:** Each `docs/specs/<subsystem>.md` declares `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`. Parallel dispatch is allowed whenever `write_scope(A) ∩ write_scope(B) == ∅`.
4. **Automated Verification Gates:** Replace human ceremony checklists and IDE-specific hooks with `.agents/scripts/jarn-verify.sh` (POSIX sh, tool-agnostic) validating branch/mode, `write_scope`, diff hygiene, and agent file size budgets.
5. **Lightweight ADRs with Do-Not-Undo Invariants:** Keep zero-token status postfixes (`.superseded.md`, `.deprecated.md`, `.rejected.md`) and require an explicit `Do-Not-Undo Invariants` section so stateless subagents never refactor away settled decisions.
6. **Hybrid Distribution (Self-Contained Thin `AGENTS.md` + Native Tool-Home Skill Sync):** Keep L0 Hard Invariants self-contained in each repo's thin `AGENTS.md` (surviving sandboxes and CI), while `install.sh --global` syncs on-demand `jarn-*` skills directly into detected native tool homes (`~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) to eliminate cross-directory permission prompts and repo `.agents/` clutter. `install.sh --local` remains supported for team/CI repos.

## Do-Not-Undo Invariants
- **Never re-expand L0 above 5,000 chars total** (`AGENTS.md` + `jarn-core.md`). Adding verbose `always_on` rules pollutes every subagent context window; place detailed engineering, naming, and convention rules in `on_demand` L2 files (`<= 5,000` chars rules / `<= 5,500` chars skills).
- **Never grant child/Boost subagents direct Git write authority (`commit`, `checkout`, `merge`) or `.done.md` rename authority.** Child agents report `Executor Return Contract` upward to the Top-Level Orchestrator to prevent `.git/index.lock` collisions and uncommitted candidate pollution.
- **Never remove Read-Only by Default in `interactive` mode.** Users frequently send multi-message thoughts; premature edits destroy trust.
- **Never inject Jarn rules into global `~/.gemini/GEMINI.md` or `~/.claude/CLAUDE.md`.** Global sync must target native skill directories (and opt-in `--rules` in `~/.gemini/config/rules/`) so non-Jarn repos stay unaffected.
- **Never couple core verification scripts to IDE-specific tool names.** Keep `.agents/scripts/jarn-verify.sh` POSIX sh and git-native.

## Consequences
- **Positive:** >90% reduction in per-session L0 token overhead; safe parallel subagent execution; zero cross-folder permission prompts across Gemini/Antigravity, Claude Code, and Cursor; clean downstream repos.
- **Negative:** Upgrading from v1 requires migrating 8 legacy `.agents/rules/jarn-*.md` files and trimming `AGENTS.md` (handled via `install.sh` cleanup and Shadow Templates).
