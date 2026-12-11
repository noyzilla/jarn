# AGENTS.md (Jarn v2 — Swarm-Native)

- **Project**: `jarn` | **Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D) | **Lang**: `en-th` | **Release**: `release-please`
- **Jarn**: `v2.1.2` <!-- x-release-please-version --> (`interactive`: check `jarn-*` in native home/`.agents/`, warn `install.sh --global` if missing, or `jarn-framework-update` if `assets/VERSION` differs; `autonomous` skips.)

## Hard Invariants (L0)
1. **Execution Modes**:
   - `interactive` (human chat): **Source Read-Only by default.** Wait for explicit directive before editing/dispatching. If IDE supports patching/inline plan view, patch a living draft and reply with chat delta only.
   - `autonomous` (`Task Packet`, background, `/goal`, `/swarm`): Zero ceremony. Edit inside `write_scope`, run `verify_cmd` to Exit 0, return `PASS`/`BLOCKED`.
2. **Branch & Worktrees (`safe`)**: Never edit/commit on `main` (except `chore(release)`). For concurrent tasks/subagents (`write_scope A ∩ B == ∅`), prefer tool-native worktree/isolation, else `.scratch/worktrees/<slug>`; remove after merge.
3. **Safety & ADRs**: Never touch `.env`/secrets or destructive ops without approval. Respect `Do-Not-Undo` in active `docs/adr/*.md`.
4. **Layered Loading**: L0 (`AGENTS.md` + `jarn-core.md`) -> L1 (`docs/specs/<subsystem>.md` + `task-packet.md`) -> L2 (active ADRs / on-demand rules).
5. **Hygiene**: Zero emojis in code/commits/logs. Project-relative paths only.

## Subsystem Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `agent-standards` | [agent-file-standards.md](docs/specs/agent-file-standards.md) | `.agents/rules/*`, `.agents/skills/*`, `AGENTS.md`, `templates/AGENTS.md` | `sh .agents/scripts/jarn-verify.sh --check-sizes` |
| `installer` | [installer-asset-distribution.md](docs/specs/installer-asset-distribution.md) | `install.sh`, `.agents/scripts/*`, `templates/**` | `sh -n install.sh .agents/scripts/jarn-verify.sh` |
| `task-memory` | [transient-task-memory.md](docs/specs/transient-task-memory.md) | `.agents/templates/scratch/*`, `TASK.md` | `git diff --check` |

## Verify & Assets
- **Full Gate**: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
- **Rules**: `jarn-gates.md`, `jarn-conventions.md`, `jarn-architecture.md` (`.agents/rules/`)
- **Skills**: `jarn-spec`, `jarn-review`, `jarn-decisions`, `jarn-diagnostics`, `jarn-release`, `jarn-framework-update`, `jarn-consult`, `jarn-summary`
