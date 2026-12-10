---
title: "[Task Name] Swarm Plan"
status: in_progress
task_slug: "[task-slug]"
profile: safe
---

# Swarm Plan: [Task Name]

- **Objective**: [Concrete outcome and out-of-scope boundary]
- **Integration Branch**: `feat/[task-slug]`

## Parallel Waves (Disjoint `write_scope` Required per Wave)

### Wave 1 (Parallel)
- [ ] `packets/0001-<sub-a>.md` — `write_scope: src/a/**`
- [ ] `packets/0002-<sub-b>.md` — `write_scope: src/b/**`

### Wave 2 (Depends on Wave 1)
- [ ] `packets/0003-<integration>.md` — `write_scope: src/api/**` (depends: 0001, 0002)

## Integration Verification
```sh
# Cross-subsystem integration/contract command run by Orchestrator after merging waves
```
