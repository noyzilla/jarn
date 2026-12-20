# Reference: Parallel Orchestrator Dispatch

Load ONLY when an Orchestrator dispatches parallel brainstorm reviewer workers (via Bridge or Subagents).

## Worker Contract
- Each worker receives one explicit `<agent>` slot and `<step>` (`r1-review`, `r2-critique`, or `r<N>-focus`).
- Workers write ONLY `docs/exp/<stem>.brainstorm.<step>-<agent>.md` and `.scratch/tmp/<exp-id>/<step>/` with **zero Git write commands** (`commit`, `checkout`, `merge`, `stash`, `reset`).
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
