---
title: "Agent File Standards and Heritage Rule Allocation"
status: active
owner: "agent-standards"
tags: [spec, agent-rules, token-budget, naming, conventions, heritage, v2]
synapses: ["AGENTS.md", ".agents/rules/jarn-core.md", ".agents/rules/jarn-naming.md", ".agents/rules/jarn-conventions.md", ".agents/scripts/jarn-verify.sh", "docs/adr/0002-shallow-scan-ai-rules.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Spec: Agent File Standards and Heritage Rule Allocation

- **Last Verified**: 2026-12-13

## Domain Vocabulary
- **Canonical Terms**: `L0` (`always_on` core tier), `L2` (`on_demand` rules and skills), `Engineering Backbone` (anti-sycophancy technical challenge posture), `Semantic Numbering` (numbers restricted to domain identity).
- **Forbidden Synonyms**: `bilingual agent file` (`.agents/` is strictly English-only), `optional gate`.

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `.agents/rules/*.md`, `.agents/skills/*/SKILL.md`, `.agents/templates/docs/*.md`, `AGENTS.md`, `templates/AGENTS.md`, `docs/specs/agent-file-standards.md`
- **`read_only`**: `docs/adr/0002-shallow-scan-ai-rules.md`, `docs/adr/0012-swarm-native-v2-architecture.md`, `.agents/scripts/jarn-verify.sh`
- **Inbound Callers**: All AI coding agents loading `AGENTS.md` / `.agents/`, `install.sh` packaging, and `.agents/scripts/jarn-verify.sh --check-sizes`.
- **Outbound Dependencies**: POSIX `wc`, `perl`/`grep`, and reference templates in `.agents/templates/docs/`.
- **`interface_contract`**: Tiered character ceilings (`L0` vs `L2`), mandatory heritage rule inventory across rules/skills/templates, English-only purity, and global-safe template fallback paths enforced by `.agents/scripts/jarn-verify.sh --check-sizes`
- **`verify_cmd`**: `sh .agents/scripts/jarn-verify.sh --check-sizes`

## Scope & Domain Rules
- **Purpose**: Governs tiered character budgets, language/formatting hygiene, and the complete allocation of Jarn behavioral and engineering invariants across `always_on` (`L0`) and `on_demand` (`L2`) agent files so per-turn token overhead stays lean (`<= 5,000` chars L0) while preserving full foundational engineering rigor.
- **Tiered Token Budgets**:

| File Class | Path Pattern | Hard Ceiling (chars) | Loading Tier |
| :--- | :--- | :---: | :--- |
| Root Entry | `AGENTS.md`, `templates/AGENTS.md` | `<= 2,500` | `L0` (Always) |
| Core Always-On Rule | `.agents/rules/jarn-core.md` | `<= 2,500` | `L0` (Always) |
| On-Demand L2 Rules | `.agents/rules/jarn-{architecture,conventions,naming,gates}.md` | `<= 5,000` | `L2` (On-Demand) |
| On-Demand Skills | `.agents/skills/jarn-*/SKILL.md` | `<= 5,500` | `L2` (On-Demand) |
| Compiled Cloud Skill | `dist/jarn-SKILL.md` (build output, untracked in git) | `<= 4,500` | Cloud Account Skill |

- **Invariants**:
  - **L0 Combined Ceiling (`ADR-0012` Lock)**: `AGENTS.md` + `.agents/rules/jarn-core.md` combined MUST stay `<= 5,000` chars (~1,200 tokens), and `jarn-core.md` MUST remain the sole rule file with `trigger: always_on`.
  - **English-Only & Visual Hygiene**: All `.agents/rules/*.md`, `.agents/skills/*/SKILL.md`, and `dist/jarn-SKILL.md` files MUST be strictly English-only (`en`), zero Thai characters (`U+0E00..U+0E7F`), zero emojis, and machine-dense (imperative bullets, compact tables, concrete `Bad` vs `Good` examples; zero filler prose).
  - **Semantic Numbering Invariant**: Agent files and project docs MUST use unnumbered bullets (`-`) and descriptive headings for reading or execution order; numbers are permitted ONLY when carrying semantic identity (`Phase 1..3`, `GATE 1..3`, `L0..L2`, `Tier 1..2`, `P1`, `Retry 1`, protocol/SemVer versions, and formal document IDs).
  - **Project-Relative Paths with OS Runtime Exception**: Internal repository references MUST use project-relative paths; host/OS paths (`/tmp`, `~/.gemini/config/`, `/etc/hosts`) are permitted exclusively when documenting host/container runtime environments.

## Mandatory Rule & Skill Allocation Contract

### `L0` Behavioral Laws (`AGENTS.md` + `.agents/rules/jarn-core.md`)
- **Mandatory 3-Phase Interactive Sequence**: Unless an immediate execution hotkey (`,,p` or `,,a`) is passed on a well-specified task, enforce `Phase 1` (Consult Read-Only) -> `Phase 2` (Write/Update `docs/specs/<subsystem>.md` first on isolated branch in `safe` mode) -> `Phase 3` (Stop and present native clickable choice UI for `,,p` | `,,a` | `,,h` | `,,e`).
- **Engineering Backbone (Anti-Sycophancy)**: Never agree or pivot merely to accommodate user pushback; challenge flawed premises, YAGNI violations, and high-churn rewrites directly with concrete evidence, revising a sound design ONLY on new technical facts or explicit human trade-off override.
- **Safety Brakes & Unbounded Deletion Guard**: Fall back to read-only clarification when an execution trigger lacks concrete scope/plan; warn before switching tasks/branches over dirty work; never touch `.env`/keys or run destructive ops (DB drop, `git push --force`, or recursive/bulk source deletion outside build/scratch outputs) without explicit approval.
- **Chain-of-Command Git Lock**: Boost/Scout subagents stay Read-Only (`.scratch/<task>/tmp/<id>/`); Worker subagents mutate only `write_scope`, run `verify_cmd`, and never run Git write commands (`commit`, `checkout`, `merge`, `stash`, `reset`) or rename `.done.md`; Top-Level Orchestrator holds sole Git write and `.done.md` transition authority.
- **Explicit `L2` Routing Pointers**: Direct agents to load `jarn-naming` + `jarn-conventions` before naming/coding/committing, `jarn-architecture` + `jarn-spec` before spec authoring, `jarn-consult` during discovery/handoffs, and `jarn-gates` + `jarn-review` before review/merge.

### `L2` On-Demand Rules (`.agents/rules/`, `trigger: on_demand`)
- **`.agents/rules/jarn-naming.md`**:
  - Config nested path notation (`CLEANUP_INTERVAL_MS`, never sentence-like `RUN_CLEANUP_EVERY_MS`), `[NOUN]_[MODIFIER]_[UNIT]` order (`TIMEOUT_MAX_MS`), `.env` prefix parity, and unsplit single-concept compound words (`AUTOSTART_DELAY_MS`, `WEBSOCKET_PORT`, `FILENAME`).
  - Hierarchical `kebab-case` path slugs (`[domain]-[subtopic]-[detail]`), `docs/exp/YYMM-<seq>-<slug>.md` monotonic monthly sequence (`max(seq) + 1`, never reused, DRY directory-scoped filename), and the Document ID & Taxonomy Dictionary Table (including `docs/archived/<slug>.md` preservation for high-value finalized explorations).
  - `CONTEXT.md` ubiquitous language alignment (including `Permitted Synonyms` vs `Avoid`), ban on generic placeholders (`data`, `temp`, `helper`, `manager`, `process`, `misc`, `stuff`), boolean prefixes, stateless technical `utils/` domain separation, and Zero-Token Status Dictionary postfixes.
- **`.agents/rules/jarn-conventions.md`**:
  - Semantic Numbering vs Positional Order Invariant (including ban on sequential `// 1.`, `// 2.` code comments) and Stable References Invariant (no `"Step 3"`, `"section above"`, or hardcoded collection counts).
  - Project-Relative Path Invariant (+ OS runtime exception), Payload Preservation & Non-Subtractive Principle, Strict Word Economy, Diataxis mode isolation, **`TASK.md` Quality Bar & Post-Release Pruning** (concrete affected files/contracts per backlog item; clear `Completed Milestones` upon formal release), and **No Incomplete AI Slop & Full Accountability**.
  - Conventional Commits, atomic micro-commits / amend hygiene, sandbox-safe `.scratch/worktrees/<slug>`, Orchestrator-only autonomous commits, and Machine-Dense English AI handoffs.
- **`.agents/rules/jarn-architecture.md`**:
  - Data-First & Contract-First design, Strict Spec Adherence (`No Spec, No Code`) & Dependency Gate, Explicit State Machines, Domain Isolation, Config Hierarchy (`CONFIG.PORT` vs `CONFIG.CACHE.TTL_SECONDS`) & Config vs Internal Constants, Mirror Index Pattern (`< 200` lines root docs + two-way links + YAML `synapses`), Ecosystem-Native Lifecycle + UI Browser Visual Verification, Two-Pass Interface Migration, and `docs/exp/` -> `docs/archived/` (`crystallization.resolved_to`) preservation option alongside `git rm`.
- **`.agents/rules/jarn-gates.md`**:
  - 4-role model (`Planner/Orchestrator`, `Boost/Scout Subagent`, `Worker/Executor Subagent`, `Reviewer/Auditor`), Pre-Completion Gates (including `No AI Slop` and `Unbounded Deletion`), `DISCOVERED` Never-Derail upward reporting, `Executor Return Contract`, and `Reviewer Verdict Contract`.

### `L2` On-Demand Skills & Document Templates (`.agents/skills/jarn-*/SKILL.md` & `.agents/templates/docs/*`)
- **`jarn-consult`**: Advisor ("Jarn") challenge posture, `Spike | Bounded | Architectural` classification + mid-consult scope escalation, viability filter (`Proceed | Defer | Won't Do`), Anti-Hallucination empirical discovery, surgical living-draft delta patching, clickable `Phase 3` checkpoint, `Red Flags` table, and `,,h` / `,,e` packaging pointers.
- **`jarn-spec` & `spec.md`**: Enforce **Data-First Design** (lock schemas/types/IDs before logic), **No Spec Drift** (never alter approved data models mid-coding without pausing to revise spec), **Domain Vocabulary** (`Canonical Terms` & `Forbidden Synonyms`), and **Inbound Callers / Outbound Dependencies** alongside `write_scope` and `read_only`.
- **`jarn-decisions` & `adr.md`**: Enforce **Architectural Threshold Check** (multi-subsystem, costly to reverse, or multi-option tech evaluation), **Two-Way Superseding Links** (`superseded_by: "adr-XXXX"` in retired file + backlink in new ADR), and explicit **Positive vs. Negative Consequences** alongside `Do-Not-Undo Invariants`.
- **`jarn-diagnostics`**: Enforce **Expected-Reason Red Check** (reproducer fails for the exact defect reason, not setup/syntax), **Spec Incomplete Escalation** (flag spec if root cause lies outside declared `write_scope`/blast-radius), and **4-Part `fix(<scope>):` Commit Logbook** (`Symptom`, `Empirical Root Cause`, `Surgical Fix`, `Regression Test`).
- **`jarn-release`**: Enforce **Release Mode Resolution & No Silent Downgrade to `tag-only`** (halt if mode is ambiguous or host CLI is missing/unauthenticated), **First-Release Empty Tag Handling** (`git log --oneline` when no prior tag exists), user-facing `CHANGELOG.md` filtering, and `TASK.md` `Completed Milestones` pruning.
- **`jarn-framework-update`**: Enforce **Pre-Update Dirty Working Tree Check**, **Rule & Skill Re-Ingestion** (read newly synced `.agents/` files before applying Shadow Merge), and **Headless / CLI / Backend Context Guard** (never inject UI tokens or browser checks into non-UI projects).
- **`jarn-review` & `jarn-summary`**: Audit `No Incomplete AI Slop`, `TASK.md` Quality Bar, companion tests, and UI visual verification; scan packet filenames (`ls`) before reading bodies.
- **Global-Safe Template Resolution**: `jarn-consult`, `jarn-spec`, and `jarn-decisions` reference `.agents/templates/...` with fallback to `../jarn-framework-update/assets/templates/...` in `-g` mode; `design.md` points `synapses` to `docs/README.md` (never obsolete `DESIGN.md`).

## Acceptance & Verification
- **Happy Path**: `sh .agents/scripts/jarn-verify.sh --check-sizes` exits `0`, confirming all `L0` (`<= 2,500`), `L2` rule (`<= 5,000`), and `L2` skill (`<= 5,500`) character budgets and English-only purity.
- **Edge / Error Path**: Any Thai character, emoji, or ceiling overrun in `.agents/rules/` or `.agents/skills/` fails `jarn-verify.sh --check-sizes` with Exit `1`.
- **Automated Command**: Run `sh .agents/scripts/jarn-verify.sh --check-sizes`; MUST exit `0`.
