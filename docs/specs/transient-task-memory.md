---
title: "Transient Task Memory and Scratch Handoff Workspace"
status: active
owner: "task-memory"
tags: [spec, scratch, packets, handoff, worktrees, archived, v2]
synapses: ["CONTEXT.md", "docs/adr/0009-transient-task-memory-and-scratch-architecture.md", "docs/adr/0010-token-optimized-draft-lifecycle.md", "docs/adr/0012-swarm-native-v2-architecture.md", ".agents/rules/jarn-conventions.md", ".agents/rules/jarn-gates.md"]
---

# Spec: Transient Task Memory and Scratch Handoff Workspace

- **Last Verified**: 2026-12-13

## Domain Vocabulary
- **Canonical Terms**: `Task Packet` (`.scratch/<task-slug>/packets/XXXX-<slug>.md`), `Swarm Plan` (`.scratch/<task-slug>/plan.md`), `Exploration` (`docs/exp/YYMM-<seq>-<slug>.md`), `Archived Exploration` (`docs/archived/<slug>.md`).
- **Forbidden Synonyms**: `ticket`, `subtask_doc`, `branch TASK.md`.

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `.agents/templates/scratch/*`, `.agents/templates/docs/exp.md`, `TASK.md`, `templates/TASK.md`, `docs/specs/transient-task-memory.md`
- **`read_only`**: `AGENTS.md`, `CONTEXT.md`, `.agents/rules/jarn-core.md`, `.agents/rules/jarn-naming.md`, `.agents/rules/jarn-conventions.md`, `.agents/rules/jarn-gates.md`
- **Inbound Callers**: `jarn-consult` (`,,h` / `,,e` packaging), `jarn-summary` (`,,s` status scan), Top-Level Orchestrators, and Worker/Boost subagents.
- **Outbound Dependencies**: `.gitignore` (`.scratch/` ignore rule) and `.agents/scripts/jarn-verify.sh` (loose-file hygiene gate).
- **`interface_contract`**: `.scratch/<task-slug>/plan.md` and `.scratch/<task-slug>/packets/XXXX-<slug>.md` schemas, Chain-of-Command packet lifecycle ownership, `TASK.md` Quality Bar & post-release pruning, and `docs/exp/` crystallization (`git rm` vs `docs/archived/`).
- **`verify_cmd`**: `git diff --check`

## Scope & Domain Rules
- **Purpose**: Defines the git-ignored `.scratch/` runtime workspace for branch-scoped Swarm plans, autonomous `Task Packet` units, sandbox-safe Git worktrees, throwaway scratch artifacts, root `TASK.md` backlog quality rules, and Machine-Dense English cross-agent handoffs (`,,h` paired with git-tracked `,,e` `docs/exp/`).
- **Invariants**:
  - **Git-Ignored Boundary & Zero Pollution**: `.scratch/` MUST remain ignored in `.gitignore`. Loose files in repository root, directly under `.scratch/`, or under `.scratch/<task-slug>/` (other than `plan.md`) are prohibited; throwaways MUST reside inside `.scratch/tmp/` or `.scratch/<task-slug>/tmp/<agent-id>/`.
  - **Chain-of-Command Ownership**: Boost/Scout subagents write throwaways strictly to `.scratch/<task-slug>/tmp/<agent-id>/` and stay Source Read-Only. Worker subagents report `DISCOVERED:` items upward without derailing active packet verification. Only the Top-Level Orchestrator transitions `packets/XXXX-<slug>.md` to `.done.md`/`.blocked.md`/`.deferred.md`/`.dropped.md` and records deferred discoveries under `Discovered & Deferred Backlog` in `plan.md`.
  - **Machine-Dense English AI-to-AI Handoff**: Regardless of human consultation language (`en`, `th`, or `en-th`), all `.scratch/<task-slug>/plan.md` files, `packets/*.md` files, `docs/exp/` cross-machine handoffs, and trigger prompts MUST be written in **Machine-Dense English** (`en`).
  - **Decision Context Lock & Anti-Cycle DAG**: `plan.md` MUST record `Settled`, `Rejected (Do Not Re-Propose)`, and `Watchpoints`. Packet dependencies MUST form a DAG; if a `blocked_by` chain exceeds depth 2, execution halts (`STATUS: BLOCKED`) and escalates to `interactive` planning.
  - **`docs/exp/` Crystallization (`git rm` vs `docs/archived/`)**: Once a `docs/exp/YYMM-<seq>-<slug>.md` exploration or cross-machine handoff crystallizes into `docs/specs/` or `docs/adr/`, temporary handoff notes are removed via `git rm` before merging to `main`; HOWEVER, explorations containing deep benchmarks, rejected architectural proofs, or historical "why" reasoning not fully transferred into the final Spec/ADR MUST be moved to `docs/archived/<slug>.md` with `crystallization.resolved_to: "docs/..."` in YAML frontmatter (Non-Subtractive Principle).
  - **Root `TASK.md` Quality Bar & Post-Release Pruning**: Every item in root `TASK.md` `Backlog` MUST declare concrete deliverable scope (affected subsystem, files, or contracts — vague placeholders like `"improve tests"` are prohibited). `Completed Milestones` acts solely as a short-term buffer and MUST be pruned immediately after cutting a formal release in `CHANGELOG.md`.

## Directory Topology & State Machine

```text
.scratch/
├── tmp/                          # Task-agnostic throwaway scripts, release notes, and logs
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
- `.done.md`: **Completed** — implemented within `write_scope` and verified (`verify_cmd` + `jarn-verify.sh` Exit `0`).
- `.deferred.md`: **Deferred** — postponed to a future branch/milestone and logged in root `TASK.md`.
- `.dropped.md`: **Dropped** — cancelled (YAGNI).

## Interface & Data Contracts

### `plan.md` Frontmatter & Sections (`.agents/templates/scratch/plan.md`)
- **Required Frontmatter**: `title`, `status` (`in_progress` | `ready_for_handoff` | `done`), `task_slug`, `target_runner` (`gemini-direct` | `agy-interactive` | `agy-swarm` | `cloud-autonomous`), `profile` (`safe` | `fast`).
- **Required Sections**: `Decision Context (From Consult)` (`Settled`, `Rejected`, `Watchpoints`), `Parallel Waves` (disjoint `write_scope` per wave), `Discovered & Deferred Backlog`, and `Integration Verification`.

### `packets/XXXX-<slug>.md` Schema (`.agents/templates/scratch/task-packet.md`)
- **Required Frontmatter**: `id`, `mode` (`autonomous` | `interactive`), `profile` (`safe` | `fast`), `subsystem`, `branch`, `write_scope` (list of globs), `read_only` (list of paths), `verify_cmd`.
- **Optional Frontmatter**: `depends_on: []`, `blocked_by: []`.
- **Outputs**: Structured `Executor Return Contract` (`STATUS`, `BRANCH`, `FILES_CHANGED`, `VERIFICATION`, `SPEC_PARITY`, `DISCOVERED`, `BLOCKER`) per `.agents/rules/jarn-gates.md`.

## Acceptance & Verification
- **Happy Path**: Writing `.scratch/<task-slug>/plan.md` and `packets/0001-*.md` produces zero entries in `git status --porcelain`, passes `jarn-verify.sh` scratch hygiene, and conforms to the schemas above.
- **Edge / Error Path**: Any loose file placed in repository root or directly inside `.scratch/` or `.scratch/<task-slug>/` fails `jarn-verify.sh` with Exit `1`.
- **Automated Command**: Run `git diff --check`; MUST exit `0`.
