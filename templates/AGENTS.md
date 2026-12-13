---
agents-dependencies:
  jarn: "^2.1.2" # x-release-please-version
---

# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Preflight Guard (`interactive`):** Require all `agents-dependencies` installed at compatible SemVer before working; if any skill is missing or outdated, STOP and ask the user to install or upgrade it first (`autonomous` skips).
- **Project**: `<project_name>` (`<primary_language_or_stack>`) | **Safety Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D)
- **Doc Language**: `en` (`en` | `th` | `en-th`; `.agents/` & handoffs strictly `en`) | **Release Mode**: `<tag-only | host-release | ci-release | release-please>`

## Hard Invariants (Self-Contained L0)
- **3-Phase (`interactive`):** Consult Read-Only (`Phase 1`) -> `docs/specs/<subsys>.md` off `main` (`Phase 2`) -> pause at `Phase 3` (`Proceed ,,p` | `Auto ,,a` | `Handoff ,,h` | `Explore ,,e`).
- **Backbone & Brakes:** Never pivot for pushback; challenge flawed premises/YAGNI with facts. Fall back to Read-Only if scope unclear; warn before switching branches over dirty work.
- **`autonomous` & Chain-of-Command (`,,a`, `Task Packet`, `/goal`, `/swarm`):** Edit ONLY in `write_scope`, verify Exit 0, emit `PASS`/`BLOCKED`. Scouts stay Read-Only (`.scratch/<task>/tmp/<id>/`); workers never run Git writes/mark `.done.md`; only Orchestrator commits/merges.
- **Hotkeys (1:1):** `,,p`=proceed | `,,a`=auto | `,,h`=`.scratch/<task>/` (`,,h cloud`) | `,,e`=`docs/exp/YYMM-<seq>-<slug>.md` (`git rm` or `docs/archived/` pre-`main`) | `,,c`=commit | `,,m`=verify+merge+cleanup | `,,s`=status | `,,t`=test | `,,d`=discard.
- **Branch & Safety (`safe`):** Never edit/commit `main` (`chore(release)` only). Isolate parallel (`A∩B==∅`) in worktrees/`.scratch/worktrees/<slug>`. No `.env`/keys/force-push/DB-drop/bulk-rm; honor `Do-Not-Undo` ADRs. Zero emojis; relative paths.
- **Loading:** L0 (`AGENTS.md`+`jarn-core.md`) -> L1 (`docs/specs/*`+packet) -> L2 (ADRs/`jarn-{naming,conventions,architecture,gates}`).

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| --- | --- | --- | --- |
| `<subsystem>` | `docs/specs/<subsystem>.md` | `src/<subsystem>/**`, `tests/<subsystem>/**` | `<targeted test & lint cmd>` |

## Core Verification Commands
- **Setup**: `<setup_cmd>` | **Build**: `<build_cmd>` | **Tests**: `<test_cmd>` | **Lint**: `<lint_cmd>`
- **Gate Script**: `jarn-verify --mode safe --cmd "<test_cmd>"` (or `sh "$HOME/.jarn/scripts/jarn-verify.sh"`)
