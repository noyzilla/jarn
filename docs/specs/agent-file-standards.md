---
title: "Agent File Standards and Heritage Rule Allocation"
status: active
owner: "agent-standards"
tags: [spec, agent-rules, token-budget, naming, conventions, preflight, brainstorm, heritage, v2]
synapses: ["AGENTS.md", ".agents/rules/jarn-core.md", ".agents/rules/jarn-naming.md", ".agents/rules/jarn-conventions.md", ".agents/skills/jarn-brainstorm/SKILL.md", "docs/specs/jarn-cli.md", "docs/adr/0002-shallow-scan-ai-rules.md", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Spec: Agent File Standards and Heritage Rule Allocation

- **Last Verified**: 2026-12-20

## Domain Vocabulary
- **Canonical Terms**: `L0` (`always_on` core tier), `L2` (`on_demand` rules and skills), `agents-dependencies` (frontmatter skill/version map in `AGENTS.md`), `Preflight Guard` (top-of-file stop-if-missing guard in `AGENTS.md`), `Engineering Backbone` (anti-sycophancy technical challenge posture), `Brainstorm Spec` (`docs/exp/YYMM-<seq>-<slug>.brainstorm.md`), `Semantic Numbering` (numbers restricted to domain identity).
- **Forbidden Synonyms**: `bilingual agent file` (`.agents/` is strictly English-only), `cloud jarn skill` (Jarn lives on disk, never duplicated as a cloud framework skill), `inline check instructions in AGENTS.md` (`AGENTS.md` declares dependencies only, never lookup paths).

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `.agents/rules/*.md`, `.agents/skills/*/SKILL.md`, `.agents/skills/*/references/*.md`, `.agents/templates/docs/*.md`, `AGENTS.md`, `templates/AGENTS.md`, `docs/specs/agent-file-standards.md`
- **`read_only`**: `docs/adr/0002-shallow-scan-ai-rules.md`, `docs/adr/0012-swarm-native-v2-architecture.md`, `internal/verify/verify.go`
- **Inbound Callers**: All AI coding agents loading `AGENTS.md` / `.agents/` / `$HOME/.jarn/`, `jarn sync` packaging, and `jarn verify --check-sizes`.
- **Outbound Dependencies**: Go `internal/verify` and reference templates in `.agents/templates/docs/`.
- **`interface_contract`**: Tiered character ceilings (`L0` vs `L2` vs one-hop `references/`), frontmatter `agents-dependencies` + 1-line `Preflight Guard` contract in `AGENTS.md`, `[jarn X.Y.Z]` skill description stamp, mandatory heritage rule inventory, and global-safe template/rule fallback paths
- **`verify_cmd`**: `jarn verify --check-sizes`

## Scope & Domain Rules
- **Purpose**: Governs tiered character budgets, language/formatting hygiene, declarative `agents-dependencies` preflight guards, and the complete allocation of Jarn behavioral and engineering invariants across `always_on` (`L0`), `on_demand` (`L2`), and one-hop skill `references/` files.
- **Tiered Token Budgets**:

| File Class | Path Pattern | Hard Ceiling (chars) | Loading Tier |
| :--- | :--- | :---: | :--- |
| Root Entry | `AGENTS.md`, `templates/AGENTS.md` | `<= 2,500` | `L0` (Always) |
| Core Always-On Rule | `.agents/rules/jarn-core.md` | `<= 3,000` (combined `L0 <= 5,000`) | `L0` (Always) |
| On-Demand L2 Rules | `.agents/rules/jarn-{architecture,conventions,naming,gates}.md` | `<= 6,000` | `L2` (On-Demand) |
| On-Demand Skills | `.agents/skills/jarn-*/SKILL.md` | `<= 6,000` (`name <= 64`, `description <= 1,024`) | `L2` (On-Demand) |
| Skill References (One-Hop) | `.agents/skills/jarn-*/references/*.md` | `<= 8,000` | `L2` Leaf (Route-Matched) |

- **Invariants**:
  - **L0 Combined Ceiling (`ADR-0012` Lock)**: `AGENTS.md` + `.agents/rules/jarn-core.md` combined MUST stay `<= 5,000` chars (~1,200 tokens), and `jarn-core.md` MUST remain the sole rule file with `trigger: always_on`.
  - **Machine-Only Jarn & Pure Metadata `agents-dependencies` Guard**:
    - `AGENTS.md` MUST NOT contain instructions or file paths explaining *how* to detect skills. Instead, `AGENTS.md` declares ONLY a top YAML frontmatter `agents-dependencies` map (e.g., `jarn: "^2.5.0"`, `caveman: "^1.0.0"`) plus a concise 1-line `Preflight Guard`: if any declared skill/dependency is missing or below the required SemVer range on `interactive` Turn 1, **STOP immediately** before starting work and notify the user to install or upgrade it (`autonomous` skips).
    - **How Agents Resolve `agents-dependencies` (Outside `AGENTS.md`)**:
      - Native local-disk agents (`agy`) inspect their own Turn-0 active skill catalog in memory (where `jarn sync` stamps `[jarn X.Y.Z]` in `description:`).
      - Cloud-catalog agents (`Gemini App Tasks`) hold ONLY a tiny, permanent, Jarn-agnostic Cloud skill (`agents-preflight`) — never Jarn rules/skills in Cloud. `agents-preflight` instructs Gemini App to read root `AGENTS.md` first (when present) and resolve each entry in `agents-dependencies` across `<name> doctor --check-project --json`, project `.agents/skills/<name>*` / `.agents/.<name>-version`, machine `$HOME/.<name>/VERSION` / `$HOME/.gemini/skills/<name>*`, active loaded skills, or CLI `<name> --version`, halting if missing/outdated and loading `$HOME/.<name>/{rules,skills,templates}` on demand when satisfied.
  - **One-Hop Skill Index Routing (`references/` Canonical Name)**: When a skill approaches the `6,000`-char ceiling or has mutually exclusive execution states, keep triggers, Core Invariants, and a state-keyed Route Table in `SKILL.md` and move conditional procedures into `.agents/skills/jarn-<name>/references/*.md` (never `playbooks/`). Leaf files MUST be one-hop only (no chained cross-reference trees) and MUST NOT duplicate invariants from `SKILL.md`.
  - **English-Only & Visual Hygiene**: All `.agents/rules/*.md`, `.agents/skills/*/SKILL.md`, and `.agents/skills/*/references/*.md` files MUST be strictly English-only (`en`), zero Thai characters (`U+0E00..U+0E7F`), zero emojis, and machine-dense.
  - **Semantic Numbering Invariant**: Agent files and project docs MUST use unnumbered bullets (`-`) and descriptive headings for reading or execution order; numbers are permitted ONLY when carrying semantic identity (`Phase 1..3`, `GATE 1..3`, `L0..L2`, `Tier 1..2`, `P1..Pn`, `r1..rN`, `Retry 1`, protocol/SemVer versions, and formal document IDs).
  - **Project-Relative Paths with OS Runtime Exception**: Internal repository references MUST use project-relative paths; host/OS paths (`/tmp`, `$HOME/.jarn/`, `~/.gemini/config/`, `/etc/hosts`) are permitted exclusively when documenting host/container runtime environments.

## Mandatory Rule & Skill Allocation Contract

### `L0` Behavioral Laws (`AGENTS.md` + `.agents/rules/jarn-core.md`)
- **Declarative Preflight Guard**: Verify required `jarn` (and declared project tool) version constraints on `interactive` Turn 1; halt and show the install/upgrade hint if missing or outdated (`autonomous` skips).
- **Mandatory 3-Phase Interactive Sequence**: Unless `,,p` or `,,a` is passed on a well-specified task, enforce `Phase 1` (Consult Read-Only) -> `Phase 2` (Write/Update `docs/specs/<subsystem>.md` first on isolated branch in `safe` mode) -> `Phase 3` (Stop and present native clickable choice UI for `,,p` | `,,a` | `,,h` | `,,b` | `,,e`).
- **Engineering Backbone (Anti-Sycophancy)**: Never agree or pivot merely to accommodate user pushback; challenge flawed premises, YAGNI violations, and high-churn rewrites directly with concrete evidence, revising a sound design ONLY on new technical facts or explicit human trade-off override.
- **Safety Brakes & Unbounded Deletion Guard**: Fall back to read-only clarification when an execution trigger lacks concrete scope/plan; warn before switching tasks/branches over dirty work; never touch `.env`/keys or run destructive ops (DB drop, `git push --force`, or recursive/bulk source deletion outside build/scratch outputs) without explicit approval.
- **Chain-of-Command Git Lock**: Boost/Scout subagents stay Read-Only (`.scratch/<task>/tmp/<id>/`); Worker and parallel Brainstorm subagents mutate only `write_scope` and never run Git write commands (`commit`, `checkout`, `merge`, `stash`, `reset`) or rename `.done.md`; Top-Level Orchestrator holds sole Git write and `.done.md` transition authority.
- **Explicit `L2` Routing Pointers**: Direct agents to load `jarn-naming` + `jarn-conventions` before naming/coding/committing, `jarn-architecture` + `jarn-spec` before spec authoring, `jarn-consult` during 1:1 discovery/handoffs, `jarn-brainstorm` for `,,b` or `*.brainstorm*.md` multi-agent reviews, and `jarn-gates` + `jarn-review` before review/merge (from `.agents/` or `$HOME/.jarn/`).

### `L2` On-Demand Rules (`.agents/rules/`, `trigger: on_demand`)
- **`.agents/rules/jarn-naming.md`**: Config nested path notation, `[NOUN]_[MODIFIER]_[UNIT]`, `.env` prefix parity, unsplit compound words (`AUTOSTART_DELAY_MS`, `WEBSOCKET_PORT`, `FILENAME`), `kebab-case` path slugs, `docs/exp/YYMM-<seq>-<slug>.{draft,handoff,brainstorm}.md` monotonic monthly sequence & nested `.brainstorm.<step>.md` children, Document ID & Taxonomy Dictionary Table (including `docs/archived/YYMM-<seq>-<slug>.md`), `CONTEXT.md` alignment, generic-name ban, boolean prefixes, stateless `utils/` separation, and Zero-Token Status Dictionary.
- **`.agents/rules/jarn-conventions.md`**: Semantic Numbering vs Positional Order Invariant, Stable References Invariant, Project-Relative Paths (+ OS exception), Payload Preservation & Non-Subtractive Principle, Strict Word Economy & Diataxis isolation, `TASK.md` Quality Bar & Post-Release Pruning, `No Incomplete AI Slop & Full Ownership`, Conventional Commits, Orchestrator-only autonomous commits, and sandbox-safe `.scratch/worktrees/<slug>`.
- **`.agents/rules/jarn-architecture.md`**: Data-First & Contract-First design, `No Spec, No Code` & Dependency Gate, Explicit State Machines, Domain Isolation, Config Hierarchy & Config vs Internal Constants, Mirror Index Pattern + Two-Way Links + YAML `synapses`, Ecosystem-Native Lifecycle + UI Browser Visual Verification, Two-Pass Interface Migration, and 3-Way Brainstorm/Exploration Crystallization (`docs/specs/` + `docs/adr/` + `docs/archived/`).
- **`.agents/rules/jarn-gates.md`**: 4-role model (`Orchestrator`, `Boost/Scout`, `Worker`, `Reviewer`), Pre-Completion Gates (`No AI Slop`, `Unbounded Deletion`), `DISCOVERED` reporting, `Executor Return Contract`, and `Reviewer Verdict Contract`.

### `L2` On-Demand Skills & Document Templates (`.agents/skills/jarn-*/SKILL.md` & `.agents/templates/docs/*`)
- **`jarn-consult`**: Advisor ("Jarn") 1:1 challenge posture, `Spike | Bounded | Architectural` classification + mid-consult escalation, viability filter (`Proceed | Defer | Won't Do`), Anti-Hallucination discovery, workspace single-file living draft (>2 open issues, `[LOCKED]`/`[OPEN]` section tags, no duplicate Artifact) with surgical delta-only patching, clickable `Phase 3` checkpoint, `Red Flags` table, and `,,h` / `,,e` (`.draft.md` / `.handoff.md`) / `,,b` packaging pointers.
- **`jarn-brainstorm`**: Multi-agent proposal brainstorming & structured design review (`,,b`): self-driving `<stem>.brainstorm.md` task plans, `Independent First` (`r1-review-<agent>`), `Cross-Critique` (`r2-critique-<agent>`), `Evidence over Opinion` tags (`[FACT]` / `[EVIDENCE]` / `[ASSUMPTION]` / `[OPINION]`), non-flattened `<stem>.brainstorm.synthesis.md`, `Owner Decision Log`, bounded `max_rounds` + Zero-Delta Stop, capability-aware auto-dispatch / 1-line relay (`docs/exp/<stem>.brainstorm.md ,,b`), and Spec/ADR/Archived crystallization.
- **`jarn-spec` & `spec.md`**: Data-First Design, No Spec Drift, Domain Vocabulary (`Canonical Terms` & `Forbidden Synonyms`), Inbound Callers / Outbound Dependencies alongside `write_scope` and `read_only`, and 2-tier `Phase 2` inline-comment iteration (minor edits in-place with strip-before-commit; major/`>2`-open-issue rewrites staged in `docs/exp/*.draft.md` until `[LOCKED]` then crystallized).
- **`jarn-decisions` & `adr.md`**: Architectural Threshold Check, `origin_exp` brainstorm provenance, Two-Way Superseding Links (`superseded_by: "adr-XXXX"`), and explicit Positive vs Negative Consequences alongside `Do-Not-Undo Invariants`.
- **`jarn-diagnostics`**: Expected-Reason Red Check, Spec Incomplete Escalation, and 4-Part `fix(<scope>):` Commit Logbook.
- **`jarn-release`**: Release Mode Resolution & No Silent Downgrade to `tag-only`, First-Release Empty Tag Handling, user-facing `CHANGELOG.md` filtering, and `TASK.md` pruning.
- **`jarn-review` & `jarn-summary`**: Run `jarn verify` (including `--pre-merge` `docs/exp/` crystallization gate), audit `No Incomplete AI Slop`, `TASK.md` Quality Bar, companion tests, and UI visual verification; scan packet and `docs/exp/` filenames (`ls`) before reading bodies.
- **Skill-Bundled Template Resolution**: `jarn-consult`, `jarn-brainstorm`, `jarn-spec`, and `jarn-decisions` resolve templates directly from their own skill-bundled `assets/` (`assets/{plan,task-packet,exp}.md`, `assets/{brainstorm,brainstorm-round,brainstorm-synthesis}.md`, `assets/spec.md`, `assets/adr.md`), with `$HOME/.jarn/templates/` and `.agents/templates/...` as global/repo fallbacks. (Machine upgrades and legacy repo cleanup live deterministically in `jarn update`, `jarn init`, and `jarn clean` rather than a separate migration skill.)

## Acceptance & Verification
- **Happy Path**: `jarn verify --check-sizes` exits `0`, confirming all `L0` (`AGENTS.md <= 2,500`, `jarn-core.md <= 3,000`, combined `<= 5,000`), `L2` rule (`<= 6,000`), `L2` skill (`<= 6,000`, `name <= 64`, `description <= 1,024`), and `references/` (`<= 8,000`) budgets and English-only purity.
- **Edge / Error Path**: Any Thai character, emoji, or ceiling overrun in `.agents/rules/` or `.agents/skills/` fails `jarn verify --check-sizes` with Exit `1`.
- **Automated Command**: Run `jarn verify --check-sizes`; MUST exit `0`.
