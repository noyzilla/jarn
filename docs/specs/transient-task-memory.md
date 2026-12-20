---
title: "Transient Task Memory and Scratch Handoff Workspace"
status: active
owner: "task-memory"
tags: [spec, scratch, packets, handoff, brainstorm, worktrees, archived, v2]
synapses: ["CONTEXT.md", "docs/adr/0009-transient-task-memory-and-scratch-architecture.md", "docs/adr/0010-token-optimized-draft-lifecycle.md", "docs/adr/0012-swarm-native-v2-architecture.md", ".agents/rules/jarn-conventions.md", ".agents/rules/jarn-gates.md", ".agents/skills/jarn-brainstorm/SKILL.md"]
---

# Spec: Transient Task Memory and Scratch Handoff Workspace

- **Last Verified**: 2026-12-20

## Domain Vocabulary
- **Canonical Terms**: `Task Packet` (`.scratch/<task-slug>/packets/XXXX-<slug>.md`), `Swarm Plan` (`.scratch/<task-slug>/plan.md`), `Brainstorm Spec` (`docs/exp/YYMM-<seq>-<slug>.brainstorm.md`), `Exploration Draft` (`docs/exp/YYMM-<seq>-<slug>.draft.md`), `Cross-Machine Handoff` (`docs/exp/YYMM-<seq>-<slug>.handoff.md`), `Archived Exploration` (`docs/archived/YYMM-<seq>-<slug>.md`).
- **Forbidden Synonyms**: `ticket`, `subtask_doc`, `branch TASK.md`, `debate_folder`.

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `.agents/templates/scratch/*`, `.agents/templates/docs/{exp,brainstorm,brainstorm-round,brainstorm-synthesis}.md`, `TASK.md`, `templates/TASK.md`, `docs/specs/transient-task-memory.md`
- **`read_only`**: `AGENTS.md`, `CONTEXT.md`, `.agents/rules/jarn-core.md`, `.agents/rules/jarn-naming.md`, `.agents/rules/jarn-conventions.md`, `.agents/rules/jarn-gates.md`
- **Inbound Callers**: `jarn-consult` (`,,h` / `,,e` packaging), `jarn-brainstorm` (`,,b` proposal reviews & synthesis), `jarn-summary` (`,,s` status scan), Top-Level Orchestrators, and Worker/Boost subagents.
- **Outbound Dependencies**: `.gitignore` (`.scratch/` ignore rule) and `jarn verify` (`internal/verify/verify.go` loose-file and `--pre-merge` crystallization gates).
- **`interface_contract`**: `.scratch/<task-slug>/plan.md` and `.scratch/<task-slug>/packets/XXXX-<slug>.md` schemas, `docs/exp/<stem>.brainstorm[.<step>].md` self-driving state machine, Chain-of-Command packet/wave lifecycle ownership, `TASK.md` Quality Bar & post-release pruning, and `docs/exp/` crystallization (`git rm` vs `docs/archived/`).
- **`verify_cmd`**: `git diff --check`

