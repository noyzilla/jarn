---
trigger: on_demand
description: "Contract-first design, Strict Spec Adherence (No Spec No Code), Config Hierarchy, Mirror Index, UI verification, and Two-Pass migration."
---

# Jarn v2 Architecture Standards

## Core Design & Strict Spec Adherence
- **Contract-First:** Lock data schemas, types, and interface boundaries in `docs/specs/<subsystem>.md` before implementation.
- **Strict Spec Adherence (`No Spec, No Code`) & Dependency Gate:** Never invent unrequested CLI flags, config keys, aliases, or fallback shims, and never add third-party dependencies without explicit spec/human approval.
- **Parallel-by-Contract:** Decompose work into subsystems with disjoint `write_scope`. Concurrent subagents require `write_scope(A) ∩ write_scope(B) == ∅`.
- **Domain Isolation:** Keep pure domain logic (`src/domain/`) decoupled from HTTP/DB/UI frameworks for fast unit testing.
- **Explicit State Machines:** Model complex lifecycles with explicit states (`Draft -> Active -> Done`) rather than overlapping boolean flags.

## Configuration Hierarchy
- **Global vs. Scoped Placement:** System-wide settings reside at root (`CONFIG.PORT`, `CONFIG.DEBUG`); domain settings stay scoped (`CONFIG.DATABASE.POOL_SIZE`, `CONFIG.CACHE.TTL_SECONDS`).
- **Config vs. Internal Constants:** `.env`/config holds operator-tunable environment values only; internal constants (folder names, cache key prefixes) stay hardcoded in the lowest applicable layer.

## Subsystem Ownership & Verification
- Every `docs/specs/<subsystem>.md` MUST define `write_scope`, `read_only`, `interface_contract`, and `verify_cmd`.
- **Ecosystem-Native Lifecycle & UI Visual Verification:** Use language-native `Setup`, `Build`, `Test`, `Lint`, and `Dev` commands; frontend/UI changes require E2E tests or empirical Browser Visual Verification in addition to build/unit checks.
- **Two-Pass Migration:** When replacing a shared interface, introduce the new path + migrate callers first; delete legacy in a follow-up commit.

## Mirror Index Pattern & Documentation Topology
- **Root File Invariants:** Keep `AGENTS.md`, `ARCHITECTURE.md`, `CONTEXT.md`, and `TASK.md` lean (`< 200` lines); extract deep-dives into `docs/` with two-way links and YAML frontmatter `tags` + `synapses`.
- **`docs/specs/<subsystem>.md`**: Current system truth + ownership matrix (never transient task specs).
- **`docs/adr/XXXX-<slug>.md`**: Macro decisions + `Do-Not-Undo Invariants`.
- **`docs/howto/<slug>.md`**: Operational runbooks and stack presets.
- **`docs/exp/YYMM-<seq>-<slug>.md`**: Git-tracked explorations (`,,e`) and cross-machine Git handoffs; crystallize into `docs/specs/` or `docs/adr/` and `git rm` before merging to `main`.
- **`.scratch/<task>/`**: Git-ignored local plans, `Task Packet` waves (`,,h`), and throwaway `tmp/` artifacts.
