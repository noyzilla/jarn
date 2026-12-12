# Documentation Index & Taxonomy (Jarn v2)

Keep documentation lean, current, and scoped for both humans and AI agents. Only create directories you actually use.

## Core Directories

- **`docs/specs/` (WHAT + OWNERSHIP — Scoped Subsystem Specs)**:
  - Living source of truth per subsystem (`docs/specs/<subsystem>.md`).
  - Declares `write_scope`, `read_only`, `interface_contract`, invariants, and `verify_cmd` so Orchestrators can dispatch parallel subagents safely without file collisions.
  - Updated in lockstep with spec-altering code changes; never create transient task files here (use `.scratch/`).

- **`docs/adr/` (WHY + DO-NOT-UNDO — Lightweight ADRs)**:
  - Strategic decisions (`XXXX-<slug>.md`) with an explicit **Do-Not-Undo Invariants** section so stateless subagents never refactor away settled choices.
  - Zero-token status postfixes: `.superseded.md`, `.deprecated.md`, `.rejected.md`. Agents skip suffixed files by filename alone.

- **`docs/howto/` (HOW — Runbooks & Presets)**:
  - Actionable operational procedures, setup guides, and stack presets (`<slug>.md`).

- **`docs/exp/` (SPIKES & GIT HANDOFFS — Explorations & Cross-Machine Context)**:
  - Git-tracked Machine-Dense English notes (`YYMM-<seq>-<slug>.md`) for mid-consultation parking (`,,e`) or zero-`rsync` cross-machine / Cloud VM handoffs on non-`main` branches; crystallize into `docs/specs/` or `docs/adr/` and `git rm` before merging to `main`.

## Identifier & Zero-Token Status Dictionary

| Domain | Path Pattern | Inactive Postfixes |
| :--- | :--- | :--- |
| **Subsystem Specs** | `docs/specs/<subsystem>.md` | None (updated in place) |
| **ADRs** | `docs/adr/XXXX-<slug>.md` | `.superseded.md`, `.deprecated.md`, `.rejected.md` |
| **How-to Guides** | `docs/howto/<slug>.md` | None |
| **Explorations** | `docs/exp/YYMM-<seq>-<slug>.md` | Delete or archive once resolved |
| **Swarm Task Packets** | `.scratch/<task>/packets/XXXX-<slug>.md` | `.done.md`, `.blocked.md`, `.deferred.md`, `.dropped.md` |

## Anti-Drift Rules
- **Targeted Loading:** Subagents read ONLY their assigned `docs/specs/<subsystem>.md` and active (unsuffixed) ADRs referenced in `synapses`.
- **No Ad-Hoc Horizontal Folders:** Do not split into `docs/api/`, `docs/db/`, `docs/domain/`; consolidate each subsystem in `docs/specs/<subsystem>.md`.
- **Optional UI Docs:** Create `docs/design/` only for projects with a graphical UI (template: `.agents/templates/docs/design.md`).
