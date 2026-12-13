---
title: "[Subsystem Name]"
status: active
owner: "[subsystem-slug]"
tags: [spec]
synapses: ["CONTEXT.md"]
---

# Spec: [Subsystem Name]

- **Last Verified**: [YYYY-MM-DD]

## Domain Vocabulary
- **Canonical Terms**: [Exact terms from `CONTEXT.md` used in this subsystem]
- **Forbidden Synonyms**: [Ambiguous or prohibited alternative terms]

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `src/<subsystem>/**`, `tests/<subsystem>/**`, `docs/specs/<subsystem>.md`
- **`read_only`**: `src/shared/**`, `docs/adr/*.md`
- **Inbound Callers**: [Controllers, CLI commands, workers, or external callers invoking this subsystem]
- **Outbound Dependencies**: [Databases, queues, caches, libraries, or downstream modules called]
- **`interface_contract`**: [API routes / exported functions / events / DB tables]
- **`verify_cmd`**: `<project-native test & lint command for this subsystem>`

## Scope & Domain Rules
- **Purpose**: [1-2 line responsibility boundary]
- **Invariants**:
  - [Deterministic business rule, formula, or validation constraint]
  - [Null, boundary, concurrency, or idempotency edge-case rule]

## State Machine / Flow (if applicable)
- **States & Transitions**: `Init` -> `Active` -> `Done` | `Failed`
- **Failure / Rollback**: [Expected recovery and rollback behavior]

## Interface & Data Contracts (Data-First — Lock Before Coding)
- **Inputs**: [Schemas, types, required fields, bounds, defaults]
- **Outputs**: [Return schema, status codes, emitted events]
- **Errors**: [Structured error codes and fault conditions]
- **Storage**: [Tables, columns, migrations, indexes, or cache keys]

## Acceptance & Verification
- **Happy Path**: [Observable assertion under valid inputs]
- **Edge / Error Path**: [Observable rejection or fallback under invalid/fault inputs]
- **Automated Command**: Run `verify_cmd`; MUST exit `0`.
