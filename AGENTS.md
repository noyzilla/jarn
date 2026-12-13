# AGENTS.md (Jarn v2 — Swarm-Native)

- **Project**: `jarn` | **Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D) | **Lang**: `en-th` | **Release**: `release-please`
- **Jarn**: `v2.1.2` <!-- x-release-please-version --> (`interactive`: check `.agents/`/home; warn `sh install.sh` or `jarn-framework-update` on drift; `autonomous` skips.)

## Hard Invariants (L0)
- **3-Phase (`interactive`):** Consult Read-Only (`Phase 1`) -> `docs/specs/<subsys>.md` off `main` (`Phase 2`) -> pause at `Phase 3` (`,,p` | `,,a` | `,,h` | `,,e`).
- **Backbone & Brakes:** Never pivot for pushback; challenge flawed premises/YAGNI with facts. Fall back to Read-Only if scope unclear; warn before switching branches over dirty work.
- **`autonomous` & Chain-of-Command (`,,a`, `Task Packet`, `/goal`, `/swarm`):** Edit ONLY in `write_scope`, verify Exit 0, emit `PASS`/`BLOCKED`. Scouts stay Read-Only (`.scratch/<task>/tmp/<id>/`); workers never run Git writes/mark `.done.md`; only Orchestrator commits/merges.
- **Hotkeys (1:1):** `,,p`=proceed | `,,a`=auto | `,,h`=`.scratch/<task>/` (`,,h cloud`) | `,,e`=`docs/exp/YYMM-<seq>-<slug>.md` (`git rm`/`archived/` pre-`main`) | `,,c`=commit | `,,m`=verify+merge | `,,s`=status | `,,t`=test | `,,d`=discard.
- **Safe Branches & Safety:** Never edit/commit `main` (`chore(release)` only). Isolate parallel (`A∩B==∅`) in worktrees/`.scratch/worktrees/<slug>`. No `.env`/keys/force-push/DB-drop/bulk-rm; honor `Do-Not-Undo` ADRs. Zero emojis; relative paths.
- **Loading:** L0 (`AGENTS.md`+`jarn-core`) -> L1 (`docs/specs/*`+packet) -> L2 (ADRs/`jarn-{naming,conventions,architecture,gates}`).

## Subsystem Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `agent-standards` | `docs/specs/agent-file-standards.md` | `.agents/{rules,skills,templates}/*`, `AGENTS.md` | `sh .agents/scripts/jarn-verify.sh --check-sizes` |
| `installer` | `docs/specs/installer-asset-distribution.md` | `install.sh`, `.agents/scripts/*`, `templates/**`, `.github/*` | `sh -n install.sh .agents/scripts/jarn-verify.sh` |
| `task-memory` | `docs/specs/transient-task-memory.md` | `.agents/templates/scratch/*`, `TASK.md` | `git diff --check` |

## Verify & Assets
- **Gate**: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
- **Rules**: `jarn-{naming,conventions,architecture,gates}` | **Skills**: `jarn-{consult,spec,decisions,diagnostics,review,release,framework-update,summary}`
