---
name: jarn-release
description: "Run SemVer release pipeline: pre-condition audit, empty-tag handling, no-silent-downgrade mode resolution, TASK.md pruning, and release-please interop."
---

# Skill: jarn-release

## Triggers
- **`release` (inform & confirm):** Assess workspace state, compute SemVer bump, print execution plan (including resolved Release Mode), and wait for explicit approval.
- **`release --auto` / explicit finalization directive:** Execute full pipeline autonomously; halt immediately on any gate or CLI/mode failure.

## Procedure
- **Resolve Release Mode First (Never Silently Downgrade to `tag-only`):**
  - Read `Release Mode` in `AGENTS.md` (`release-please`, `tag-only`, `host-release`, `ci-release`).
  - If `release-please`: Do NOT manually edit `CHANGELOG.md`, commit `chore(release):`, or push manual tags on `main`. Run `jarn-review` (must PASS), merge/push feature branch to `main`, and let Release Please open/update the Release PR (`Release-As: x.y.z` in commit body only when forcing a version).
  - If missing or still a placeholder: infer from remote host and `.github/workflows/*release*` / `.gitlab-ci.yml`. In confirm mode, show inferred mode for approval; in `--auto` mode, **HALT if ambiguous**. Never silently fall back to `tag-only` when `gh`/`glab`/`tea` is missing or unauthenticated.
- **Pre-Condition Resolution (Manual/CI Modes):**
  - Resolve uncommitted branch work only if intended; if not on `main`, run `jarn-review` (must PASS) and merge to `main`.
  - Verify clean `main`, configured remote (`git remote -v`), and non-chore commits since last release.
- **SemVer Calculation & First-Release Empty Tag Handling (`safe`-mode `main` exception):**
  - Run `git tag --sort=-v:refname | head -n 1`. If a tag exists, inspect `git log <last_tag>..HEAD --oneline`; if no prior tag exists (initial release), inspect `git log --oneline` across repository history.
  - `BREAKING CHANGE:` / `feat!:` -> MAJOR; `feat:` -> MINOR; else PATCH.
  - Prepend `## [vX.Y.Z] - YYYY-MM-DD` to `CHANGELOG.md` (filtering out internal chore noise irrelevant to users) and **clear all items under `Completed Milestones` in root `TASK.md`** so `TASK.md` never grows unbounded.
  - Commit on `main`: `chore(release): vX.Y.Z`.
- **Tag, Publish & Verify:**
  - `git tag -a vX.Y.Z -m "Release vX.Y.Z" && git push origin main vX.Y.Z`
  - `tag-only`: verify `git ls-remote --tags origin vX.Y.Z`.
  - `host-release`: publish via host CLI (`gh`/`glab`/`tea`) using notes in `.scratch/tmp/release-notes.md` (halt if CLI fails; never downgrade to `tag-only`).
  - `ci-release`: wait for CI pipeline (do not manually create duplicate release) and verify via `gh release view vX.Y.Z` / `glab release view vX.Y.Z`.
- **Report:** Version, tag/PR, resolved release mode (declared vs inferred), and verification proof.
