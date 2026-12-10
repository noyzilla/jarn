# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Project**: `<project_name>` (`<primary_language_or_stack>`)
- **Safety Profile**: `safe` (`safe` = production/swarm | `fast` = solo R&D/PoC)
- **Doc Language**: `en` (`en` | `th` | `en-th`; `.agents/` strictly `en`)
- **Release Mode**: `<tag-only | host-release | ci-release>`

## Hard Invariants (Self-Contained L0)
1. **Two Execution Modes**:
   - `interactive` (human chat default): **Source code Read-Only by default.** Never edit code or dispatch on partial thoughts; wait for explicit directive. When app/IDE supports it, iterate plans via surgical patches on a living draft and reply with chat deltas only.
   - `autonomous` (spawned with `Task Packet` or explicit background directive): Zero human ceremony. Edit strictly inside `write_scope`, run `verify_cmd` to Exit 0, return `PASS` or `BLOCKED`.
2. **Branch & Scope (`safe`)**: Never edit/commit directly on `main` (except `chore(release): vX.Y.Z`). Parallel subagents require disjoint `write_scope` (`A ∩ B == ∅`).
3. **Safety & ADRs**: Never touch `.env`/secrets or run destructive git/DB ops without approval. Respect `Do-Not-Undo Invariants` in active (unsuffixed) `docs/adr/*.md`.
4. **Layered Loading**: Read only L0 (`AGENTS.md` + `.agents/rules/jarn-core.md` if present) -> L1 (`docs/specs/<subsystem>.md` + `task-packet.md`) -> L2 (active ADRs / on-demand rules).
5. **Hygiene**: Zero emojis in code/commits/logs. Project-relative paths only.

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `<subsystem>` | `docs/specs/<subsystem>.md` | `src/<subsystem>/**`, `tests/<subsystem>/**` | `<targeted test & lint cmd>` |

## Core Verification Commands
- **Setup**: `<setup_cmd>`
- **Unit / Contract Tests**: `<test_cmd>`
- **Lint / Vet**: `<lint_cmd>`
- **Build**: `<build_cmd>`
- **Gate Script (if local)**: `sh .agents/scripts/jarn-verify.sh --mode safe --cmd "<test_cmd>"`

<!-- Optional: See docs/howto/language-presets.md for stack command presets. -->
<!-- Optional skills/CLI: synced globally in native tool homes (~/.gemini/skills, ~/.claude/skills, ~/.cursor/skills) or locally in .agents/. -->
