---
title: "Transient Task Memory and Scratch Handoff Workspace"
status: active
owner: "task-memory"
tags: [spec, scratch, packets, handoff, worktrees, v2]
synapses: ["CONTEXT.md", "docs/adr/0009-transient-task-memory-and-scratch-architecture.md", "docs/adr/0012-swarm-native-v2-architecture.md", ".agents/rules/jarn-conventions.md", ".agents/rules/jarn-gates.md"]
---

# Spec: Transient Task Memory and Scratch Handoff Workspace

- **Last Verified**: 2026-12-13

## Ownership Matrix (Swarm Contract)
- **`write_scope`**: `.agents/templates/scratch/*`, `TASK.md`, `docs/specs/transient-task-memory.md`
- **`read_only`**: `AGENTS.md`, `CONTEXT.md`, `.agents/rules/jarn-core.md`, `.agents/rules/jarn-conventions.md`, `.agents/rules/jarn-gates.md`
- **`interface_contract`**: `.scratch/<task-slug>/plan.md` and `.scratch/<task-slug>/packets/XXXX-<slug>.md` YAML schemas, `Decision Context` cross-agent handoff contract, `.scratch/worktrees/<slug>` isolation layout, and zero-token filename postfixes
- **`verify_cmd`**: `git diff --check`

## Scope & Domain Rules
- **Purpose**: Defines the git-ignored `.scratch/` runtime workspace for branch-scoped Swarm plans, autonomous `Task Packet` units, sandbox-safe Git worktrees, throwaway scratch artifacts, and Machine-Dense English cross-agent handoffs (`,,h` paired with git-tracked `,,e` `docs/exp/` cross-machine handoffs).
- **Invariants**:
  - **Git-Ignored Boundary**: `.scratch/` MUST remain ignored in `.gitignore` and leave zero untracked noise in `git status`.
  - **Zero Root Pollution**: Temporary scripts, mock payloads, log dumps, or ad-hoc test runners are prohibited in the repository root.
  - **Zero Loose Scratch Files**: No loose throwaway files directly under `.scratch/` or `.scratch/<task-slug>/` (only `plan.md` lives at `.scratch/<task-slug>/plan.md`). All throwaway scripts/logs/payloads MUST reside inside `.scratch/tmp/` (global) or `.scratch/<task-slug>/tmp/` (branch-scoped).
  - **`packets/` Purity**: `.scratch/<task-slug>/packets/` contains strictly `.md` `Task Packet` files (`XXXX-<slug>.md`), never executable scripts or log dumps.
  - **Machine-Dense English AI-to-AI Handoff**: Regardless of human consultation language (`en`, `th`, or `en-th`), all `.scratch/<task-slug>/plan.md` files, `packets/*.md` files, `docs/exp/` cross-machine handoffs, and trigger prompts MUST be written in **Machine-Dense English** (`en`) to cut subword token overhead (2-3.5x) and align directly with codebase identifiers and `CONTEXT.md`.
  - **Decision Context Lock**: Every cross-agent `plan.md` MUST record `Settled` choices, `Rejected (Do Not Re-Propose)` alternatives, and `Watchpoints` so downstream executors never re-litigate ruled-out designs.
  - **Anti-Cycle DAG & Max Block Depth = 2**: Packet dependencies MUST form a Directed Acyclic Graph. If a `blocked_by` chain exceeds depth 2, execution halts (`STATUS: BLOCKED`) and escalates back to `interactive` planning.
  - **Never Derail Workflow**: Mid-flight defects or missing helpers discovered outside the immediate step are queued as a new `packets/XXXX-<slug>.md` file (or escalated as `STATUS: BLOCKED` if outside `write_scope`) rather than derailing active packet verification.

## Directory Topology & State Machine

```text
.scratch/
├── tmp/                          # Task-agnostic throwaway scripts, release notes, and logs
├── worktrees/                    # Sandbox-safe isolated git worktrees for parallel tasks/waves
│   └── <slug>/
└── <task-slug>/                  # Branch-scoped workspace (1:1 with feat/<task-slug>)
    ├── plan.md                   # Swarm objective, Decision Context, target_runner, and wave manifest
    ├── packets/                  # Self-contained Task Packets (from .agents/templates/scratch/task-packet.md)
    │   ├── 0001-core-schema.done.md
    │   ├── 0002-token-parser.blocked.md
    │   └── 0003-cli-wiring.md
    └── tmp/                      # Branch-specific throwaway scripts, fixtures, and trace logs
```

