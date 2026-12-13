# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Project**: `<project_name>` (`<primary_language_or_stack>`)
- **Jarn**: `v2.1.2` <!-- x-release-please-version --> (`interactive`: check `jarn-*` in `.agents/`/home; warn `sh install.sh` if missing, or `jarn-framework-update` on drift; `autonomous` skips.)
- **Safety Profile**: `safe` (`safe` = prod/swarm | `fast` = solo R&D/PoC)
- **Doc Language**: `en` (`en` | `th` | `en-th`; `.agents/` & handoffs strictly `en`) | **Release Mode**: `<tag-only | host-release | ci-release | release-please>`

## Hard Invariants (Self-Contained L0)
- **3-Phase (`interactive`):** Source Read-Only in `Phase 1` (Consult) -> finish `docs/specs/<subsys>.md` on non-`main` branch in `Phase 2` -> pause at `Phase 3` with clickable choice UI (`Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Explore ,,e`).
- **Backbone & Brakes:** Never pivot merely for user pushback; challenge flawed premises/YAGNI with facts. Fall back to Read-Only if directive lacks scope; warn before switching branches over dirty work.
- **`autonomous` & Chain-of-Command (`,,a`, `Task Packet`, `/goal`, `/swarm`):** Edit ONLY in `write_scope`, run `verify_cmd` to Exit 0, emit `PASS`/`BLOCKED`. Boost scouts stay Read-Only (`.scratch/<task>/tmp/<id>/`); workers never run Git writes or rename `.done.md`; only Orchestrator commits/merges/marks `.done.md`.
- **Hotkeys (1:1):** `,,p`=proceed | `,,a`=auto | `,,h`=`.scratch/<task>/` (`,,h cloud`) | `,,e`=`docs/exp/YYMM-<seq>-<slug>.md` (`git rm` pre-`main`) | `,,c`=commit | `,,m`=verify+merge+cleanup | `,,s`=status | `,,t`=test | `,,d`=discard.
- **Branch & Safety (`safe`):** Never edit/commit `main` (except `chore(release): vX.Y.Z`). Isolate parallel work (`write_scope A∩B==∅`) in worktrees / `.scratch/worktrees/<slug>`; remove post-merge. No `.env`/keys; honor `Do-Not-Undo` in active ADRs. Zero emojis; relative paths.
- **Loading:** L0 (`AGENTS.md`+`jarn-core.md`) -> L1 (`docs/specs/*`+packet) -> L2 (ADRs/`jarn-{naming,conventions,architecture,gates}`).

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| :--- | :--- | :--- | :--- |
| `<subsystem>` | `docs/specs/<subsystem>.md` | `src/<subsystem>/**`, `tests/<subsystem>/**` | `<targeted test & lint cmd>` |

## Core Verification Commands
- **Setup**: `<setup_cmd>` | **Build**: `<build_cmd>` | **Tests**: `<test_cmd>` | **Lint**: `<lint_cmd>`
- **Gate Script**: `sh .agents/scripts/jarn-verify.sh --mode safe --cmd "<test_cmd>"`
