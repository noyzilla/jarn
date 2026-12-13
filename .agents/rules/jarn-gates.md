---
trigger: on_demand
description: "4-role swarm model (Orchestrator/Boost/Worker/Reviewer), pre-completion gates, No AI Slop, Unbounded Deletion guard, and return contracts."
---

# Jarn v2 Automated Verification Gates

## 4-Role Swarm Model & Chain-of-Command
- **Planner / Orchestrator (Root Agent):** Aligns scope (`interactive`), authors `docs/specs/` and `.scratch/<task>/plan.md` + `packets/XXXX-<slug>.md`, and holds **sole authority** for Git writes (`commit`, `checkout`, `merge`) and transitioning packets to `.done.md`/`.blocked.md`.
- **Boost / Scout Subagent:** Strictly Source Read-Only solver/researcher (throwaways isolated in `.scratch/<task>/tmp/<agent-id>/`), zero Git write commands, reports findings upward.
- **Worker / Executor Subagent:** Runs `autonomous` inside assigned `write_scope`, runs `verify_cmd` to Exit 0, NEVER runs Git write commands or renames `.done.md`, and reports `Executor Return Contract` upward.
- **Reviewer / Auditor:** Independent human or AI reviewer running `jarn-review` + `jarn-verify.sh`, emitting `APPROVE` or `REQUEST_CHANGES`. Irreversible destructive ops (DB drop, `force-push`, bulk/recursive source deletion) require explicit human sign-off.

## Pre-Completion Gate (Machine-Verifiable)
- **Branch & Mode Gate (`safe`):** Active branch != `main` (except `chore(release)`).
- **Scope, Dependency & No-Slop Gate:** Every touched path (including `git mv` origin/dest) matches `write_scope`; zero unrequested flags/shims, zero unapproved dependencies, and zero speculative scaffolding or dead unconnected helpers (`No AI Slop`).
- **Automated Test & Lint Gate:** Subsystem `verify_cmd` exits 0 (never run checks for untouched stacks).
- **Hygiene & Safety Gate:** `git diff --check` exits 0; zero `.env`/private key/credential leaks; zero unbounded source deletions; zero emojis; zero loose root or `.scratch/` files.
- **Code-Spec Parity & ADR Lock:** Spec-altering updates `docs/specs/<subsystem>.md`; bugfixes leave spec unchanged + add regression test + record 4-part logbook in `fix:` commit; zero `Do-Not-Undo Invariants` violations.

## Executor Return Contract (`autonomous`)
```text
STATUS: PASS | BLOCKED
BRANCH: <branch-or-worktree>
FILES_CHANGED: <project-relative paths>
VERIFICATION: <exact command> -> EXIT <code (0)>
SPEC_PARITY: updated | unchanged (conforming) | n/a (fast)
DISCOVERED: <none | out-of-scope defects or follow-ups for Orchestrator>
BLOCKER: <none | exact reason>
```

## Reviewer Verdict Contract (Human or AI)
```text
VERDICT: APPROVE | REQUEST_CHANGES
GATES: PASS | FAIL (<exact command & exit code>)
SCOPE_PARITY: ok | violation (<details>)
ACTION_ITEMS: <none | concrete fixes for Executor loop>
```
