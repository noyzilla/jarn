---
name: jarn-framework-update
description: "Adopt or upgrade Jarn v2 in a project (.agents/ local default or -g global), with dirty-tree guard, rule re-ingestion, headless context guard, and MIGRATIONS.md."
---

# Skill: jarn-framework-update

## Use When
- Invoked after `install.sh` (`[AI NEXT STEP]`), user requests adopting/updating Jarn, or `interactive` preflight detects version drift between `AGENTS.md` (`agents-dependencies.jarn` or legacy `- **Jarn**:`) and `assets/VERSION` / `$HOME/.jarn/VERSION`.

## Procedure
- **Pre-Update Dirty Tree & Branch Isolation Guard (`safe` Mode):**
  - Run `git status --porcelain` before running `install.sh`: if unrelated feature edits are dirty in the working tree, STOP and ask the user to commit, stash, or park them first so framework updates never tangle with in-flight feature code.
  - Check `git branch --show-current`. If on `main` (including right after `install.sh` synced `.agents/`), immediately propose/run `git checkout -b chore/jarn-v2-upgrade` so framework changes sit on an isolated branch before running `jarn-verify.sh`.
- **Sync Engine (Only If `install.sh` Was Not Just Run):**
  - Default (Global Machine Sync): `sh install.sh` (syncs `[jarn X.Y.Z]`-stamped skills, `~/.gemini/config/rules/`, `$HOME/.jarn/` + sandbox mirrors, and `~/.local/bin/jarn-verify`). Add `--clean <dir>` to strip vendored Jarn files from a local project while preserving custom `.agents/` files.
  - Optional Local (`.agents/`): `sh install.sh -l` (purges legacy v1 rules/hooks, syncs `.agents/`, `jarn-verify.sh`, `.agents/.jarn-templates/`, and missing `.editorconfig`/`.gitignore`).
- **Re-Ingest Updated Rules & Skills First (Mental Model Realignment):**
  - Before proposing edits to project root docs, re-read all newly synced `.agents/rules/jarn-*.md` and `.agents/skills/jarn-*/SKILL.md` (or `$HOME/.jarn/rules/jarn-*.md` and `$HOME/.jarn/skills/jarn-*/SKILL.md` in `-g` mode) plus `assets/MIGRATIONS.md` (`<project_ver>` -> `<installed_ver>`) so Shadow Merge uses the newly installed rules and skills rather than stale in-context memory.
- **Draft Context-Aware Surgical Migration Plan & Pause at Checkpoint (`,,p` | `,,a`):**
  Compare preserved project docs against `.agents/.jarn-templates/` (or `assets/templates/` in `-g` mode):
  - **`AGENTS.md` (`<= 2,500` chars):** Preserve all project `Active Commands` (`Setup/Build/Tests/Lint/Dev`), `Safety Profile`, `Doc Language`, and `Release Mode`. **Synthesize** `Subsystem Ownership Registry` from `docs/specs/*.md` and source folders; declare `agents-dependencies: { jarn: "^<installed_ver>" }` + 1-line `Preflight Guard` + 1-line `Core Rules` reference to global `jarn-core` (do NOT duplicate `jarn-core.md` hotkeys/invariants inside `AGENTS.md`).
  - **Headless / CLI / Backend Context Guard & Non-Subtractive `REVIEW.md` / `DESIGN.md` Cleanup:** Determine project topology first. If the project is a CLI, library, or headless backend (no graphical UI), NEVER inject web/UI design tokens or Browser Visual Verification rules. Migrate any custom domain checks from `REVIEW.md` into `docs/specs/<subsystem>.md` before `git rm REVIEW.md`, and move real UI tokens (if a frontend exists) into `docs/design/` before removing legacy root `DESIGN.md`.
  - **Root Docs, `CONTEXT.md`, `TASK.md` & IDE Shims:** Repair dead links to retired v1 files (`jarn-governance.md`, `jarn-lifecycle.md`, `jarn-quality.md`, `REVIEW.md`, `issues/`) in `CONTRIBUTING.md`, `ARCHITECTURE.md`, `TASK.md`, `docs/README.md`, and purge stale `\p`/`\c` instructions from `CLAUDE.md`, `GEMINI.md`, or `.cursorrules`. In `-g` Global mode, NEVER write `~/.jarn/...` or `$HOME/.jarn/...` paths into repo docs — remove `.agents/templates/*` links (templates live in skill `assets/`) and replace `.agents/rules/*` or `.agents/skills/*` links with logical names (`jarn-core`, `jarn-gates`, `jarn-conventions`, `jarn-architecture`, `jarn-naming`, `jarn-spec`, `jarn-review`) or `AGENTS.md`.
  - **`docs/specs/*.md`, Active `docs/adr/*.md` & In-Flight `.scratch/`:** Add `Ownership Matrix` (`write_scope`, `read_only`, `Inbound Callers`, `Outbound Dependencies`, `interface_contract`, `verify_cmd`) to specs, add `Do-Not-Undo Invariants` to active ADRs, and rename active `.scratch/<task>/issues/` -> `packets/`.
- **Apply & Verify:** Execute the approved plan surgically, run `sh .agents/scripts/jarn-verify.sh --check-sizes` (or `jarn-verify --mode safe` in `-g` repos) to Exit `0`, and report migrated files.
