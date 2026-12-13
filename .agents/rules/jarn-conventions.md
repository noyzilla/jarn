---
trigger: on_demand
description: "Semantic numbering invariant, stable references, project-relative paths, Diataxis communication, payload preservation, and Git/worktree conventions."
---

# Jarn v2 Conventions & Communication Hygiene

## Semantic Numbering vs. Positional Order Invariant
- **Numbers Used Only for Sequence Are Prohibited:** Never use `1.`, `2.`, `3.`, `### 1.`, or sequential code comments (`// 1. Validate`, `// 2. Load`) merely to show reading or execution order. Use unnumbered bullets (`-`) and descriptive headings so inserting or reordering steps never forces renumbering diff noise.
- **Semantic Numbers Permitted:** Use numbers ONLY when they carry domain identity: `Phase 1..3`, `GATE 1..3`, `L0..L2`, `Tier 1..2`, `P1`, `Retry 1`, protocol/SemVer versions (`v2.1.2`, `OAuth 2.0`), and document IDs (`adr-0012`, `exp-2612-1`).
- **Code Comments:** Explain *why* an invariant or constraint exists, never narrate obvious syntax.

## Stable References & Path Portability
- **Avoid Positional Coupling:** Never write `"Step 3"`, `"the section above"`, `"previous item"`, or hardcoded counts (`"the five directories"`). Reference exact section titles, symbols, or Markdown links.
- **Project-Relative Paths Invariant:** All internal references (`src/auth.go`, `docs/specs/auth.md`) MUST use project-relative paths; never leak host-absolute paths (`/Users/...`, `/home/...`, `file://`).
- **Host Filesystem Exception:** Absolute or user-home paths (`/etc/hosts`, `~/.gemini/config/`, `/tmp`) are allowed ONLY when documenting OS runtime environments or global tool homes.

## Knowledge Preservation & Communication Standards
- **Non-Subtractive & Payload Preservation:** Compress prose filler only; NEVER drop technical specifics, ports, edge cases, negations (`not`/`never`), flags, error traces, or architectural rationales when editing docs.
- **Strict Word Economy:** Use short everyday verbs (`use`, `run`, `help`), exact codebase symbols, and zero filler prose.
- **Diataxis Mode Isolation:** Keep each document in one pure mode: **How-to** (action steps), **Reference** (fact-only specs/contracts), **Explanation** (ADRs/trade-offs), or **Tutorial** (guided onboarding).
- **Visual Hygiene & Language Policy:** Zero emojis in source code, commits, logs, `.agents/`, and `.scratch/`. Human chat may use preferred language (`en`/`th`/`en-th` per `AGENTS.md`), while `.agents/`, `.scratch/<task>/`, and `docs/exp/` handoffs MUST be Machine-Dense English (`en`).

## Git, Commits & Parallel Worktrees
- **Conventional Commits:** `<type>(<scope>): <imperative lowercase subject>` (no trailing period). Types: `feat`, `fix`, `feat!`/`BREAKING CHANGE:`, `refactor`, `perf`, `test`, `docs`, `chore`.
- **Orchestrator-Only Autonomous Commits:** In `autonomous` mode (`,,a`), ONLY the Top-Level Orchestrator commits verified changes; child/Boost subagents never run `git commit`, `checkout`, `merge`, `stash`, or `reset`. Amend/squash fixup noise on feature branches before merge (`,,m`).
- **Sandbox-Safe Worktrees:** Prefer tool-native worktree isolation (`/swarm` or subagent worktree); otherwise isolate via `git worktree add .scratch/worktrees/<slug> -b <type>/<slug>` and remove via `git worktree remove` after `,,m`.
