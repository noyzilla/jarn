---
agents-dependencies:
  jarn: "^2.5.0"
---

# AGENTS.md (Jarn v2 — Swarm-Native)

- **Preflight Guard (`interactive`):** Require `agents-dependencies` at compatible SemVer before working; if missing/outdated, STOP and ask user to install/upgrade (`autonomous` skips).
- **Project**: `jarn` | **Profile**: `safe` (`safe`=prod/swarm | `fast`=R&D) | **Lang**: `en-th` | **Release**: `ci-release`

## Subsystem Registry
| Subsystem | Spec | `write_scope` | `verify_cmd` |
| --- | --- | --- | --- |
| `jarn-cli` | `docs/specs/jarn-cli.md` | `go.mod`, `embed.go`, `cmd/jarn/**`, `internal/**` | `go test ./... && go run ./cmd/jarn verify --check-sizes` |
| `agent-standards` | `docs/specs/agent-file-standards.md` | `.agents/{rules,skills,templates}/*`, `AGENTS.md` | `jarn verify --check-sizes` |
| `installer` | `docs/specs/installer-asset-distribution.md` | `install.sh`, `templates/**`, `.github/*` | `sh -n install.sh` |
| `task-memory` | `docs/specs/transient-task-memory.md` | `.agents/templates/scratch/*`, `TASK.md` | `git diff --check` |

## Verify & Skills
- **Gate**: `jarn verify --check-sizes --cmd "sh -n install.sh"`
- **Skills**: `jarn-{consult,brainstorm,spec,decisions,diagnostics,review,release,framework-update,summary}`
