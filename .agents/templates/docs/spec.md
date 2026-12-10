---
title: "[Subsystem Name]"
status: active
owner: "[subsystem-slug]"
tags: [spec]
synapses: ["CONTEXT.md"]
---

# Spec: [Subsystem Name]

- **Last Verified**: [YYYY-MM-DD]

## Ownership Matrix (Swarm Contract)
- **`write_scope`**: `src/<subsystem>/**`, `tests/<subsystem>/**`, `docs/specs/<subsystem>.md`
- **`read_only`**: `src/shared/**`, `docs/adr/*.md`
- **`interface_contract`**: [API routes / exported functions / events / DB tables]
- **`verify_cmd`**: `<project-native test & lint command for this subsystem>`

## Scope & Domain Rules
- **Purpose**: [1-2 line responsibility boundary]
- **Invariants**:
  - [Deterministic business rule or constraint]
  - [Validation / edge-case invariant]

## State Machine / Flow (if applicable)
- States: `Init` -> `Active` -> `Done` | `Failed`
- Failure / Rollback: [Expected recovery behavior]

## Interface & Data Contracts
- **Inputs**: [Types, required fields, bounds]
- **Outputs**: [Return schema, status codes, emitted events]
- **Errors**: [Error codes and failure conditions]
- **Storage**: [Tables, migrations, or cache keys]

## Acceptance & Verification
- **Happy Path**: [Observable assertion]
- **Edge / Error Path**: [Observable rejection / fallback]
- **Automated Command**: Run `verify_cmd` above; MUST exit `0`.
