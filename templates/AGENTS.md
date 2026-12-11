# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Project**: `<project_name>` (`<primary_language_or_stack>`)
- **Jarn**: `v2.1.2` <!-- x-release-please-version --> (`interactive` only: verify `jarn-*` skills exist in native home or `.agents/`; warn to run `install.sh --global` if missing, or suggest `jarn-framework-update` if `assets/VERSION` differs. `autonomous` subagents skip this check.)
- **Safety Profile**: `safe` (`safe` = production/swarm | `fast` = solo R&D/PoC)
- **Doc Language**: `en` (`en` | `th` | `en-th`; `.agents/` strictly `en`) | **Release Mode**: `<tag-only | host-release | ci-release | release-please>`

## Hard Invariants (Self-Contained L0)
1. **Execution Modes**:
   - `interactive` (human chat): **Source Read-Only by default.** Wait for explicit directive before editing code or dispatching. When app/IDE supports patching/inline plan view, surgically patch a living draft and reply with chat delta only.
   - `autonomous` (`Task Packet`, background, or IDE run commands like `/goal`, `/swarm`): Zero ceremony. Edit inside `write_scope`, run `verify_cmd` to Exit 0, return `PASS` or `BLOCKED`.
2. **Branch & Worktrees (`safe`)**: Never edit/commit directly on `main` (except `chore(release): vX.Y.Z`). For concurrent tasks or parallel subagents (`write_scope A ∩ B == ∅`), use tool-native worktree/isolation if available, otherwise `.scratch/worktrees/<slug>` (`git worktree add`); remove after merge.
3. **Safety & ADRs**: Never touch `.env`/secrets or run destructive ops without approval. Respect `Do-Not-Undo Invariants` in active (unsuffixed) `docs/adr/*.md`.
4. **Layered Loading**: L0 (`AGENTS.md` + `jarn-core.md`) -> L1 (`docs/specs/<subsystem>.md` + `task-packet.md`) -> L2 (active ADRs / on-demand rules).
5. **Hygiene**: Zero emojis in code/commits/logs. Project-relative paths only.

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `<subsystem>` | `docs/specs/<subsystem>.md` | `src/<subsystem>/**`, `tests/<subsystem>/**` | `<targeted test & lint cmd>` |

## Core Verification Commands
- **Setup**: `<setup_cmd>` | **Build**: `<build_cmd>`
- **Unit / Contract Tests**: `<test_cmd>` | **Lint / Vet**: `<lint_cmd>`
- **Gate Script (if local)**: `sh .agents/scripts/jarn-verify.sh --mode safe --cmd "<test_cmd>"`

<!-- Optional: See docs/howto/language-presets.md for stack presets. -->
