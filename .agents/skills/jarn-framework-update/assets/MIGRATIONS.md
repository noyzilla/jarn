# Jarn Version Migration Guide

Machine-dense checklist used by `jarn-framework-update` to migrate project docs when `AGENTS.md` Jarn version < installed `assets/VERSION`. Apply every step between `<project_ver>` and `<installed_ver>` without losing project commands, custom domain checks, or in-flight work.

## v1.x -> v2.0.0 (Swarm-Native Blueprint)
- **Step 0 Branch Gate (`safe`):** If on `main`, run `git checkout -b chore/jarn-v2-upgrade` first so synced `.agents/` deletions/additions move off `main` before running `jarn-verify.sh`.
- **AGENTS.md (<= 2,500 chars, Self-Contained L0):**
  - Extract and preserve all customized `Active Commands` (`Setup`, `Build`, `Unit/UI Tests`, `Lint`, `Dev`), `Doc Language`, and `Release Mode`.
  - **Synthesize `Subsystem Ownership Registry`** (`Subsystem | Spec | write_scope | verify_cmd`) by scanning existing `docs/specs/*.md` and actual source/test folders (`src/`, `pkg/`, `internal/`, `tests/`).
  - Remove v1 8-rule manifest, legacy backslash shortcuts (`\p`, `\c`), `Change Routing Matrix` boilerplate, and inline language presets (move presets to `docs/howto/language-presets.md` only if needed).
- **Rules & Hooks (Local `.agents/`):** Handled by `install.sh` — removes 8 legacy `.agents/rules/jarn-*.md`, `.agents/hooks.json`, and `hook-guard.sh`; installs `jarn-core.md`, `jarn-gates.md`, `jarn-conventions.md`, `jarn-architecture.md`, and `.agents/scripts/jarn-verify.sh`.
- **`REVIEW.md` & `DESIGN.md` (Non-Subtractive Audit):**
  - Inspect before deleting: if uncustomized v1 template boilerplate, `git rm REVIEW.md DESIGN.md`.
  - If `REVIEW.md` has custom `Project-Specific Review Extensions`, migrate those checks into `docs/specs/<subsystem>.md` (`Acceptance & Verification`) or `AGENTS.md` first, then `git rm REVIEW.md`.
  - If `DESIGN.md` contains real UI tokens/components for a frontend app, preserve or move details into `docs/design/` rather than destroying them.
- **Root Docs & IDE Shims (`CONTRIBUTING.md`, `ARCHITECTURE.md`, `TASK.md`, `docs/README.md`, `CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.cursor/rules/*`):**
  - Repair broken links pointing to removed v1 files (`jarn-governance.md`, `jarn-lifecycle.md`, `jarn-quality.md`, `jarn-naming.md`, `jarn-coding.md`, `jarn-git.md`, `jarn-communication.md`, `REVIEW.md`).
  - Replace `issues/` references with `packets/` in `TASK.md` and `docs/README.md`; replace stale v1 rules in `CLAUDE.md`/`GEMINI.md`/`.cursorrules` with thin pointers to `AGENTS.md`.
- **Specs (`docs/specs/*.md`):** Add `## Ownership Matrix (Swarm Contract)` (`write_scope`, `read_only`, `interface_contract`, `verify_cmd`) and remove dead v1 rule paths from frontmatter `synapses`.
- **ADRs (`docs/adr/*.md`):** Add `## Do-Not-Undo Invariants` to all active (unsuffixed) ADRs and clean dead v1 rule paths in `synapses`.
- **In-Flight `.scratch/` Tasks:** If `.scratch/<task>/issues/` contains active `.md` files, `mv .scratch/<task>/issues .scratch/<task>/packets` and update paths in `.scratch/<task>/plan.md`.

## v2.0.0 -> v2.1.0 (Version Check & Bundled Migration Assets)
- **AGENTS.md:** Add `- **Jarn**: \`v2.1.0\`` preflight metadata line (`interactive` checks `.agents/` or native skill home for drift against `assets/VERSION`; `autonomous` skips).

## v2.1.0 -> v2.1.1 (Sandbox-Safe Auto-Worktree Isolation)
- **AGENTS.md:** Update Branch/Worktree invariant to isolate parallel work (`write_scope A ∩ B == ∅`) in `.scratch/worktrees/<slug>` (`git worktree add` / `remove` post-merge) and bump `- **Jarn**:` to `v2.1.1`.

## v2.1.1 -> v2.1.2 (IDE Run Commands & Native Isolation Interop)
- **AGENTS.md:** Recognize IDE execution commands (`/goal`, `/swarm`) as `autonomous` triggers, prefer tool-native worktree/isolation before `.scratch/worktrees/<slug>`, and bump `- **Jarn**:` to `v2.1.2`.

## v2.1.2 -> v2.2.0 (Local-First `-g`, Adaptive Checkpoints, 1-to-1 `,,` Hotkeys & `,,h`/`,,e` Handoffs)
- **AGENTS.md:** Update Invariant 1 with Adaptive Pre-Execution Checkpoints (prefer native clickable choice UI, else `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`) and 1-to-1 case-insensitive `,,` hotkeys (`,,p`, `,,a`, `,,h`, `,,e`, `,,c`, `,,m`, `,,s`, `,,t`, `,,d`), update preflight hint to Local-First (`check .agents/` / `sh install.sh`), keeping total size <= 2,500 chars.
- **docs/README.md (if present):** Update `docs/exp/` description to cover git-tracked unfinished explorations (`,,e`) and zero-`rsync` cross-machine Git handoffs (`git rm` pre-`main` merge), and add `.deferred.md` to Swarm Task Packets postfixes.
