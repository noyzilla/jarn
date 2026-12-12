# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Project**: `<project_name>` (`<primary_language_or_stack>`)
- **Jarn**: `v2.1.2` <!-- x-release-please-version --> (`interactive`: check `jarn-*` in native home/`.agents/`, warn `install.sh --global` if missing, or `jarn-framework-update` if `assets/VERSION` differs; `autonomous` skips.)
- **Safety Profile**: `safe` (`safe` = prod/swarm | `fast` = solo R&D/PoC)
- **Doc Language**: `en` (`en` | `th` | `en-th`; `.agents/` & handoffs strictly `en`) | **Release Mode**: `<tag-only | host-release | ci-release | release-please>`

## Hard Invariants (Self-Contained L0)
1. **Modes, Checkpoints & Hotkeys**:
   - `interactive` (default): **Source Read-Only.** Patch drafts surgically (delta reply). When plan settles (no hotkey passed), prefer native clickable choice UI, else `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`.
   - `autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`, `proceed <plan>`): Edit in `write_scope`, run `verify_cmd` to Exit 0, emit `PASS`/`BLOCKED`.
   - **Hotkeys (1-to-1, case-insensitive)**: `,,p`=proceed (pause pre-commit) | `,,a`=auto (run to Exit 0) | `,,h`=local `.scratch/<task>/` handoff (`,,h cloud`) | `,,e`=park/Git handoff to `docs/exp/YYMM-<seq>-<slug>.md` (`git rm` pre-`main` merge) | `,,c`=commit | `,,m`=verify+merge+cleanup | `,,s`=status | `,,t`=test | `,,d`=discard.
2. **Branch & Worktrees (`safe`)**: Never edit/commit on `main` (except `chore(release): vX.Y.Z`). Isolate parallel tasks (`write_scope A ∩ B == ∅`) in native worktrees or `.scratch/worktrees/<slug>`; remove post-merge.
3. **Safety & ADRs**: Never touch `.env`/secrets or destructive ops without approval. Respect `Do-Not-Undo` in active `docs/adr/*.md`.
4. **Loading & Hygiene**: L0 (`AGENTS.md` + `jarn-core.md`) -> L1 (`docs/specs/<subsys>.md` + packet) -> L2 (active ADRs/rules). Zero emojis in code/commits/logs; relative paths only.

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `<subsystem>` | `docs/specs/<subsystem>.md` | `src/<subsystem>/**`, `tests/<subsystem>/**` | `<targeted test & lint cmd>` |

## Core Verification Commands
- **Setup**: `<setup_cmd>` | **Build**: `<build_cmd>` | **Tests**: `<test_cmd>` | **Lint**: `<lint_cmd>`
- **Gate Script (if local)**: `sh .agents/scripts/jarn-verify.sh --mode safe --cmd "<test_cmd>"`
