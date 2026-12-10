# System Architecture

## Overview
High-level system topology, module boundaries, and design principles.

## Architectural Principles
- **Contract-First Design**: Lock data schemas and interface contracts in `docs/specs/<subsystem>.md` before implementation.
- **Parallel-by-Contract**: Isolate subsystems with disjoint `write_scope` so multiple engineers or AI subagents can work concurrently without collisions.
- **Domain Isolation**: Keep pure domain logic independent of HTTP, DB, or UI frameworks.
- **Automated Verification**: Every subsystem defines a deterministic `verify_cmd` proving correctness (Exit Code 0).

## Subsystems
Mirror the Subsystem Ownership Registry in [AGENTS.md](AGENTS.md):
- `<subsystem>`: Brief responsibility and link to `docs/specs/<subsystem>.md`.

## Deep-Dive Documentation
See [docs/README.md](docs/README.md):
- `docs/specs/` — Scoped Subsystem Specs & Ownership Matrix
- `docs/adr/` — Lightweight ADRs (`Do-Not-Undo Invariants`)
- `docs/howto/` — Setup guides and operational runbooks
