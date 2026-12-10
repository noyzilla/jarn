---
name: jarn-framework-update
description: "Update Jarn v2 globally (native tool homes) or locally (.agents/), detect version drift against assets/VERSION, and migrate project docs via assets/MIGRATIONS.md."
---

# Skill: jarn-framework-update

## Use When
- User requests updating Jarn or `interactive` preflight detects version drift between `AGENTS.md` (`- **Jarn**:`) and this skill's `assets/VERSION`.

## Procedure
1. **Check Versions First:**
   - Read `- **Jarn**:` in project `AGENTS.md` (`<project_ver>`, or `v1.x` if absent).
   - Read `assets/VERSION` inside this skill directory (`<installed_ver>`).
2. **Sync Engine (If User Requested Framework Pull):**
   - Confirm explicit directive. For `--local`, require clean `git status` on a non-`main` branch.
   - Run `install.sh --global` (syncs native tool homes + refreshes `assets/`) or `install.sh --local` (syncs `.agents/` + Shadow Templates).
   - Re-read `assets/VERSION` after sync.
3. **Plan Doc Migration (If `<project_ver>` != `<installed_ver>`):**
   - Read `assets/MIGRATIONS.md` for every step from `<project_ver>` to `<installed_ver>`.
   - Diff `assets/templates/` (or `.agents/.jarn-templates/` in local mode) against project `AGENTS.md`, `docs/specs/*.md`, and `docs/adr/*.md`.
   - Present a concise **Migration Plan** listing exact files and structural changes. Wait for explicit approval in `interactive` mode.
4. **Apply Surgical Migration:**
   - Patch project docs surgically; strictly preserve project commands, `Safety Profile`, and Subsystem Registry.
   - Keep `AGENTS.md` <= 2,500 chars; update `- **Jarn**:` to `<installed_ver>`.
5. **Verify & Report:** Run `sh .agents/scripts/jarn-verify.sh --check-sizes` (if present) or `git diff --check`, then report migrated files and new version.
