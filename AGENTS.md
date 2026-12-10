# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Project**: `jarn` (Swarm-Native AI Blueprint)
- **Safety Profile**: `safe` (`safe` = production/swarm | `fast` = solo R&D/PoC)
- **Doc Language**: `en-th` (`.agents/` strictly `en`)
- **Release Mode**: `ci-release`

## Hard Invariants (Self-Contained L0)
1. **Two Execution Modes**:
   - `interactive` (human chat default): **Source code Read-Only by default.** Never edit code or dispatch on partial thoughts; wait for explicit directive. When app/IDE supports it, iterate plans via surgical patches on a living draft and reply with chat deltas only.
   - `autonomous` (spawned with `Task Packet` or explicit background directive): Zero human ceremony. Edit strictly inside `write_scope`, run `verify_cmd` to Exit 0, return `PASS` or `BLOCKED`.
2. **Branch & Scope (`safe`)**: Never edit/commit directly on `main` (except `chore(release): vX.Y.Z`). Parallel subagents require disjoint `write_scope` (`A ∩ B == ∅`).
3. **Safety & ADRs**: Never touch `.env`/secrets or run destructive ops without approval. Respect `Do-Not-Undo Invariants` in active (unsuffixed) `docs/adr/*.md`.
4. **Layered Loading**: L0 (`AGENTS.md` + `jarn-core.md`) -> L1 (`docs/specs/<subsystem>.md` + `task-packet.md`) -> L2 (active ADRs / on-demand rules).
5. **Hygiene**: Zero emojis in code/commits/logs. Project-relative paths only.

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `agent-standards` | [docs/specs/agent-file-standards.md](docs/specs/agent-file-standards.md) | `.agents/rules/*`, `.agents/skills/*`, `AGENTS.md`, `templates/AGENTS.md` | `sh .agents/scripts/jarn-verify.sh --check-sizes` |
| `installer` | [docs/specs/installer-asset-distribution.md](docs/specs/installer-asset-distribution.md) | `install.sh`, `.agents/scripts/*`, `templates/**` | `sh -n install.sh .agents/scripts/jarn-verify.sh` |
| `task-memory` | [docs/specs/transient-task-memory.md](docs/specs/transient-task-memory.md) | `.agents/templates/scratch/*`, `TASK.md` | `git diff --check` |

## Verification & On-Demand Assets
- **Full Gate**: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
- **On-Demand Rules**: `.agents/rules/jarn-gates.md`, `jarn-conventions.md`, `jarn-architecture.md`
- **Skills**: `jarn-spec`, `jarn-review`, `jarn-decisions`, `jarn-diagnostics`, `jarn-release`, `jarn-framework-update`, `jarn-consult`, `jarn-summary`
