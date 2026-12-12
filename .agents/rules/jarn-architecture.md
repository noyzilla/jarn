---
trigger: on_demand
description: "Contract-first design, disjoint subsystem ownership, and lightweight documentation topology."
---

# Jarn v2 Architecture Standards

## Core Design Principles
- **Contract-First:** Lock data schemas, types, and interface boundaries in `docs/specs/<subsystem>.md` before parallel implementation.
- **Parallel-by-Contract:** Decompose work into subsystems with disjoint `write_scope`. Concurrent subagents require `write_scope(A) ∩ write_scope(B) == ∅`.
- **Domain Isolation:** Keep pure domain logic decoupled from HTTP/DB/UI frameworks so unit tests run fast without infra mocks.
- **Explicit State Machines:** Model complex lifecycles with explicit states rather than overlapping boolean flags.
- **Config vs Constants:** `.env`/config is only for operator-tunable values; internal constants live in code.

## Subsystem Ownership Contract (`docs/specs/<subsystem>.md`)
Every subsystem spec MUST define:
- `write_scope`: Exact paths/globs a subagent for this subsystem may mutate.
- `read_only`: External contracts/deps the subagent may read but must not edit.
- `interface_contract`: Inputs, outputs, errors, and events crossing subsystem boundaries.
- `verify_cmd`: Project-native command(s) proving subsystem correctness (Exit 0).

## Documentation Topology
- Keep root docs (`AGENTS.md`, `ARCHITECTURE.md`, `CONTEXT.md`, `TASK.md`) lean.
- `docs/specs/<subsystem>.md` = current system truth + ownership matrix.
- `docs/adr/XXXX-<slug>.md` = macro decisions + `Do-Not-Undo Invariants`.
- `docs/howto/<slug>.md` = operational runbooks and stack presets.
- `docs/exp/YYMM-<seq>-<slug>.md` = git-tracked unfinished explorations (`,,e`) and cross-machine Git handoffs; crystallize into `docs/specs/` or `docs/adr/` and `git rm` before merging to `main`.
- `.scratch/<task>/` = git-ignored local task plans, `Task Packet` waves (`,,h`), and throwaway `tmp/` artifacts.
- Two-Pass Migration: When replacing a shared interface, add new + migrate callers first; delete legacy in a follow-up commit.
