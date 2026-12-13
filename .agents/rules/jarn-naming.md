---
trigger: on_demand
description: "Naming conventions for config keys, compound words, path slugs, docs/exp monotonic sequences, domain alignment, and zero-token status postfixes."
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
- **Hierarchical Path Slugs:** Filenames, specs, ADRs, howtos, and Git branches use lowercase `kebab-case` (`[a-z0-9-]`, 2-5 words, zero filler like `the`/`how-to`) structured as `[domain]-[subtopic]-[detail]`.
  - Bad: `how-to-login-with-google.md` | Good: `auth-oauth-google.md`, `db-timeout-retry.md`
- **Exploration Sequence Invariants (`docs/exp/YYMM-<seq>-<slug>.md`):**
  - **Monthly Reset & Monotonic:** `<seq>` resets to `1` each calendar month and strictly increments (`max(seq) + 1`). Never reuse retired, cancelled, or deleted IDs.
  - **Slug Decoupling & DRY Hygiene:** Slugs may be refined without changing `<seq>` or YAML `id`; omit redundant `exp-` prefix from filename (`docs/exp/2612-1-shadow-merge.md`, not `docs/exp/exp-2612-1-...`).

## Document ID & Taxonomy Dictionary
| Domain | Directory | Filename Format | YAML `id` | Reference |
| :--- | :--- | :--- | :--- | :--- |
| Architectural Decisions | `docs/adr/` | `XXXX-<slug>.md` | `adr-XXXX` | `adr-0012` |
| Explorations / Git Handoffs | `docs/exp/` | `YYMM-<seq>-<slug>.md` | `exp-YYMM-<seq>` | `exp-2612-1` |
| Archived Explorations | `docs/archived/` | `<slug>.md` | `exp-YYMM-<seq>` | `archived/<slug>` |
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
Keep the leading `XXXX-` prefix immutable when transitioning filename postfixes (filter via `ls` before reading bodies):
- `[none]` (`.md`): Active / accepted / ready in wave queue.
- `.done.md` | `.blocked.md` | `.deferred.md` | `.dropped.md`: Swarm Task Packet lifecycle states (Orchestrator transitions only).
- `.superseded.md` | `.deprecated.md` | `.rejected.md`: ADR lifecycle states (preserve historical rationale).
- `docs/archived/<slug>.md`: Frozen `docs/exp/` records holding valuable benchmarks or historical reasoning (`crystallization.resolved_to` required).
