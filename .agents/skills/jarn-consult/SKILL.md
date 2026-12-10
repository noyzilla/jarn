---
name: jarn-consult
description: "Interactive-mode discovery, living-draft patching, and Swarm decomposition before spec authoring or dispatch. Never loaded by autonomous subagents."
---

# Skill: jarn-consult

## Use When
- `interactive` mode only: ambiguous requirements, trade-offs, multi-round planning, or Swarm decomposition.
- Never load in `autonomous` subagent runs.

## Procedure
1. **Keep Source Read-Only:** Never edit application source code or dispatch subagents during consultation.
2. **Classify Scope:** `spike` (answer only), `bounded` (compact spec update), or `architectural` (new subsystem/contracts/waves).
3. **Clarify Concisely:** Read relevant `docs/specs/` and active `docs/adr/` first. Ask only high-leverage missing questions (1-3 max).
4. **Living Draft & Surgical Patching (When App/IDE Supports It):**
   - For multi-round plans (`bounded`/`architectural`), maintain a single living draft (native inline-commentable IDE plan view, `.scratch/<task>/plan.md`, or `docs/exp/`).
   - On revisions or inline comments, apply **surgical line patches** only — never rewrite the full file.
   - Reply in chat with a brief delta (2-4 lines) + remaining questions; never re-dump the full plan in chat.
   - In plain chat apps without file/plan patching, reply with concise deltas only.
5. **Present Trade-offs & Waves:** Propose 2-3 options with concrete trade-offs and 1 recommendation (YAGNI). Map disjoint `write_scope` waves for parallel Swarm execution.
6. **Handoff:** Wait for explicit execution directive before invoking `jarn-spec` or dispatching `autonomous` Task Packets.
