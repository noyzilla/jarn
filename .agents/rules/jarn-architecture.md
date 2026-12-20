---
trigger: on_demand
description: "Data-first & contract-first design, Strict Spec Adherence (No Spec No Code), Config Hierarchy, Mirror Index, UI verification, and 3-way brainstorm crystallization."
---

# Jarn v2 Architecture Standards

## Core Design & Strict Spec Adherence
- **Data-First & Contract-First:** Lock data schemas, core types, ID standards, access patterns, and interface boundaries in `docs/specs/<subsystem>.md` before writing procedural logic. Never re-architect approved data models mid-coding without pausing to revise the spec (`No Spec Drift`).
- **Strict Spec Adherence (`No Spec, No Code`) & Dependency Gate:** Never invent unrequested CLI flags, config keys, aliases, or fallback shims, and never add third-party dependencies without explicit spec/human approval.
- **Parallel-by-Contract:** Decompose work into subsystems with disjoint `write_scope`. Concurrent subagents require `write_scope(A) ∩ write_scope(B) == ∅`.
- **Domain Isolation:** Keep pure domain logic (`src/domain/`) decoupled from HTTP/DB/UI frameworks for fast unit testing.
- **Explicit State Machines:** Model complex lifecycles with explicit states (`Draft -> Active -> Done`) rather than overlapping boolean flags.

## Configuration Hierarchy
- **Global vs. Scoped Placement:** System-wide settings reside at root (`CONFIG.PORT`, `CONFIG.DEBUG`); domain settings stay scoped (`CONFIG.DATABASE.POOL_SIZE`, `CONFIG.CACHE.TTL_SECONDS`).
- **Config vs. Internal Constants:** `.env`/config holds operator-tunable environment values only; internal constants (folder names, cache key prefixes) stay hardcoded in the lowest applicable layer.

## Subsystem Ownership & Verification
- Every `docs/specs/<subsystem>.md` MUST define `write_scope`, `read_only`, `Inbound Callers`, `Outbound Dependencies`, `interface_contract`, and `verify_cmd`.
- **Ecosystem-Native Lifecycle & UI Visual Verification:** Use language-native `Setup`, `Build`, `Test`, `Lint`, and `Dev` commands; frontend/UI changes require E2E tests or empirical Browser Visual Verification (never inject UI rules into headless CLI/backend repos).
- **Two-Pass Migration:** When replacing a shared interface, introduce the new path + migrate callers first; delete legacy in a follow-up commit.

## Mirror Index Pattern & Documentation Topology
- **Root File Invariants:** Keep `AGENTS.md`, `ARCHITECTURE.md`, `CONTEXT.md`, and `TASK.md` lean (`< 200` lines); extract deep-dives into `docs/` with two-way links and YAML frontmatter `tags` + `synapses`.
- **`docs/specs/<subsystem>.md`**: Current system truth + ownership/blast-radius matrix (never transient task specs). Link active `docs/adr/` locks in `synapses`; keep heavy `docs/archived/` records as Markdown historical links rather than `Spec` `synapses` so coding subagents stay token-lean.
- **`docs/adr/XXXX-<slug>.md`**: Macro decisions + `Do-Not-Undo Invariants` + positive/negative consequences (set `origin_exp` and two-way `synapses` when distilled from an archived brainstorm/exploration).
- **`docs/howto/<slug>.md`**: Operational runbooks and stack presets.
- **`docs/exp/` & `docs/archived/` (3-Way Crystallization):** Active git-tracked drafts (`.draft.md`), Cloud packets (`.handoff.md`), and multi-agent brainstorms (`.brainstorm.md` + `.brainstorm.<step>.md`). Before merging to `main`, crystallize settled contracts into `docs/specs/` (WHAT) and any cross-cutting locks into `docs/adr/` (WHY + `Do-Not-Undo`), `git rm` temporary working/round files, and `git mv` empirical/brainstorm records (with `Consolidation Map` + `Owner Decision Log` and `crystallization.resolved_to`) to `docs/archived/YYMM-<seq>-<slug>.md` (Non-Subtractive Principle).
- **`.scratch/<task>/`**: Git-ignored local plans, `Task Packet` waves (`,,h`), and throwaway `tmp/` artifacts.
