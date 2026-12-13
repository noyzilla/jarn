---
agents-dependencies:
  jarn: "^2.3.1"
---

# AGENTS.md (Jarn v2 — Swarm-Native Entrypoint)

- **Preflight Guard (`interactive`):** Require all `agents-dependencies` installed at compatible SemVer before working; if any skill is missing or outdated, STOP and ask the user to install or upgrade it first (`autonomous` skips).
- **Project**: `<project_name>` (`<primary_language_or_stack>`) | **Safety Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D)
- **Doc Language**: `en` (`en` | `th` | `en-th`; `.agents/` & handoffs strictly `en`) | **Release Mode**: `<tag-only | host-release | ci-release>`
- **Core Rules:** Follow global `jarn-core` invariants (3-phase `,,p`/`,,a`/`,,h`/`,,e`, `,,` hotkeys, `safe` branch/worktree isolation, `L0->L1->L2` loading).

## Subsystem Ownership Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| --- | --- | --- | --- |
| `<subsystem>` | `docs/specs/<subsystem>.md` | `src/<subsystem>/**`, `tests/<subsystem>/**` | `<targeted test & lint cmd>` |

## Core Verification Commands
- **Setup**: `<setup_cmd>` | **Build**: `<build_cmd>` | **Tests**: `<test_cmd>` | **Lint**: `<lint_cmd>`
- **Gate Script**: `jarn-verify --mode safe --cmd "<test_cmd>"` (or `sh "$HOME/.jarn/scripts/jarn-verify.sh"`)
