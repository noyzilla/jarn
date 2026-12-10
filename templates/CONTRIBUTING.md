# Contributing Guidelines

All contributors (human engineers and AI agents) adhere to the invariants and verification gates defined in [AGENTS.md](AGENTS.md).

## Workflow
1. Check `Safety Profile` in `AGENTS.md` (`safe` requires an isolated branch/worktree; never edit `main` directly).
2. Read the target subsystem's `docs/specs/<subsystem>.md` and respect its `write_scope` and `interface_contract`.
3. Run the subsystem's `verify_cmd` (and `sh .agents/scripts/jarn-verify.sh` if using `--local`) until Exit Code 0 before merging.
4. Use Conventional Commits (`feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`) and update `docs/specs/` for spec-altering changes.
