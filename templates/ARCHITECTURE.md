# System Architecture

## Overview
High-level system topology, module boundaries, and design principles.

## Architectural Principles
- **Data-First & Contract-First Design**: Lock data schemas, core types, and interface contracts in `docs/specs/<subsystem>.md` before implementation.
- **Parallel-by-Contract**: Isolate subsystems with disjoint `write_scope` (`write_scope(A) ∩ write_scope(B) == ∅`) so multiple engineers or AI subagents can execute concurrently without collisions.
- **Domain Isolation**: Keep pure domain logic independent of HTTP, DB, or UI frameworks.
- **Automated Verification**: Every subsystem defines a deterministic `verify_cmd` proving correctness (Exit Code `0`).

## Subsystems
Mirror the Subsystem Ownership Registry in [AGENTS.md](AGENTS.md):
- `<subsystem>`: Brief responsibility and link to `docs/specs/<subsystem>.md`.

## Deep-Dive Documentation
See [docs/README.md](docs/README.md):
- `docs/specs/` — Scoped Subsystem Specs & Ownership/Blast-Radius Matrix
- `docs/adr/` — Lightweight ADRs (`Do-Not-Undo Invariants`)
- `docs/howto/` — Setup guides and operational runbooks
- `docs/exp/` & `docs/archived/` — Active multi-agent brainstorms (`.brainstorm.md` / `,,b`), solo drafts/handoffs (`,,e`), and preserved historical research
