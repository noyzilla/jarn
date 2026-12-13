---
name: jarn-framework-update
description: "Adopt or upgrade Jarn v2 in a project (.agents/ local default or -g global), safely migrating v1.x/older v2 docs, specs, ADRs, shims, and in-flight scratch tasks via assets/MIGRATIONS.md."
---

# Skill: jarn-framework-update

## Use When
- Invoked after `install.sh` (`[AI NEXT STEP]`), user requests adopting/updating Jarn, or `interactive` preflight detects version drift between `AGENTS.md` (`- **Jarn**:`) and `assets/VERSION`.

## Procedure
- **Branch Isolation First (`safe` Mode Trap Guard):**
  - Check `git branch --show-current`. If on `main` (even when `install.sh` already modified `.agents/`), immediately propose/run `git checkout -b chore/jarn-v2-upgrade` so synced `.agents/` files move onto an isolated branch before running `jarn-verify.sh`.
- **Sync Engine (Only If `install.sh` Was Not Just Run):**
  - Default (Local `.agents/`): `sh install.sh` (purges legacy v1 rules/hooks, syncs `.agents/`, `jarn-verify.sh`, and `.agents/.jarn-templates/`).
  - Optional Global (`-g`): `sh install.sh -g` (syncs native skill homes + `~/.local/bin/jarn-verify`, plus `--rules` if desired).
- **Audit Versions & Legacy v1 Surface:**
  - Compare `- **Jarn**:` in `AGENTS.md` (`v1.x` if absent) against `assets/VERSION` (`<installed_ver>`).
  - Inspect `AGENTS.md`, `REVIEW.md`, `DESIGN.md`, `CONTRIBUTING.md`, `ARCHITECTURE.md`, `TASK.md`, `docs/README.md`, `docs/specs/*.md`, active `docs/adr/*.md`, IDE shims (`CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.cursor/rules/*`), and `.scratch/*/issues/`.
- **Draft Surgical Migration Plan & Pause at Checkpoint (`,,p` | `,,a`):**
  Read `assets/MIGRATIONS.md` from `<project_ver>` to `<installed_ver>` and diff against `.agents/.jarn-templates/` (or `assets/templates/` in `-g` mode):
  - **`AGENTS.md` (<= 2,500 chars):** Preserve all project `Active Commands` (`Setup/Build/Tests/Lint/Dev`), `Safety Profile`, `Doc Language`, and `Release Mode`. **Synthesize** `Subsystem Ownership Registry` (`Subsystem | Spec | write_scope | verify_cmd`) from existing `docs/specs/*.md` and source directories. Replace legacy `\p`/`\c` shortcuts with 1-to-1 `,,` hotkeys & Adaptive Checkpoints; stamp `- **Jarn**: \`<installed_ver>\``.
  - **`REVIEW.md` & `DESIGN.md` (Non-Subtractive Cleanup):** If uncustomized v1 boilerplate, schedule `git rm`. If customized, migrate project-specific review checks into `docs/specs/<subsystem>.md` (or `AGENTS.md`) before `git rm REVIEW.md`, and keep or move active UI tokens to `docs/design/` so zero domain rules are lost.
  - **Root Docs & IDE Shims:** Repair dead links to deleted v1 files (`jarn-governance.md`, `jarn-lifecycle.md`, `jarn-quality.md`, `REVIEW.md`, `issues/`) in `CONTRIBUTING.md`, `ARCHITECTURE.md`, `TASK.md`, `docs/README.md`, and purge stale `\p`/`\c` instructions from `CLAUDE.md`, `GEMINI.md`, or `.cursorrules`.
  - **`docs/specs/*.md` & Active `docs/adr/*.md`:** Add `## Ownership Matrix (Swarm Contract)` (`write_scope`, `read_only`, `interface_contract`, `verify_cmd`) to specs and `## Do-Not-Undo Invariants` to active ADRs.
  - **In-Flight Scratch Tasks:** If `.scratch/<task>/issues/` contains active `.md` tasks, rename `issues/` -> `packets/` and align `plan.md` wave paths so in-flight work remains visible.
- **Apply & Verify:** Execute the approved plan surgically, run `sh .agents/scripts/jarn-verify.sh --check-sizes` (or `jarn-verify --mode safe` / `git diff --check` in `-g` repos) to Exit `0`, and report migrated files.
