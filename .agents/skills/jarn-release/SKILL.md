---
name: jarn-release
description: "Run SemVer release pipeline: pre-condition audit, auto-merge, empty-tag handling, no-silent-downgrade mode resolution, TASK.md pruning, tag, and push."
---

# Skill: jarn-release

## Triggers
- **`release` / `release --auto`:** Execute the full merge, release, and push pipeline autonomously; halt immediately on any gate, verification, or CLI/mode failure.

## Procedure
- **Resolve Release Mode First (Never Silently Downgrade to `tag-only`):**
  - Read `Release` / `Release Mode` in `AGENTS.md` (`ci-release`, `host-release`, `tag-only`, or `release-please`).
  - If missing or still a placeholder: infer from remote host and `.github/workflows/*release*` / `.gitlab-ci.yml`; **HALT if ambiguous**. Never silently fall back to `tag-only` when `gh`/`glab`/`tea` is missing or unauthenticated.
- **Pre-Condition Resolution & Auto-Merge:**
  - If uncommitted changes exist or current branch is not `main`: run `jarn-review` (must PASS), commit any staged/intended branch work, merge the feature branch into `main` (prefer `--no-ff` or fast-forward per repo state), and delete the merged local feature branch.
  - Verify clean `main`, configured remote (`git remote -v`), and non-chore commits since last release.
  - If `Release Mode` is explicitly `release-please`: do NOT manually edit `CHANGELOG.md` or push manual tags on `main`; push `main` and let Release Please open/merge the Release PR.
- **SemVer Calculation & First-Release Empty Tag Handling (`safe`-mode `main` exception):**
  - Run `git tag --sort=-v:refname | head -n 1`. If a tag exists, inspect `git log <last_tag>..HEAD --oneline`; if no prior tag exists (initial release), inspect `git log --oneline` across repository history.
  - `BREAKING CHANGE:` / `feat!:` -> MAJOR; `feat:` -> MINOR; else PATCH.
  - Prepend `## [X.Y.Z] - YYYY-MM-DD` (matching existing `CHANGELOG.md` heading format) to `CHANGELOG.md` (filtering out internal chore noise irrelevant to users).
  - If `AGENTS.md` or `templates/AGENTS.md` declares `agents-dependencies.jarn` in this repo, bump it to `"^X.Y.Z"`.
  - Clear all items under `Completed Milestones` in root `TASK.md` so `TASK.md` never grows unbounded.
  - Commit on `main`: `chore(release): vX.Y.Z`.
- **Tag, Push & Verify:**
  - Create annotated tag and push both `main` and tag: `git tag -a vX.Y.Z -m "Release vX.Y.Z" && git push origin main vX.Y.Z`.
  - `tag-only`: verify `git ls-remote --tags origin vX.Y.Z`.
  - `host-release`: publish via host CLI (`gh`/`glab`/`tea`) using notes extracted to `.scratch/tmp/release-notes.md` (halt if CLI fails; never downgrade to `tag-only`).
  - `ci-release`: wait for/verify CI release pipeline (do not manually create duplicate release) and confirm via `gh release view vX.Y.Z` / `glab release view vX.Y.Z` (or `gh run list --workflow=release.yml --limit 1`).
- **Report:** Version, tag/commit, resolved release mode (declared vs inferred), and verification proof.