### Zero-Token Filename Lifecycle Postfixes
The leading 4-digit zero-padded index (`XXXX-`) is immutable across lifecycle transitions:
- `[none]` (`.md`): **Ready / Pending** — active in wave queue for execution.
- `.blocked.md`: **Blocked** — awaiting prerequisite or out-of-scope resolution (`blocked_by` declared).
- `.done.md`: **Completed** — implemented within `write_scope` and verified (`verify_cmd` + `jarn-verify.sh` Exit `0`).
- `.deferred.md`: **Deferred** — postponed to a future branch/milestone and logged in root `TASK.md`.
- `.dropped.md`: **Dropped** — cancelled (YAGNI).

### Cross-Environment Handoff Transports (`,,h` vs `,,e`)
- **Shared Local Disk (`,,h` — `Gemini App` -> `agy`)**: Consultation agent writes `.scratch/<task-slug>/plan.md` + `packets/` directly in Machine-Dense English and emits a 1-line trigger (`resume .scratch/<task-slug>/plan.md` or `proceed .scratch/<task-slug>/plan.md`), leaving zero noise in Git history.
- **Disconnected Local Consultation (`,,h` — `Mobile/Web` -> `agy`)**: Consultation agent emits a single **Self-Hydrating English Handoff Block** instructing `agy` to materialize `.scratch/<task-slug>/plan.md` and `packets/` before editing source files.
- **Cross-Machine & Ephemeral Cloud Runner (`,,e` via Git `docs/exp/` or `,,h cloud`)**: For zero-`rsync` cross-machine handoffs (local workstation to rented Cloud VM or second machine), `,,e` writes Machine-Dense English context (`Evaluated Options`, `write_scope`, `verify_cmd`, `Next Action`) to `docs/exp/YYMM-<seq>-<slug>.md` on a non-`main` branch (`exp/<slug>` or `feat/<slug>`) so remote runners simply `git clone`/`git pull` and execute; delete the `docs/exp/` file via `git rm` once crystallized before merging to `main` (alternatively, `,,h cloud` packages `.scratch/<task-slug>/` packets for SSH/`rsync` dispatch).

## Interface & Data Contracts

### `plan.md` Frontmatter & Sections (`.agents/templates/scratch/plan.md`)
- **Required Frontmatter**: `title`, `status` (`in_progress` | `ready_for_handoff` | `done`), `task_slug`, `target_runner` (`gemini-direct` | `agy-interactive` | `agy-swarm` | `cloud-autonomous`), `profile` (`safe` | `fast`).
- **Required Sections**: `Decision Context (From Consult)` (`Settled`, `Rejected`, `Watchpoints`), `Parallel Waves` (disjoint `write_scope` per wave), and `Integration Verification`.

### `packets/XXXX-<slug>.md` Schema (`.agents/templates/scratch/task-packet.md`)
- **Required Frontmatter**: `id`, `mode` (`autonomous` | `interactive`), `profile` (`safe` | `fast`), `subsystem`, `branch`, `write_scope` (list of globs), `read_only` (list of paths), `verify_cmd`.
- **Optional Frontmatter**: `depends_on: []`, `blocked_by: []`.
- **Outputs**: Structured `Executor Return Contract` (`STATUS: PASS | BLOCKED`, `BRANCH`, `FILES_CHANGED`, `VERIFICATION`, `SPEC_PARITY`, `BLOCKER`) per `.agents/rules/jarn-gates.md`.

## Acceptance & Verification
- **Happy Path**: Writing `.scratch/<task-slug>/plan.md` and `packets/0001-*.md` produces zero entries in `git status --porcelain`, and blueprints in `.agents/templates/scratch/` match the schemas above.
- **Edge / Error Path**: Any loose scratch file placed in repository root appears in `git status --short` and fails review hygiene; non-English characters in `.agents/` fail `jarn-verify.sh --check-sizes`.
- **Automated Command**: Run `git diff --check`; MUST exit `0`.
