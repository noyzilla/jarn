# Contributing Guidelines (Jarn v2)

All contributors (human engineers and AI agents) follow the same automated verification and ownership standards.

## Core Standards
- **Invariants & Modes**: See [AGENTS.md](AGENTS.md) and [.agents/rules/jarn-core.md](.agents/rules/jarn-core.md).
- **Automated Gates**: See [.agents/rules/jarn-gates.md](.agents/rules/jarn-gates.md).
- **Git & Style Conventions**: See [.agents/rules/jarn-conventions.md](.agents/rules/jarn-conventions.md).
- **Architecture & Ownership**: See [.agents/rules/jarn-architecture.md](.agents/rules/jarn-architecture.md).

## Workflow
1. Branch from `main` (`feat/<slug>`, `fix/<slug>`, `docs/<slug>`, `chore/<slug>`). Never edit `main` directly in `safe` mode.
2. Keep edits within the subsystem `write_scope` declared in `docs/specs/<subsystem>.md`.
3. Update `templates/` in lockstep whenever changing project-level generic templates so Jarn-specific metadata never leaks downstream.
4. Run the full verification gate before opening a PR:
   ```sh
   sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"
   ```
