---
trigger: on_demand
description: "Naming conventions for config keys, compound words, path slugs, docs/exp monotonic sequences, brainstorm namespaces, and zero-token status postfixes."
---

# Jarn v2 Naming & Taxonomy Standards

## Configuration Naming Principles
- **Nested Path Notation:** Config objects act as a category path, never a natural-language sentence.
  - Bad: `CONFIG.WORKER.RUN_CLEANUP_EVERY_MS` | Good: `CONFIG.WORKER.CLEANUP_INTERVAL_MS`
- **`[NOUN]_[MODIFIER]_[UNIT]` Order:** Place topic noun before modifier and unit so related keys sort together without unit ambiguity.
  - Bad: `MAX_TIMEOUT_MS` | Good: `TIMEOUT_MAX_MS`, `INACTIVITY_DAYS`, `RETRY_LIMIT_COUNT`
- **`.env` Prefix Parity:** Flat `.env` keys MUST mirror nested config hierarchy (`DATABASE_POOL_SIZE` -> `CONFIG.DATABASE.POOL_SIZE`).
- **Compound Words as Single Identity:** Never split single-concept compound nouns with `_`.
  - Bad: `AUTO_START_DELAY_MS`, `WEB_SOCKET_PORT`, `FILE_NAME`
  - Good: `AUTOSTART_DELAY_MS`, `WEBSOCKET_PORT`, `FILENAME`

## Slug & Document Path Notation
- **Hierarchical Path Slugs:** Filenames, specs, ADRs, howtos, and Git branches use lowercase `kebab-case` (`[a-z0-9-]`, 2-5 words, zero dots or filler like `the`/`how-to`) structured as `[domain]-[subtopic]-[detail]`.
  - Bad: `how-to-login-with-google.md` | Good: `auth-oauth-google.md`, `db-timeout-retry.md`
- **Exploration & Brainstorm Sequence Invariants (`docs/exp/YYMM-<seq>-<slug>.<intent>.md`):**
  - **Monthly Reset & Monotonic:** `<seq>` resets to `1` (or `01`) each calendar month and strictly increments (`max(seq) + 1`). Never reuse retired, cancelled, or deleted IDs.
  - **Active Intent & Brainstorm Namespace:** Omit redundant `exp-` prefix from filenames (`2612-01-shadow-merge.draft.md`, not `exp-2612-01-...`). Suffix active `docs/exp/` roots with `.draft.md` (1:1 parked draft), `.handoff.md` (cross-machine packet), or `.brainstorm.md` (multi-agent brainstorm task); nest brainstorm child artifacts under `<stem>.brainstorm.<step>.md` (`r1-review-<agent>`, `r2-critique-<agent>`, `r<N>-focus-<agent>`, `synthesis`) so the entire brainstorm family groups together in ASCII order.

## Document ID & Taxonomy Dictionary
| Domain | Directory | Filename Format | YAML `id` | Reference |
| :--- | :--- | :--- | :--- | :--- |
| Architectural Decisions | `docs/adr/` | `XXXX-<slug>.md` | `adr-XXXX` | `adr-0012` |
| Explorations / Handoffs | `docs/exp/` | `YYMM-<seq>-<slug>.{draft,handoff}.md` | `exp-YYMM-<seq>` | `exp-2612-01` |
| Brainstorm Task & Rounds | `docs/exp/` | `YYMM-<seq>-<slug>.brainstorm[.<step>].md` | `exp-YYMM-<seq>` | `exp-2612-01` |
| Archived Explorations | `docs/archived/` | `YYMM-<seq>-<slug>.md` (or `<slug>.md`) | `exp-YYMM-<seq>` | `archived/2612-01-<slug>` |
| How-to Guides & Wiki | `docs/howto/` | `<slug>.md` | `<slug>` | `howto/local-setup` |
| Swarm Task Packets | `.scratch/<task>/packets/` | `XXXX-<slug>.md` | `packet-XXXX` | `packet-0001` |
| Living Specifications | `docs/specs/` | `<subsystem>.md` | `<subsystem>` | `spec/auth` |
| Architecture Deep-Dives | `docs/architecture/` | `<topic>.md` | `<topic>` | `arch/topology` |
| Design Specifications | `docs/design/` | `<topic>.md` | `<topic>` | `design/buttons` |

## Domain & Intent-Based Naming
- **Ubiquitous Language:** Match `CONTEXT.md` exact canonical terms across DB columns, API fields, and types (honoring `Permitted Synonyms` scopes and rejecting `Avoid` terms); define new domain terms in `CONTEXT.md` during planning before naming code symbols.
- **Intent over Generic Placeholders:** Ban `data`, `temp`, `helper`, `manager`, `process`, `misc`, `stuff`. Name shared utilities by exact technical role (`id-generator`, `date-utils`).
- **Stateless Utility Separation:** `pkg/utils/` or `shared/` helpers MUST stay stateless and technical (zero domain rules or DB access).
- **Boolean Predicates:** Prefix booleans with `is_`, `has_`, `can_`, `should_`.

## Zero-Token Status Dictionary
Keep leading sequence prefixes immutable when transitioning filename postfixes (filter via `ls` before reading bodies):
- `[none]` (`.md`): Active spec/ADR/howto, ready `Task Packet`, or sealed `docs/archived/` record.
- `.done.md` | `.blocked.md` | `.deferred.md` | `.dropped.md`: Swarm Task Packet lifecycle states (Orchestrator transitions only).
- `.superseded.md` | `.deprecated.md` | `.rejected.md`: ADR lifecycle states (preserve historical rationale).
- `.draft.md` | `.handoff.md` | `.brainstorm.md` (+ `.brainstorm.{r1-review-*,r2-critique-*,r*-focus-*,synthesis}.md`): Active `docs/exp/` working states; MUST crystallize (`git rm` or `git mv` to `docs/archived/YYMM-<seq>-<slug>.md` with `crystallization.resolved_to`) before merging to `main`.
