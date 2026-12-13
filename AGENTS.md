---
agents-dependencies:
  jarn: "^2.3.0"
---

# AGENTS.md (Jarn v2 — Swarm-Native)

- **Preflight Guard (`interactive`):** Require `agents-dependencies` at compatible SemVer before working; if missing/outdated, STOP and ask user to install/upgrade (`autonomous` skips).
- **Project**: `jarn` | **Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D) | **Lang**: `en-th` | **Release**: `ci-release`
- **Core Rules:** Follow global `jarn-core` invariants (3-phase `,,p`/`,,a`/`,,h`/`,,e`, `,,` hotkeys, `safe` branch/worktree isolation, `L0->L1->L2` loading).

## Subsystem Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| --- | --- | --- | --- |
| `agent-standards` | `docs/specs/agent-file-standards.md` | `.agents/{rules,skills,templates}/*`, `AGENTS.md` | `sh .agents/scripts/jarn-verify.sh --check-sizes` |
| `installer` | `docs/specs/installer-asset-distribution.md` | `install.sh`, `.agents/scripts/*`, `templates/**`, `.github/*` | `sh -n install.sh .agents/scripts/jarn-verify.sh` |
| `task-memory` | `docs/specs/transient-task-memory.md` | `.agents/templates/scratch/*`, `TASK.md` | `git diff --check` |

## Verify & Skills
- **Gate**: `sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"`
- **Skills**: `jarn-{consult,spec,decisions,diagnostics,review,release,framework-update,summary}`
