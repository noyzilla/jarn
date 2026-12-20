---
name: agents-preflight
description: Mandatory repository preflight guard for any local software project or connected folder. Always load first whenever local folders are connected, right when calling find_folders or connect_folders, or before viewing, editing, or running commands in any local project directory to read root AGENTS.md, verify agents-dependencies SemVer, load $HOME/.jarn/rules/jarn-core.md, and enforce branch isolation off main before any file edit.
---

# Agents Preflight

Enforces repository-level `AGENTS.md` governance, `agents-dependencies` SemVer validation, core rule loading, and branch isolation before any work begins in a local project folder.

## When to Use

- At the start of any turn where one or more local project folders are already connected.
- Immediately when discovering or connecting a local folder mid-conversation (`find_folders`, `connect_folders`).
- Before calling `write_to_file`, `replace_file_content`, `multi_replace_file_content`, or `run_command` in any repository.

## Steps

1. Check whether `AGENTS.md` exists at the root of the target connected folder. If `AGENTS.md` does not exist, skip this skill and proceed normally.
2. Read root `AGENTS.md` first via `view_file` before doing other project work and follow its declared rules, safety profile, and verification commands for the session.
3. Inspect `agents-dependencies` in `AGENTS.md`. For each `<name>: "<semver_range>"` entry (for example `jarn: "^2.5.0"`), resolve the installed version in this order:

   - Direct disk read (fastest and immune to macOS sandbox `$PATH` limits): read `$HOME/.<name>/VERSION` via `view_file`, or check project `.agents/.<name>-version` / `.agents/skills/<name>*/SKILL.md`
   - Host CLI preflight (when running shell verification): run `saphan <name> doctor --check-project --json` (when `saphan` is active) or `<name> doctor --check-project --json` with `PATH="/opt/homebrew/bin:/usr/local/bin:$HOME/.local/bin:$PATH"`
   - Active loaded skills in context (`[<name> X.Y.Z]` stamp)

4. Compare the resolved version against `<semver_range>` (`^X.Y.Z` requires same major `X` and `>= X.Y.Z`; `~X.Y.Z` requires same `X.Y` and `>= X.Y.Z`; `X.Y.*` matches `X.Y`).
5. If any required dependency is missing or out of range, STOP immediately before planning, editing files, or running project tasks. Report which dependency and SemVer range `AGENTS.md` requires, state what was found on disk, and ask the user to install or upgrade it first (for example `jarn update`). Never auto-install silently.
6. When `$HOME/.<name>/` exists for a satisfied dependency (for example `$HOME/.jarn/`) and `.agents/` in the project does not vendor the framework locally, immediately read `$HOME/.<name>/rules/<name>-core.md` (for example `$HOME/.jarn/rules/jarn-core.md`) via `view_file` in the same discovery turn, and read on-demand rules, skills, and templates from `$HOME/.<name>/` when triggered.
7. Enforce Read-Only consultation and branch isolation before modifying any file:

   - In `interactive` human chat, keep source code Read-Only until the user supplies an explicit execution directive (such as `,,p` or `,,a`), except surgical updates to a living plan or `docs/exp/` draft.
   - Before calling `write_to_file`, `replace_file_content`, or `multi_replace_file_content` in any repository with `safe` profile (`Profile: safe` or `Safety: safe`, the default unless `fast` is explicitly declared), check the active Git branch (`saphan git branch --show-current` or `git branch --show-current`). If on `main`, create and switch to an isolated branch (`feat/<slug>`, `fix/<slug>`, `chore/<slug>`, or `exp/<slug>`) BEFORE writing any file (except `chore(release): vX.Y.Z`).

## Gotchas

- Never treat a Cloud skill alone as proof that a local framework is installed on the host Mac; always verify `$HOME/.<name>/VERSION` or project `.agents/` on disk.
- Inside Gemini App macOS sandboxes, `run_command` sets `$HOME` to `/Users/<user>/.gemini/users/<slot>` where `~/.local/bin` may be absent, whereas `$HOME/.jarn/` is mirrored directly inside that sandbox `$HOME` and readable via `view_file`. Prefer `view_file` on `$HOME/.jarn/` and `saphan jarn ...` for host CLI checks.
- Never modify files on `main` first intending to create a branch afterward; switch off `main` before the first file edit so `main` stays clean.
