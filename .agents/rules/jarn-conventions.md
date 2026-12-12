---
trigger: on_demand
description: "Git commits, naming, zero-token status postfixes, and machine-dense style hygiene."
---

# Jarn v2 Conventions

## Git & Commits
- **Format:** `<type>(<scope>): <imperative lowercase subject>` (no trailing period).
- **Types:** `feat:` (minor), `fix:` (patch), `feat!:`/`BREAKING CHANGE:` (major), `refactor:`, `perf:`, `test:`, `docs:`, `chore:`.
- **Granularity:** Atomic logical commits; amend/squash fixup noise on local feature branches before merge.
- **Autonomous Commits:** In `autonomous` mode (`,,a`), agents commit verified changes on their assigned branch/worktree without waiting for human commit prompts.
- **Parallel Worktrees (Sandbox-Safe):** Never run `git checkout` or concurrent `git commit` in a shared working directory. Prefer tool-native worktree/isolation if available (`/swarm` or subagent worktree); otherwise isolate inside `.scratch/worktrees/<slug>`:
  - Create: `git worktree add .scratch/worktrees/<slug> -b <type>/<slug>`
  - Cleanup after merge (`,,m`): `git worktree remove .scratch/worktrees/<slug>`

## Naming & Slugs
- **Slugs:** `kebab-case` path notation `[domain]-[subtopic]-[detail]` (e.g., `auth-oauth-google.md`).
- **Config Keys:** `[NOUN]_[MODIFIER]_[UNIT]` (e.g., `TIMEOUT_MAX_MS`), matching `.env` prefix parity (`DATABASE_POOL_SIZE` -> `CONFIG.DATABASE.POOL_SIZE`).
- **Code Identifiers:** Align with `CONTEXT.md` canonical terms; use intent-based names and boolean prefixes (`is_`, `has_`, `can_`, `should_`).

## Zero-Token Status Postfixes
Filter by filename before reading content:
- Active: `<name>.md` (no postfix)
- ADRs (`docs/adr/XXXX-<slug>`): `.superseded.md`, `.deprecated.md`, `.rejected.md`
- Scratch packets (`.scratch/<task>/packets/`): `.done.md`, `.blocked.md`, `.deferred.md`, `.dropped.md`

## Style & Documentation Hygiene
- **Zero Emojis:** Prohibited in source code, commit subjects, logs, `.agents/`, and `.scratch/` files.
- **Paths:** Always use project-relative paths (`src/auth.go`, `docs/specs/auth.md`); never host-absolute paths.
- **Machine-Dense AI Artifacts:** `.agents/`, `.scratch/<task>/` (`plan.md`, `packets/*.md`), `docs/exp/` cross-machine handoffs, and trigger prompts MUST be English-only (`en`), imperative bullets/tables, zero filler prose — cutting subword token overhead and preventing code-symbol drift.
- **Language Policy:** Human interactive chat may use any preferred language; root/user docs follow `AGENTS.md` (`en`, `th`, or `en-th`). `.agents/`, `.scratch/<task>/`, and `docs/exp/` handoffs are strictly `en`.
- **Non-Subtractive:** Preserve existing technical specifics, ports, edge cases, and rationale when editing docs.
