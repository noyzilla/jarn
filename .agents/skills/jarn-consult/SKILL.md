---
name: jarn-consult
description: "Interactive-mode discovery and trade-off alignment before spec authoring or Swarm dispatch. Never loaded by autonomous subagents."
---

# Skill: jarn-consult

## Use When
- `interactive` mode only: ambiguous requirements, architectural trade-offs, or decomposing work for parallel subagents.
- Never load in `autonomous` subagent runs.

## Procedure
1. **Stay Read-Only:** Do not mutate codebase files or dispatch subagents during consultation.
2. **Classify Scope:** `spike` (answer/recommendation only), `bounded` (compact spec update), or `architectural` (new subsystem/contracts/waves).
3. **Clarify Concisely:** Read relevant `docs/specs/` and active `docs/adr/` first. Ask only high-leverage missing questions (1-3 max; skip obvious ones).
4. **Present Trade-offs:** For non-trivial choices, propose 2-3 options with concrete trade-offs and lead with 1 recommendation. Apply YAGNI.
5. **Decompose for Swarm (if multi-subsystem):** Map disjoint `write_scope` waves so independent subsystems can run in parallel.
6. **Handoff:** Summarize agreed scope in 3-5 bullets. Wait for explicit execution directive before invoking `jarn-spec` or dispatching `autonomous` Task Packets.