## Scope & Domain Rules
- **Purpose**: Defines the git-ignored `.scratch/` runtime workspace for branch-scoped Swarm plans, autonomous `Task Packet` units, sandbox-safe Git worktrees, and throwaway brainstorm/repro scripts (`.scratch/tmp/<exp-id>/<step>/`), alongside git-tracked Machine-Dense English `docs/exp/` surfaces (`.brainstorm.md`, `.draft.md`, `.handoff.md`) and root `TASK.md` backlog quality rules.
- **Invariants**:
  - **Git-Ignored Boundary & Zero Pollution**: `.scratch/` MUST remain ignored in `.gitignore`. Loose files in repository root, directly under `.scratch/`, or under `.scratch/<task-slug>/` (other than `plan.md`) are prohibited; throwaways MUST reside inside `.scratch/tmp/` (including `.scratch/tmp/<exp-id>/<step>/` for `jarn-brainstorm` repro queries) or `.scratch/<task-slug>/tmp/<agent-id>/`.
  - **Chain-of-Command Ownership**: Boost/Scout subagents write throwaways strictly to `.scratch/<task-slug>/tmp/<agent-id>/` and stay Source Read-Only. Parallel `jarn-brainstorm` workers write strictly to `docs/exp/<stem>.brainstorm.<step>.md` and `.scratch/tmp/<exp-id>/<step>/` without running Git write commands. Worker subagents report `DISCOVERED:` items upward without derailing active packet verification. Only the Top-Level Orchestrator runs Git commits/merges and transitions `packets/XXXX-<slug>.md` to `.done.md`/`.blocked.md`/`.deferred.md`/`.dropped.md`.
  - **Machine-Dense English AI-to-AI Handoff**: Regardless of human consultation language (`en`, `th`, or `en-th`), all `.scratch/<task-slug>/plan.md` files, `packets/*.md` files, `docs/exp/*.md` proposals/reviews/handoffs, and trigger prompts MUST be written in **Machine-Dense English** (`en`).
  - **Cold-Start Self-Containment & Clean-HEAD Pre-Fanout**: Every execution handoff (`plan.md`, `packets/XXXX-<slug>.md`, and `docs/exp/YYMM-<seq>-<slug>.handoff.md`) MUST be cold-start self-contained for zero-context executors (`agy`, `Codex`, `Claude Code`, `Cursor`, `Cloud VM`) with zero reliance on prior chat history or conversation IDs — declaring `read_only` spec/ADR pointers, exact file/symbol touchpoints, data/interface deltas, `Rejected` paths, and `jarn verify` acceptance checks. Before spawning Git worktrees or handing off to an external CLI worktree, commit settled `Phase 2` `docs/specs/` updates on the active non-`main` branch so `HEAD` holds the spec and `git status --porcelain` starts clean for per-worker `--scope` checks.
  - **Decision Context Lock & Anti-Cycle DAG**: `plan.md` MUST record `Settled`, `Rejected (Do Not Re-Propose)`, and `Watchpoints`. Packet dependencies MUST form a DAG; if a `blocked_by` chain exceeds depth 2, execution halts (`STATUS: BLOCKED`) and escalates to `interactive` planning.
  - **`docs/exp/` Intent Namespaces & Pre-Merge Crystallization (`git rm` vs `docs/archived/`)**: Active `docs/exp/` files use `.draft.md` (1:1 parked consult), `.handoff.md` (Cloud VM / external CLI execution), or `.brainstorm.md` (+ `.brainstorm.{r1-review-<agent>,r2-critique-<agent>,r<N>-focus-<agent>,synthesis}.md`). All `docs/exp/` artifacts (including `.handoff.md` and temporary cross-machine scripts) belong exclusively on feature branches — never on `main`. Before merging to `main` (enforced recursively across all files and subdirectories except `.gitkeep`/`.DS_Store` by `jarn verify --pre-merge`), settled contracts crystallize into `docs/specs/` (and cross-cutting locks into `docs/adr/`), temporary working/round/script files are removed via `git rm`, and empirical/brainstorm records containing benchmarks, rejected proofs, or `Owner Decision Log` dissent history move to `docs/archived/YYMM-<seq>-<slug>.md` with `crystallization.resolved_to` set in YAML frontmatter (Non-Subtractive Principle). Prefer **squash merge** into `main` when a branch carried temporary handoff files or scripts (or push WIP branches to a separate intranet `handoff` remote) so transient commits never pollute `main` history.
  - **Root `TASK.md` Quality Bar & Post-Release Pruning**: Every item in root `TASK.md` `Backlog` MUST declare concrete deliverable scope (affected subsystem, files, or contracts — vague placeholders like `"improve tests"` are prohibited). `Completed Milestones` acts solely as a short-term buffer and MUST be pruned immediately after cutting a formal release in `CHANGELOG.md`.

## Directory Topology & State Machine

```text
.scratch/
├── tmp/                          # Task-agnostic throwaways & brainstorm repro dirs (exp-YYMM-01/<step>/)
├── worktrees/                    # Sandbox-safe isolated git worktrees for parallel tasks/waves
│   └── <slug>/
└── <task-slug>/                  # Branch-scoped workspace (1:1 with feat/<task-slug>)
    ├── plan.md                   # Swarm objective, Decision Context, target_runner, wave manifest, Discovered Backlog
    ├── packets/                  # Self-contained Task Packets (from .agents/templates/scratch/task-packet.md)
    │   ├── 0001-core-schema.done.md
    │   ├── 0002-token-parser.blocked.md
    │   └── 0003-cli-wiring.md
    └── tmp/                      # Branch/subagent-scoped throwaway scripts, fixtures, and trace logs
```

