# Contributing Guidelines

All contributors (human engineers and AI agents) adhere to the invariants and automated verification gates defined in [AGENTS.md](AGENTS.md).

## Accountability & No AI Slop
- **Full Ownership**: Every contributor is 100% accountable for understanding and verifying every line of code, test, and documentation submitted.
- **No Incomplete AI Slop**: Submissions containing speculative scaffolding, unconnected dead helpers, unverified code, or blind repetitive fix loops are rejected.

## Workflow
- Check `Safety Profile` in `AGENTS.md` (`safe` requires an isolated branch or worktree; never edit `main` directly).
- Read the target subsystem's `docs/specs/<subsystem>.md` and respect its `write_scope`, `Inbound Callers`, and `interface_contract`.
- Run the subsystem's `verify_cmd` (and `sh .agents/scripts/jarn-verify.sh` or `jarn-verify`) until Exit Code `0` before merging.
- Use Conventional Commits (`feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`), update `docs/specs/` in lockstep for spec-altering changes, and write a 4-part root-cause logbook for `fix:` commits.
