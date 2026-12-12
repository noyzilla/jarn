# AGENTS.md (Jarn v2 — Swarm-Native)

- **Project**: `jarn` | **Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D) | **Lang**: `en-th` | **Release**: `release-please`
- **Jarn**: `v2.1.2` <!-- x-release-please-version --> (`interactive`: check `jarn-*` in `.agents/`/home; warn `sh install.sh` if missing or `jarn-framework-update` on drift; `autonomous` skips.)

## Hard Invariants (L0)
1. **Modes, Checkpoints & Hotkeys**:
   - `interactive`: **Source Read-Only.** Patch drafts surgically (delta reply). On settled plan (no hotkey), use native choice UI, else `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`.
   - `autonomous` (`,,a`, `Task Packet`, `/goal`, `/swarm`, `proceed <plan>`): Edit in `write_scope`, run `verify_cmd` to Exit 0, emit `PASS`/`BLOCKED`.
   - **Hotkeys (1:1, case-insensitive)**: `,,p`=proceed (pause pre-commit) | `,,a`=auto (Exit 0) | `,,h`=`.scratch/<task>/` handoff (`,,h cloud`) | `,,e`=Git handoff/park `docs/exp/YYMM-<seq>-<slug>.md` (`git rm` pre-`main`) | `,,c`=commit | `,,m`=verify+merge | `,,s`=status | `,,t`=test | `,,d`=discard.
2. **Branches (`safe`)**: Never edit/commit `main` (except `chore(release)`). Isolate parallel work (`write_scope A ∩ B == ∅`) in native worktrees or `.scratch/worktrees/<slug>`; remove post-merge.
3. **Safety & ADRs**: No `.env`/secrets or unapproved destructive ops. Respect `Do-Not-Undo` in active `docs/adr/*.md`.
4. **Loading & Hygiene**: L0 (`AGENTS.md`+`jarn-core`) -> L1 (`docs/specs/*`+packet) -> L2 (ADRs/rules). Zero emojis in code/commits/logs; relative paths.

## Subsystem Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `agent-standards` | `docs/specs/agent-file-standards.md` | `.agents/rules/*`, `.agents/skills/*`, `AGENTS.md`, `templates/AGENTS.md` | `sh .agents/scripts/jarn-verify.sh --check-sizes` |
| `installer` | `docs/specs/installer-asset-distribution.md` | `install.sh`, `.agents/scripts/*`, `templates/**` | `sh -n install.sh .agents/scripts/jarn-verify.sh` |
| `task-memory` | `docs/specs/transient-task-memory.md` | `.agents/templates/scratch/*`, `TASK.md` | `git diff --check` |

## Verify & Assets
- **Gate**: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
- **Rules**: `jarn-gates`, `jarn-conventions`, `jarn-architecture` | **Skills**: `jarn-{spec,review,decisions,diagnostics,release,framework-update,consult,summary}`
