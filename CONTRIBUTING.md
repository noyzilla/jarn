# Contributing Guidelines (Jarn v2)

All contributors (human engineers and AI agents) follow the same automated verification, accountability, and ownership standards.

## Accountability & No AI Slop
- **Full Ownership**: Submitters are 100% responsible for understanding and empirically verifying every line of code, script, test, and documentation in a change.
- **No Incomplete AI Slop**: Speculative scaffolding, unrequested CLI flags/shims, unconnected dead helpers, or unverified edits are rejected (`No Spec, No Code`).

## Core Standards
- **Invariants & Modes**: See [AGENTS.md](AGENTS.md) and [.agents/rules/jarn-core.md](.agents/rules/jarn-core.md).
- **Naming & Taxonomy**: See [.agents/rules/jarn-naming.md](.agents/rules/jarn-naming.md).
- **Numbering, Git & Style Conventions**: See [.agents/rules/jarn-conventions.md](.agents/rules/jarn-conventions.md).
- **Architecture & Ownership**: See [.agents/rules/jarn-architecture.md](.agents/rules/jarn-architecture.md).
- **Automated Gates & Chain-of-Command**: See [.agents/rules/jarn-gates.md](.agents/rules/jarn-gates.md).

## Workflow
- Branch from `main` (`feat/<slug>`, `fix/<slug>`, `docs/<slug>`, `chore/<slug>`). Never edit `main` directly in `safe` mode.
- Update the governing `docs/specs/<subsystem>.md` first for spec-altering changes and keep edits within declared `write_scope`.
- Update `templates/` in lockstep whenever changing generic project templates so Jarn-specific metadata never leaks downstream.
- Run the full verification gate before merging or opening a PR:
  ```sh
  sh .agents/scripts/jarn-verify.sh --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh .agents/scripts/build-gemini-skill.sh"
  ```
