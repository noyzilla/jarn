---
name: jarn-release
description: "Run SemVer release pipeline: pre-condition audit, CHANGELOG drafting, annotated tag, and host/CI release verification."
---

# Skill: jarn-release

## Triggers
- **`release` (confirm):** Assess state, compute SemVer bump, print execution plan, wait for approval.
- **`release --auto` / explicit finalization directive:** Execute full pipeline autonomously; halt on any gate failure.

## Procedure
1. **Pre-Conditions:**
   - Commit pending branch work if intended.
   - If not on `main`: run `jarn-review` (must PASS), then merge to `main`.
   - Verify clean `main`, remote configured, and `git log <last_tag>..HEAD --oneline` has non-chore commits.
2. **SemVer Calculation:**
   - `git tag --sort=-v:refname | head -n 1` -> `<last_tag>`.
   - `BREAKING CHANGE:` / `feat!:` -> MAJOR; `feat:` -> MINOR; otherwise -> PATCH.
3. **Prepare on `main` (Step 0 exception):**
   - Prepend `## [vX.Y.Z] - YYYY-MM-DD` section to `CHANGELOG.md` from commit log.
   - Clear `Completed Milestones` in `TASK.md`.
   - Commit: `chore(release): vX.Y.Z`.
4. **Tag & Publish (per `Release Mode` in `AGENTS.md`):**
   - `git tag -a vX.Y.Z -m "Release vX.Y.Z" && git push origin main vX.Y.Z`
   - `tag-only`: Done when `git ls-remote --tags origin vX.Y.Z` confirms tag.
   - `host-release`: Publish via host CLI (`gh release create`, `glab release create`, `tea releases create`) with notes in `.scratch/tmp/release-notes.md`. Never silently downgrade to `tag-only`.
   - `ci-release`: Wait for CI release workflow; verify with `gh release view vX.Y.Z` (or host equivalent).
5. **Report:** Version, tag, resolved release mode, and verification exit status.
