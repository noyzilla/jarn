# Jarn Version Migration Guide

Machine-dense checklist used by `jarn-framework-update` to migrate project docs when `AGENTS.md` Jarn version < installed `assets/VERSION`. Apply every step between `<project_ver>` and `<installed_ver>` without overwriting project commands or Subsystem Registry.

## v1.x -> v2.0.0 (Swarm-Native Blueprint)
- **AGENTS.md:** Shrink to <= 2,500 chars (Self-Contained L0). Keep Hard Invariants, `Safety Profile` (`safe`|`fast`), Subsystem Ownership Registry (`write_scope`, `verify_cmd`), and Core Verification Commands. Remove inline rule manifests, legacy backslash shortcuts (`\p`, `\c`), and inline language presets (move presets to `docs/howto/language-presets.md` if needed).
- **Rules & Hooks (if `--local`):** Remove 7 legacy `.agents/rules/jarn-*.md`, `.agents/hooks.json`, and `.agents/scripts/hook-guard.sh`; replace with `jarn-core.md`, `jarn-gates.md`, `jarn-conventions.md`, `jarn-architecture.md`, and `.agents/scripts/jarn-verify.sh`.
- **Root Docs:** Remove `REVIEW.md` and `DESIGN.md` if unused (migrate any project-specific checks into `AGENTS.md` or `docs/specs/`).
- **Specs (`docs/specs/*.md`):** Add `## Ownership Matrix (Swarm Contract)` with `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`.
- **ADRs (`docs/adr/*.md`):** Add `## Do-Not-Undo Invariants` to active ADRs.

## v2.0.0 -> v2.1.0 (Global Version Check & Bundled Migration Assets)
- **AGENTS.md:** Add `- **Jarn**: \`v2.1.0\` (\`interactive\`: check \`jarn-*\` in native home/\`.agents/\`, warn \`install.sh --global\` if missing, or \`jarn-framework-update\` if \`assets/VERSION\` differs; \`autonomous\` skips.)` at the top metadata block.
- **No changes required** to existing `docs/specs/*.md` or `docs/adr/*.md` formats.

## v2.1.0 -> v2.1.1 (Sandbox-Safe Auto-Worktree Isolation)
- **AGENTS.md:** Update Invariant 2 to isolate concurrent tasks or parallel subagents in `.scratch/worktrees/<slug>` (`git worktree add` / `git worktree remove` after merge) and bump `- **Jarn**:` to `v2.1.1`.

## v2.1.1 -> v2.1.2 (IDE Run Commands & Native Isolation Interop)
- **AGENTS.md:** Recognize IDE execution commands (`/goal`, `/swarm`) as `autonomous` triggers, prefer tool-native worktree/isolation before `.scratch/worktrees/<slug>`, and bump `- **Jarn**:` to `v2.1.2`.

## v2.1.2 -> v2.2.0 (Adaptive Checkpoints, 1-to-1 `,,` Hotkeys & `,,h`/`,,e` Handoffs)
- **AGENTS.md:** Update Invariant 1 with Adaptive Pre-Execution Checkpoints (prefer native clickable choice UI, else `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`) and 1-to-1 case-insensitive `,,` hotkeys (`,,p`, `,,a`, `,,h`, `,,e`, `,,c`, `,,m`, `,,s`, `,,t`, `,,d`), keeping total size <= 2,500 chars.
- **docs/README.md (if present):** Update `docs/exp/` description to cover git-tracked unfinished explorations (`,,e`) and zero-`rsync` cross-machine Git handoffs (`git rm` pre-`main` merge), and add `.deferred.md` to Swarm Task Packets postfixes.
