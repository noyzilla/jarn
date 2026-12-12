---
name: jarn-framework-update
description: "Adopt or upgrade Jarn v2 in a project (.agents/ local default or -g global), detect version drift against assets/VERSION, and migrate project docs via assets/MIGRATIONS.md."
---

# Skill: jarn-framework-update

## Use When
- Invoked by `install.sh` `[AI DIRECTIVE]`, user requests updating/adopting Jarn, or `interactive` preflight detects version drift between `AGENTS.md` (`- **Jarn**:`) and `assets/VERSION`.

## Procedure
1. **Check Versions First:**
   - Read `- **Jarn**:` in project `AGENTS.md` (`<project_ver>`, or `v1.x` if absent).
   - Read `assets/VERSION` inside this skill directory (`<installed_ver>`).
2. **Sync Engine (If User Requested Framework Pull Before Running `install.sh`):**
   - Confirm explicit directive. Require clean `git status` on a non-`main` branch in `safe` mode.
   - Default (Local `.agents/`): run `sh install.sh` (syncs `.agents/`, `jarn-verify.sh`, and `.agents/.jarn-templates/`).
   - Optional Global (`-g`): run `sh install.sh -g` (syncs native tool homes `~/.gemini`, `~/.claude`, `~/.cursor`).
   - Re-read `assets/VERSION` after sync.
3. **Plan Doc Migration (Brownfield Adoption or `<project_ver>` != `<installed_ver>`):**
   - Read `assets/MIGRATIONS.md` for every step from `<project_ver>` to `<installed_ver>`.
   - Diff `.agents/.jarn-templates/` (or `assets/templates/` in `-g` mode) against project `AGENTS.md`, `docs/specs/*.md`, and active `docs/adr/*.md`.
   - Present a concise **Migration Plan** listing exact files and structural changes via the Adaptive Checkpoint (`[,,p] Proceed | [,,a] Auto`).
4. **Apply Surgical Migration:**
   - Patch project docs surgically; strictly preserve project commands, `Safety Profile`, and Subsystem Registry.
   - Keep `AGENTS.md` <= 2,500 chars; stamp `- **Jarn**:` to `<installed_ver>`.
5. **Verify & Report:** Run `sh .agents/scripts/jarn-verify.sh --check-sizes` (or `git diff --check` in `-g`-only repos), then report migrated files and new version.