### Zero-Token Filename Lifecycle Postfixes
The leading 4-digit zero-padded index (`XXXX-`) is immutable across lifecycle transitions (Orchestrator-only rename):
- `[none]` (`.md`): **Ready / Pending** — active in wave queue for execution.
- `.blocked.md`: **Blocked** — awaiting prerequisite or out-of-scope resolution (`blocked_by` declared).
- `.done.md`: **Completed** — implemented within `write_scope` and verified (`verify_cmd` + `jarn-verify` Exit `0`).
- `.deferred.md`: **Deferred** — postponed to a future branch/milestone and logged in root `TASK.md`.
- `.dropped.md`: **Dropped** — cancelled (YAGNI).

## Interface & Data Contracts

### `plan.md` Frontmatter & Sections (`.agents/templates/scratch/plan.md`)
- **Required Frontmatter**: `title`, `status` (`in_progress` | `ready_for_handoff` | `done`), `task_slug`, `target_runner` (`gemini-direct` | `agy-interactive` | `agy-swarm` | `codex` | `claude-code` | `cloud-autonomous`), `profile` (`safe` | `fast`).
- **Required Sections**: `Decision Context (From Consult)` (`Settled`, `Rejected`, `Watchpoints`), `Parallel Waves` (disjoint `write_scope` per wave), `Discovered & Deferred Backlog`, and `Integration Verification` (`jarn-verify`).

### `packets/XXXX-<slug>.md` Schema (`.agents/templates/scratch/task-packet.md`)
- **Required Frontmatter**: `id`, `mode` (`autonomous` | `interactive`), `profile` (`safe` | `fast`), `subsystem`, `branch`, `write_scope` (list of globs), `read_only` (list of paths), `verify_cmd`.
- **Optional Frontmatter**: `depends_on: []`, `blocked_by: []`.
- **Outputs**: Structured `Executor Return Contract` (`STATUS`, `BRANCH`, `FILES_CHANGED`, `VERIFICATION`, `SPEC_PARITY`, `DISCOVERED`, `BLOCKER`) per `.agents/rules/jarn-gates.md`.

### `docs/exp/<stem>.{draft,handoff}.md` Schema (`.agents/templates/docs/exp.md`)
- **Required Frontmatter**: `id`, `title`, `status`, `intent` (`consult_park` for `.draft.md` | `cross_machine_execute` for `.handoff.md`), `branch`, `target_runner`, `write_scope`, `read_only`, `verify_cmd`, `crystallization`, `synapses`.
- **Cold-Start Execution Sections (`*.handoff.md`)**: `Problem & Objective`, `Context Pointers & Decision State` (`Settled`, `Rejected`, `Open Candidate / Watchpoints`), `Implementation Touchpoints & Contracts` (exact files, symbols, data/interface deltas), and `Acceptance Criteria & Verification` (`jarn-verify --scope ... --cmd ...`).

### `docs/exp/<stem>.brainstorm[.<step>].md` Schemas (`.agents/templates/docs/brainstorm*.md`)
- **Root `<stem>.brainstorm.md`**: Declares `intent: brainstorm`, `brainstorm.{owner,reviewers,rounds,max_rounds,focus_next,repro_dir}`, `target_spec`, `Brainstorm Exit Criteria`, `Proposals & Hypotheses` (`P1..Pn`), and immutable baseline evidence; receives `Consolidation Map` + `Owner Decision Log` on close before moving to `docs/archived/<stem>.md`.
- **Round `<stem>.brainstorm.r<N>-<kind>-<agent>.md`**: Declares `parent`, `round`, `kind` (`review` | `critique` | `focus`), `agent`, `seen_reviews` (`[]` mandatory in `r1`), `repro_dir`, and `new_evidence` (`true` | `false`), tagging claims `[FACT]` / `[EVIDENCE]` / `[ASSUMPTION]` / `[OPINION]`.
- **Synthesis `<stem>.brainstorm.synthesis.md`**: Preserves `Converged`, `Contested` (side-by-side dissent), and `Unresolved` buckets awaiting Owner Decision.

## Acceptance & Verification
- **Happy Path**: Writing `.scratch/<task-slug>/plan.md` and `packets/0001-*.md` produces zero entries in `git status --porcelain`, passes `jarn verify` scratch hygiene, and conforms to the schemas above.
- **Edge / Error Path**: Any loose file placed in repository root or directly inside `.scratch/` or `.scratch/<task-slug>/`, or any uncrystallized `docs/exp/*.md` when `--pre-merge` is set, fails `jarn verify` with Exit `1`.
- **Automated Command**: Run `git diff --check`; MUST exit `0`.
