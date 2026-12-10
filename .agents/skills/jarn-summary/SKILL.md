---
name: jarn-summary
description: "Interactive-mode synthesizer of agreed scope, active specs, task packet status, open decisions, and next actions."
---

# Skill: jarn-summary

## Use When
- `interactive` mode only: user asks to summarize current scope, task state, or next steps after discussion.
- Never load in `autonomous` subagent runs.

## Procedure
1. **Gather State:** Check recent conversation agreements, touched `docs/specs/`, `.scratch/<task>/plan.md` & `packets/` (or root `TASK.md`), and `git status -sb`.
2. **Emit Concise Digest (zero emojis):**
   - **Agreed Scope:** Confirmed requirements, revisions, and target `docs/specs/` files.
   - **Task / Wave Status:** Completed (`[x]`), In Progress (`[/]`), Pending (`[ ]`), or `BLOCKED` packets.
   - **Open Decisions:** Unresolved trade-offs or blockers needing human input.
   - **Next Action:** Single concrete next step or explicit directive needed to proceed/dispatch.
