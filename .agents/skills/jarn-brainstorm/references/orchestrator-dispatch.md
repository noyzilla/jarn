# Reference: Parallel Orchestrator Dispatch

Load ONLY when an Orchestrator dispatches parallel brainstorm reviewer workers (via external Bridge or in-harness multi-model Subagents).

## Pre-Dispatch Picker Gate
- Unless the user already named explicit reviewer IDs or target harness in the prompt, ask with a clickable multi-select picker BEFORE spawning any worker:
  - In-harness fresh-context subagents (e.g. `agy/gemini-carbon-high`, `agy/gemini-helium-high`, `agy/claude-opus-high`)
  - External agents / Bridge (e.g. `codex/gpt-5-high`, `ollama/qwen3-32b`)
  - Manual only (leave `<stem>.brainstorm.md` ready for manual runs)
- Commit any Owner updates to `brainstorm.reviewers` or proposal constraints in `<stem>.brainstorm.md` BEFORE spawning so every worker sees the identical baseline.

## Fresh-Context Isolation & Slug Contract
- Spawn each reviewer with **fresh context** (blank slate). Pass ONLY the `<stem>.brainstorm.md` path, `target_spec`, allowed prior-round paths (`< r<N>`), and target code paths. NEVER paste parent-chat summaries or conclusions into the worker prompt.
- Format canonical IDs as `<harness>/<model-family>[-<tier>]` (always include `<model-family>` to track same-family vs cross-family consensus). Append `#<n>` only for repeated same-model draws.
- Derive `<slug>` for filenames by replacing `/` with `--` (and `#` with `-`), e.g. `agy/gemini-carbon-high` -> `docs/exp/<stem>.brainstorm.<step>-agy--gemini-carbon-high.md`.

## Worker Contract
- Each worker receives one explicit `<agent>` ID, `<slug>`, and `<step>` (`r1-review`, `r2-critique`, or `r<N>-focus`).
- Workers write ONLY `docs/exp/<stem>.brainstorm.<step>-<slug>.md` and `.scratch/tmp/<exp-id>/<step>/` with **zero Git write commands** (`commit`, `checkout`, `merge`, `stash`, `reset`).
- Workers must return:

```text
ROUND_STATUS: PASS | BLOCKED
ROUND_FILE: docs/exp/<stem>.brainstorm.<step>-<agent>.md
NEW_EVIDENCE: true | false
CONTESTED_IDS: <comma-separated IDs or none>
BLOCKER: <none | exact reason>
```

## Orchestrator Authority
- Verify all returned `ROUND_FILE` paths via `jarn-verify --scope`.
- Commit the completed wave once (never let child workers commit).
- Enforce **Zero-Delta Stop**: if every worker in the round returns `NEW_EVIDENCE: false` or `round == max_rounds`, skip further rounds, follow `references/synthesis.md`, and pause at **Owner Decision**.
