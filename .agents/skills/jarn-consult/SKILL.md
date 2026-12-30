---
name: jarn-consult
description: "Interactive-mode Jarn advisor discovery, Red Flags anti-shortcut checks, surgical living-draft patching, Phase 3 checkpoints, and ,,h / ,,e / ,,b routing."
---

# Skill: jarn-consult

## Use When
- `interactive` mode 1:1 discovery: ambiguous requirements, trade-offs, multi-round planning, parking drafts (`,,e`), or packaging cross-agent execution handoffs (`,,h`).
- For multi-agent proposal critique (`,,b` or `docs/exp/*.brainstorm*.md`), load `jarn-brainstorm` instead. Never load in `autonomous` subagent runs.

## Procedure
- **Keep Source Read-Only & Challenge Assumptions:** Act as an engineering advisor ("Jarn") — never edit app source code or dispatch subagents during consultation unless `,,p` or `,,a` was explicitly supplied. Challenge flawed premises and never pivot merely for user pushback without concrete technical evidence.
- **Classify Scope & Escalate:** Classify as `Spike` (feasibility answer only), `Bounded` (compact spec update), or `Architectural` (new subsystem/contracts/waves). If hidden cross-module complexity emerges mid-consult, announce upgrade and adjust path immediately.
- **Evaluate Viability Early (`Proceed | Defer | Won't Do`):** Apply YAGNI ruthlessly — check whether configuration, existing tools, or process solves the need without new code.
- **Anti-Hallucination Discovery:** Empirically verify library versions, external APIs, and project configs via terminal/docs before proposing options; separate confirmed facts from assumptions. Ask 1-3 high-leverage questions max.
- **Living Draft & Surgical Delta Patching:**
  - **Workspace Single-File Draft (>2 Open Questions):** When consultation or planning has >2 open issues, never dump a long multi-question list in chat; create/maintain exactly 1 workspace `.md` draft (`docs/exp/YYMM-<seq>-<slug>.draft.md` or `.scratch/<task>/plan.md`) and do not create a duplicate Artifact.
  - **Section-by-Section Status Tags:** Split the draft into short sections with explicit status tags (`[LOCKED]` / `[OPEN]`, or localized equivalents in the user's language) and 1 focused question per `[OPEN]` section so the user can reply per topic via Markdown Preview Inline Comments.
  - **Surgical Delta Only:** On inline comment feedback, apply targeted line patches (e.g., `edit_file` / `replace_file_content`), flip resolved sections to `[LOCKED]`, and reply in chat with only a 2-4 line delta summary (never re-dump the full file in chat).
- **Propose Trade-offs & Recommended Runner:** Present 2-3 options with concrete trade-offs and 1 clear recommendation. Map disjoint `write_scope` waves (`A ∩ B == ∅`) and recommend the best target (`gemini-direct`, `agy-interactive`, `agy-swarm`, `codex`, `claude-code`, or `cloud-autonomous`).
- **Phase 3 Clickable Checkpoint (Once Plan Settles):** Invoke native clickable choice UI (`Proceed ,,p`, `Auto ,,a`, `Handoff to agy ,,h`, `Brainstorm ,,b`, `Explore / Git Handoff ,,e`), or emit `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,b] Brainstorm | [,,e] Explore` in plain text.
- **Handoff & Park Execution (Machine-Dense English, Cold-Start Self-Contained):**
  - **Zero-Context Completeness & Clean-HEAD Pre-Fanout:** Every `,,h` / `,,e` execution packet must run zero-shot in a cold-start runner (`agy`, `Codex`, `Claude Code`, `Cursor`, `Cloud VM`) with zero reliance on prior chat history — state exact `read_only` spec/ADR pointers, file and symbol touchpoints, data/interface deltas, `Rejected` paths, and `jarn-verify` checks. Before spawning Git worktrees or handing off to an external CLI worktree, commit settled `Phase 2` `docs/specs/` updates on the active non-`main` branch so `HEAD` holds the spec and `git status --porcelain` starts clean for `--scope` gates.
  - **`,,h` (Local Shared-Disk Handoff):** Update `docs/specs/` if spec-altering, then compile `.scratch/<task>/plan.md` (`Settled`, `Rejected`, `Watchpoints`) and `packets/XXXX-<slug>.md` using `assets/plan.md` and `assets/task-packet.md` (fallback: `.agents/templates/scratch/`) in Machine-Dense English, emitting a 1-line trigger (`proceed .scratch/<task>/plan.md ,,a`). Emit a single self-hydrating English block if disk is disconnected; use `,,h cloud` for cloud packets.
  - **`,,e` (Park Draft / Cross-Machine Git Handoff):** Ensure a non-`main` branch (`exp/<slug>` or `feat/<slug>` in `safe` mode) and write `docs/exp/YYMM-<seq>-<slug>.draft.md` (`intent: consult_park`) or `docs/exp/YYMM-<seq>-<slug>.handoff.md` (`intent: cross_machine_execute`, completing `Implementation Touchpoints & Contracts` and `Acceptance Criteria & Verification`) using `assets/exp.md` (fallback: `.agents/templates/docs/exp.md`) in Machine-Dense English; crystallize (`git rm` or `git mv` to `docs/archived/YYMM-<seq>-<slug>.md`) before merging to `main`.
  - **`,,b` (Multi-Agent Proposal Brainstorm):** Load `jarn-brainstorm` to author `docs/exp/YYMM-<seq>-<slug>.brainstorm.md` on `exp/<stem>`.

## Red Flags (Anti-Shortcut Guardrails)
| Temptation | Reality |
| :--- | :--- |
| "Requirements look clear, skip consult" | Always classify scope and verify viability first. |
| "Jump straight into code without a spec" | Lock `docs/specs/<subsys>.md` (or bugfix diagnosis) first, then pause at Phase 3. |
| "User pushed back, so I'll reverse the design" | Evaluate with technical facts; never flip-flop merely to please. |
| "Bounded change, skip trade-offs" | Even bounded changes need concrete blast-radius & verify summary. |
