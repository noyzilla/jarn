---
id: "adr-0010"
title: "Token-Optimized Living Draft and Surgical Patching Lifecycle"
status: active
tags: [adr, workflow, tokens, patching, consultation]
synapses: ["docs/README.md", ".agents/rules/jarn-core.md", ".agents/skills/jarn-consult/SKILL.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# adr-0010: Token-Optimized Living Draft and Surgical Patching Lifecycle

- **Date**: 2026-10-08
- **Status**: Active

## Context
Iterating on multi-round plans, explorations, or specifications by regenerating entire documents in chat ("Artifact re-dumping") wastes thousands of output/input tokens on single-line edits, bloats the context window, and disconnects review from native IDE diffing and inline comments.

## Decision
Adopt **Living Draft Surgical Patching** during `interactive` consultation and specification design:
1. **Single Living Draft**: For multi-round plans or explorations (when the host app/IDE supports file or inline plan patching), maintain one living file — `.scratch/<task-slug>/plan.md` for task planning, `docs/exp/YYMM-<seq>-<slug>.md` for technical spikes, or native IDE plan views — while keeping application source code strictly Read-Only.
2. **Surgical Line Patches + Chat Delta**: On revisions, apply targeted line edits (`replace_file_content` / surgical patch) rather than rewriting the entire file, and reply in chat with a 2-4 line summary delta plus any open questions.
3. **Crystallization**: Once approved, crystallize settled contracts into `docs/specs/<subsystem>.md` or `docs/adr/XXXX-<slug>.md` and delete/resolve temporary `docs/exp/` spikes.

## Do-Not-Undo Invariants
- **Never re-dump full unchanged plans or specs into chat on iterative revisions when file/plan patching is available:** Reply with concise deltas only to protect context budgets.
- **Never mutate application source code during `interactive` draft iteration before an explicit execution directive:** Preserves the Read-Only by Default trust boundary (`adr-0012`).

## Trade-offs & Rejected Alternatives
- **Gains / Costs**: Cuts iterative planning token output from thousands of tokens to tens of tokens per turn and integrates directly with IDE diffs; requires plain chat-only surfaces (without connected disk) to use concise text deltas until generating a final self-hydrating handoff block.
- **Rejected**: `Full-Document Chat Regeneration per Turn` — exponential context bloat and slow turnaround on minor edits.
- **Rejected**: `Manual Human-Only Spec Drafting` — loses AI structural trade-off analysis and `write_scope` validation.
