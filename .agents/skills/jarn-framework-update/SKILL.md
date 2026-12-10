---
name: jarn-framework-update
description: "Update Jarn v2 globally (native tool homes) or locally (.agents/) and run Shadow Merge on project files."
---

# Skill: jarn-framework-update

## Use When
- User requests updating Jarn framework rules, skills, or templates.

## Procedure
1. **Safety Check:** Confirm explicit user directive. For `--local` updates, verify clean `git status` on a non-`main` branch.
2. **Run Installer:** Execute the Jarn unified installer (`install.sh`, download command in `README.md`):
   - Global mode (`--global`): syncs `jarn-*` skills/templates into detected native tool homes (`~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`).
   - Local mode (`--local`): syncs `.agents/` and `.agents/.jarn-templates/` into the repo.
3. **Reload Core:** Read updated `.agents/rules/jarn-core.md` (or global copy) to align invariants.
4. **Shadow Merge:**
   - Compare `.agents/.jarn-templates/` against root project files (`AGENTS.md`, `ARCHITECTURE.md`, `docs/README.md`).
   - Merge structural updates while preserving project commands, `Safety Profile`, and Subsystem Ownership Map.
   - Keep `AGENTS.md` <= 2,500 chars; never copy full rule text into `AGENTS.md`.
5. **Verify & Report:** Run `sh .agents/scripts/jarn-verify.sh --check-sizes` (if local) and report updated files and breaking changes.
