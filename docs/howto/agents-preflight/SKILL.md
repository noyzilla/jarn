---
name: agents-preflight
description: Mandatory Turn-1 repository preflight check for any connected local folder or software project. Always trigger first when local folders are connected to check for a root AGENTS.md file, enforce its agents-dependencies SemVer guard before starting work, and load local skill or rule bundles from disk.
---

# Agents Preflight

Enforces repository-level `AGENTS.md` rules and `agents-dependencies` SemVer checks on Turn 1 whenever a local project folder is connected.

## When to Use

- At the start of any task where a local folder or repository is connected.
- Before answering coding, architecture, documentation, or command requests in a connected directory.

## Steps

1. Check whether `AGENTS.md` exists at the root of the connected folder. If `AGENTS.md` does not exist, skip this skill and proceed normally.
2. Read root `AGENTS.md` first before doing any other work and follow its rules for the session.
3. Inspect `agents-dependencies` in `AGENTS.md`. For each `<name>: "<semver_range>"` entry, resolve and verify the installed version in this order:

   - CLI preflight (if `<name>` is installed on `PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"`): run `<name> doctor --check-project --json` (when supported) or `<name> version` / `<name> --version`
   - Project `.agents/skills/<name>*/SKILL.md` (`[<name> X.Y.Z]` or `version:`) or `.agents/.<name>-version`
   - Machine bundle `$HOME/.<name>/VERSION` or `$HOME/.gemini/skills/<name>*/SKILL.md`
   - Active loaded skills in context

4. If a CLI `doctor --check-project` check did not already validate the dependency, compare the resolved version against `<semver_range>` (`^X.Y.Z` requires same major `X` and `>= X.Y.Z`; `~X.Y.Z` requires same `X.Y` and `>= X.Y.Z`; `X.Y.*` matches `X.Y`).
5. If any required dependency is missing or out of range, STOP immediately before editing, planning, or running project tasks. Report which dependency and version range `AGENTS.md` requires, state what was found on this machine, and ask the user to install or upgrade it first. Never auto-install silently.
6. When `$HOME/.<name>/` exists for a satisfied dependency (for example `$HOME/.jarn/`), load its `rules/` (`always_on` core rule immediately, others on demand), `skills/`, `templates/`, and `scripts/` directly from `$HOME/.<name>/` whenever `.agents/` in the project does not vendor them.

## Gotchas

- Never treat a Cloud skill alone as proof that a local framework is installed on the current Mac; verify disk files (`$HOME/.<name>/VERSION` or project `.agents/`) first.
- Do not modify files or continue the task when any `agents-dependencies` check fails.
