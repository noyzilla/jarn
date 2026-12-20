# Documentation Index & Taxonomy (Jarn v2)

Keep documentation lean, current, and scoped for both humans and AI agents. Only create directories you actually use.

## Core Directories

- **`docs/specs/` (WHAT + OWNERSHIP — Scoped Subsystem Specs)**:
  - Living source of truth per subsystem (`docs/specs/<subsystem>.md`).
  - Declares `Domain Vocabulary`, `write_scope`, `read_only`, `Inbound Callers`, `Outbound Dependencies`, `interface_contract`, invariants, and `verify_cmd` so Orchestrators can dispatch parallel subagents safely without file collisions.
  - Updated in lockstep with spec-altering code changes; never create transient task files here (use `.scratch/`).

- **`docs/adr/` (WHY + DO-NOT-UNDO — Lightweight ADRs)**:
  - Strategic cross-subsystem decisions (`XXXX-<slug>.md`) with **Do-Not-Undo Invariants** and explicit positive/negative consequences (`origin_exp` set when distilled from a brainstorm/exploration).
  - Zero-token status postfixes: `.superseded.md`, `.deprecated.md`, `.rejected.md`. Agents skip suffixed files by filename alone.

- **`docs/howto/` (HOW — Runbooks & Presets)**:
  - Actionable operational procedures, setup guides, and stack presets (`<slug>.md`).

- **`docs/exp/` & `docs/archived/` (BRAINSTORMS, DRAFTS, GIT HANDOFFS & PRESERVED RESEARCH)**:
  - Active `docs/exp/` files carry explicit intent postfixes on non-`main` branches:
    - `docs/exp/YYMM-<seq>-<slug>.brainstorm.md`: Self-driving Multi-Agent Brainstorm Task Spec (`,,b` / `jarn-brainstorm`) with nested round/synthesis files (`<stem>.brainstorm.{r1-review-<agent>,r2-critique-<agent>,r<N>-focus-<agent>,synthesis}.md`).
    - `docs/exp/YYMM-<seq>-<slug>.draft.md`: Solo mid-consultation parked draft (`,,e` / `jarn-consult`).
    - `docs/exp/YYMM-<seq>-<slug>.handoff.md`: Zero-`rsync` cross-machine / Cloud VM execution packet (`,,e`).
  - Before merging to `main` (`jarn-verify --pre-merge`): crystallize settled contracts into `docs/specs/` (and cross-cutting locks into `docs/adr/`), `git rm` temporary `.draft.md`, `.handoff.md`, and `.brainstorm.*.md` files, and move records holding valuable benchmarks or `Owner Decision Log` dissent history to `docs/archived/YYMM-<seq>-<slug>.md` with `crystallization.resolved_to` set in YAML frontmatter (Non-Subtractive Principle).

## Identifier & Zero-Token Status Dictionary

| Domain | Path Pattern | Inactive / Terminal State |
| :--- | :--- | :--- |
| **Subsystem Specs** | `docs/specs/<subsystem>.md` | None (updated in place) |
| **ADRs** | `docs/adr/XXXX-<slug>.md` | `.superseded.md`, `.deprecated.md`, `.rejected.md` |
| **How-to Guides** | `docs/howto/<slug>.md` | None |
| **Brainstorm Tasks** | `docs/exp/YYMM-<seq>-<slug>.brainstorm[.<step>].md` | Close `*.brainstorm.*.md` (`git rm`) & move root to `docs/archived/YYMM-<seq>-<slug>.md` (`resolved_to`) |
| **Explorations / Handoffs** | `docs/exp/YYMM-<seq>-<slug>.{draft,handoff}.md` | `git rm` or move to `docs/archived/YYMM-<seq>-<slug>.md` (`resolved_to`) |
| **Swarm Task Packets** | `.scratch/<task>/packets/XXXX-<slug>.md` | `.done.md`, `.blocked.md`, `.deferred.md`, `.dropped.md` |

## Anti-Drift Rules
- **Targeted Loading:** Subagents read ONLY their assigned `docs/specs/<subsystem>.md` and active (unsuffixed) ADRs referenced in `synapses` (keep `docs/archived/` out of `Spec` `synapses` to preserve lean L1 loading).
- **No Ad-Hoc Horizontal Folders:** Do not split into `docs/api/`, `docs/db/`, `docs/domain/`; consolidate each subsystem in `docs/specs/<subsystem>.md`.
- **Optional UI Docs:** Create `docs/design/` only for projects with a graphical UI (template: `.agents/templates/docs/design.md`); never inject UI docs into headless CLI/backend repos.
