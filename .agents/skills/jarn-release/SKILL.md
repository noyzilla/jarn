---
name: jarn-release
description: "Run SemVer release pipeline: pre-condition audit, CHANGELOG drafting, annotated tag, and host/CI/release-please verification."
---

# Skill: jarn-release

## Triggers
- **`release` (confirm):** Assess state, compute SemVer bump, print execution plan, wait for approval.
- **`release --auto` / explicit finalization directive:** Execute full pipeline autonomously; halt on any gate failure.

## Procedure
1. **Check Release Mode in `AGENTS.md`:**
   - **`release-please`:** Do NOT manually edit `CHANGELOG.md`, commit `chore(release):`, or create tags on `main`. Run `jarn-review` (must PASS), merge/push feature branch to `main` (prefer squash-merge with Conventional Commit title), and let Release Please open/update the Release PR. Merging the Release PR tags and publishes automatically. (To force a version, push a commit with `Release-As: x.y.z` in body.)
   - **Manual/CI modes (`tag-only`, `host-release`, `ci-release`):** Continue below.
2. **Pre-Conditions:**
   - Commit pending branch work if intended; if not on `main`, run `jarn-review` (PASS) and merge to `main`.
   - Verify clean `main`, remote configured, and `git log <last_tag>..HEAD --oneline` has non-chore commits.
3. **SemVer & Prepare on `main` (`safe`-mode `main` exception):**
   - `git tag --sort=-v:refname | head -n 1` -> `<last_tag>`.
   - `BREAKING CHANGE:` / `feat!:` -> MAJOR; `feat:` -> MINOR; else PATCH.
   - Prepend `## [X.Y.Z] - YYYY-MM-DD` to `CHANGELOG.md`; clear `Completed Milestones` in `TASK.md`.
   - Commit: `chore(release): vX.Y.Z`.
4. **Tag & Publish:**
   - `git tag -a vX.Y.Z -m "Release vX.Y.Z" && git push origin main vX.Y.Z`
   - `tag-only`: verify `git ls-remote --tags origin vX.Y.Z`.
   - `host-release`: publish via host CLI (`gh`/`glab`/`tea`) with notes in `.scratch/tmp/release-notes.md`.
   - `ci-release`: wait for CI workflow; verify `gh release view vX.Y.Z`.
5. **Report:** Version, tag/PR, resolved release mode, and verification status.
