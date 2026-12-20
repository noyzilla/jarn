# Jarn Version Migration Guide

Machine-dense checklist used by `jarn-framework-update` to migrate project docs when `AGENTS.md` Jarn version < installed `assets/VERSION`. Apply every step between `<project_ver>` and `<installed_ver>` without losing project commands, custom domain checks, or in-flight work.

## v1.x -> v2.0.0 (Swarm-Native Blueprint)
- **Pre-Update Dirty Tree & Branch Gate (`safe`):** Ensure unrelated working-tree changes are committed/stashed first; if on `main`, run `git checkout -b chore/jarn-v2-upgrade` so synced `.agents/` changes move off `main` before running `jarn-verify.sh`.
- **AGENTS.md (`<= 2,500` chars, Self-Contained L0):**
  - Extract and preserve all customized `Active Commands` (`Setup`, `Build`, `Unit/UI Tests`, `Lint`, `Dev`), `Doc Language`, and `Release Mode`.
  - **Synthesize `Subsystem Ownership Registry`** (`Subsystem | Spec | write_scope | verify_cmd`) by scanning existing `docs/specs/*.md` and actual source/test folders (`src/`, `pkg/`, `internal/`, `tests/`).
  - Remove v1 8-rule manifest, legacy backslash shortcuts (`\p`, `\c`), `Change Routing Matrix` boilerplate, and inline language presets (move presets to `docs/howto/language-presets.md` only if needed).
- **Rules & Hooks (Local `.agents/`):** Handled by `install.sh` — removes legacy `.agents/hooks.json`, `hook-guard.sh`, and superseded v1 `always_on` rules (`jarn-governance`, `jarn-lifecycle`, `jarn-quality`, `jarn-coding`, `jarn-git`, `jarn-communication`); installs `jarn-core.md` (`always_on`) plus `on_demand` `jarn-naming.md`, `jarn-conventions.md`, `jarn-architecture.md`, `jarn-gates.md`, and `.agents/scripts/jarn-verify.sh`.
- **`REVIEW.md` & `DESIGN.md` (Non-Subtractive & Headless-Aware Audit):**
  - Check project topology first: if CLI, library, or headless backend (no UI), NEVER inject UI tokens or browser verification checks.
  - If `REVIEW.md` / `DESIGN.md` are uncustomized v1 boilerplate, `git rm REVIEW.md DESIGN.md`.
  - If `REVIEW.md` has custom `Project-Specific Review Extensions`, migrate those checks into `docs/specs/<subsystem>.md` (`Acceptance & Verification`) or `AGENTS.md` first, then `git rm REVIEW.md`.
  - If `DESIGN.md` contains real UI tokens/components for a frontend app, move details into `docs/design/` before removing root `DESIGN.md`.
- **Root Docs & IDE Shims (`CONTRIBUTING.md`, `ARCHITECTURE.md`, `TASK.md`, `docs/README.md`, `CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.cursor/rules/*`):**
  - Repair broken links pointing to removed v1 files (`jarn-governance.md`, `jarn-lifecycle.md`, `jarn-quality.md`, `jarn-coding.md`, `jarn-git.md`, `jarn-communication.md`, `REVIEW.md`; note `jarn-naming.md` exists in v2.2+ as `on_demand`).
  - Replace `issues/` references with `packets/` in `TASK.md` and `docs/README.md`; replace stale v1 rules in `CLAUDE.md`/`GEMINI.md`/`.cursorrules` with thin pointers to `AGENTS.md`.
- **Specs (`docs/specs/*.md`) & ADRs (`docs/adr/*.md`):** Add `Ownership Matrix & Blast Radius` (`write_scope`, `read_only`, `Inbound Callers`, `Outbound Dependencies`, `interface_contract`, `verify_cmd`) to specs and `Do-Not-Undo Invariants` to active ADRs.
- **In-Flight `.scratch/` Tasks:** If `.scratch/<task>/issues/` contains active `.md` files, `mv .scratch/<task>/issues .scratch/<task>/packets` and update paths in `.scratch/<task>/plan.md`.

## v2.0.0 -> v2.1.0 (Version Check & Bundled Migration Assets)
- **AGENTS.md:** Add `- **Jarn**: \`v2.1.0\`` preflight metadata line (`interactive` checks `.agents/` or native skill home for drift against `assets/VERSION`; `autonomous` skips).

## v2.1.0 -> v2.1.1 (Sandbox-Safe Auto-Worktree Isolation)
- **AGENTS.md:** Update Branch/Worktree invariant to isolate parallel work (`write_scope A ∩ B == ∅`) in `.scratch/worktrees/<slug>` (`git worktree add` / `remove` post-merge) and bump `- **Jarn**:` to `v2.1.1`.

## v2.1.1 -> v2.1.2 (IDE Run Commands & Native Isolation Interop)
- **AGENTS.md:** Recognize IDE execution commands (`/goal`, `/swarm`) as `autonomous` triggers, prefer tool-native worktree/isolation before `.scratch/worktrees/<slug>`, and bump `- **Jarn**:` to `v2.1.2`.

## v2.1.2 -> v2.2.0 (3-Phase Lock, Heritage L2 Restoration, `agents-dependencies` Guard & `-g --rules`)
- **AGENTS.md (`<= 2,500` chars):** Replace `- **Jarn**: \`vX.Y.Z\`` with top YAML frontmatter `agents-dependencies: { jarn: "^<installed_ver>" }` + 1-line `Preflight Guard` (`STOP` and notify user if missing/outdated); lock the 3-Phase Interactive Sequence (`Consult Read-Only -> Spec off main -> Clickable Phase 3 Checkpoint`), `Engineering Backbone` (Anti-Sycophancy) & safety brakes (`Unbounded Deletion` guard), Chain-of-Command subagent Git lock (child/Boost subagents never run Git writes or rename `.done.md`), 1-to-1 `,,` hotkeys (`,,p`, `,,a`, `,,h`, `,,e`, `,,c`, `,,m`, `,,s`, `,,t`, `,,d`), and `L2` routing including restored `jarn-naming`.
- **`.agents/rules/` & Verifier:** Tiered ceilings (`2,500` L0 / `5,000` L2 rules / `5,500` skills), restored `on_demand` `jarn-naming.md`, Semantic Numbering Invariant, `TASK.md` Quality Bar, `No AI Slop`, and hardened `jarn-verify.sh` (key leak, rename-aware `--scope`, root/scratch loose-file gates).
- **`docs/README.md` (if present):** Document `docs/exp/` crystallization (`git rm` for temporary notes/handoffs vs `docs/archived/<slug>.md` with `crystallization.resolved_to` for preserved research reasoning) and `.deferred.md` packet postfix.

## v2.3.x -> v2.4.0 (Multi-Agent Brainstorming `jarn-brainstorm`, `,,b` & `docs/exp/` Intent Namespaces)
- **`AGENTS.md`:** Optionally bump `agents-dependencies.jarn` to `"^2.4.0"` when requiring `jarn-brainstorm` (`,,b`) and `--pre-merge` `docs/exp/` crystallization gates.
- **`docs/README.md` (if present):** Align `docs/exp/` active suffixes (`.draft.md`, `.handoff.md`, `.brainstorm.md` + `.brainstorm.{r1-review-*,r2-critique-*,r*-focus-*,synthesis}.md`) and `docs/archived/YYMM-<seq>-<slug>.md` preservation.
