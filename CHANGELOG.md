# Changelog

All notable changes to this project will be documented in this file.

The format is based on Keep a Changelog, and this project adheres to Semantic Versioning.

## [Unreleased]

## [2.8.0] - 2026-12-30

### Added
- **Inline-Comment Living Draft & 2-Tier Spec Iteration (`jarn-consult`, `jarn-spec`)**: Enforced a single workspace `.md` draft (`docs/exp/YYMM-<seq>-<slug>.draft.md` or `.scratch/<task>/plan.md`, no duplicate Artifact) when consultation has `>2` open issues, with `[LOCKED]`/`[OPEN]` section status tags (or localized equivalents) and surgical delta-only chat replies (2-4 lines). Added a 2-tier `Phase 2` spec iteration rule in `jarn-spec` so minor edits (`<=2` open issues) iterate in-place with strip-before-commit hygiene while major/`>2`-open-issue rewrites stage deltas in `docs/exp/*.draft.md` until `[LOCKED]` before crystallizing into `docs/specs/<subsystem>.md`.

## [2.7.0] - 2026-12-24

### Added
- **Pre-Dispatch Picker, Fresh-Context Isolation & Model-Family Slot IDs (`jarn-brainstorm`)**: Added a clickable Pre-Dispatch Picker gate in `init-proposal.md` and `orchestrator-dispatch.md` before spawning external Bridge or in-harness multi-model subagents (bypassed when explicit reviewers are supplied), mandated blank-slate fresh-context worker prompts, standardized `<harness>/<model-family>[-<tier>]` reviewer IDs with `/` -> `--` filename slugs (`SKILL.md`, `brainstorm.md`), and added optional `model`, `effort`, and `context_isolation` fields to `brainstorm-round.md`.

## [2.6.0] - 2026-12-20

### Added
- **Zero-Dependency Self-Updater (`jarn update`, `internal/updater`)**: Added `jarn update [--check] [--version <vX.Y.Z>] [--targets gemini,claude,cursor] [--no-rules] [--json]` using Go standard library `net/http` + `crypto/sha256` (with automatic `gh` CLI fallback) to check or download GitHub Release binaries, verify SHA-256 against `checksums.txt` fail-closed, atomically replace `os.Executable()` across macOS/Linux/Windows, and execute `<new_binary> sync` in one command.

### Removed
- **Retired `jarn-framework-update` Skill**: Removed `.agents/skills/jarn-framework-update/` (`SKILL.md` and `assets/MIGRATIONS.md`) and legacy `jarn-framework-update/assets/VERSION` staging in favor of deterministic CLI lifecycle commands (`jarn update` for machine upgrades, `jarn init` for zero-conflict project seeding, `jarn clean` for stripping legacy local `.agents/` Jarn files, and `$HOME/.jarn/templates/` for reference templates).

## [2.5.2] - 2026-12-20

### Added
- **Descriptive CLI Help & Per-Command Reference (`cmd/jarn/main.go`, `docs/specs/jarn-cli.md`)**: Upgraded `jarn -h`, `jarn --help`, `jarn help`, `jarn help <command>`, and `jarn <command> -h` with clear command descriptions, common workflow examples, exit-code contracts (`0`, `1`, `2`), and Handbook references (`docs/howto/workflow-multi-agent-cheatsheet.md`, `docs/specs/jarn-cli.md`, `~/.jarn/`).

### Fixed
- **CLI Flag Ordering & Validation (`cmd/jarn/main.go`, `internal/verify/verify.go`)**: Supported flags placed after positional directory arguments (`jarn init <dir> --mode fast`, `jarn clean -h`), returned exit `0` on `stdout` for `jarn <cmd> -h`, strictly rejected invalid `--mode` values and unexpected trailing positional arguments with exit `2`, and expanded `jarn verify` profile parsing to detect `**Safety**: \`fast\`` alongside `**Profile**:` and `**Safety Profile**:`.
- **Gemini App `agents-preflight` Sandbox & Branch Guard (`docs/howto/agents-preflight/SKILL.md`, `README.md`)**: Hardened `agents-preflight` triggers to fire on mid-session `find_folders` / `connect_folders` and before any file-write tool, prioritized sandbox-safe `view_file` reads of `$HOME/.jarn/VERSION` and `$HOME/.jarn/rules/jarn-core.md`, and enforced switching off `main` before the first file edit under `safe` profile.

## [2.5.1] - 2026-12-20

### Fixed
- **Recursive `docs/exp/` Pre-Merge Gate (`jarn verify`)**: Updated `exp_crystallization` to walk `docs/exp/` recursively and flag every file and nested artifact (ignoring only `.gitkeep` and `.DS_Store`), preventing branch-only `.handoff.md` files and transient scripts from slipping into `main`.

### Changed
- **Split Machine Installation from CLI Usage (`README.md`, `install.sh`)**: Separated machine `jarn` CLI installation and Gemini App `agents-preflight` setup from project commands (`jarn init`, `jarn clean`, `jarn doctor`, `jarn verify`), stripped project-forwarding flags from `install.sh`, and deduplicated `docs/howto/workflow-multi-agent-cheatsheet.md`.
- **Docs & Specs Alignment**: Removed stale `jarn-verify.sh`, `jarn.tar.gz`, and legacy installer references across `ARCHITECTURE.md`, `CONTRIBUTING.md`, `TASK.md`, `templates/`, and `docs/specs/`, and documented branch-only `.handoff.md` + squash-merge hygiene in `docs/specs/transient-task-memory.md`.

## [2.5.0] - 2026-12-20

### Added
- **Single-Binary Go CLI (`jarn`, ADR-0013)**: Added zero-dependency pure-Go (`CGO_ENABLED=0`, `module jarn`) CLI with embedded blueprint assets (`//go:embed all:.agents templates`) supporting `version`, `doctor`, `sync`, `init`, `clean`, `verify`, and `help`.
- **6-Target Static Release Matrix & Native Windows Runtime**: Updated `.github/workflows/release.yml` to cross-compile `darwin/{arm64,amd64}`, `linux/{arm64,amd64}`, and `windows/{amd64,arm64}` (`.exe`) with SHA-256 `checksums.txt` injected solely from Git tags (`-ldflags "-X main.Version=${SEMVER}"`); added `cmd /C` execution on Windows in `jarn verify` and skipped POSIX `jarn-verify` shim creation on Windows.
- **Cold-Start Handoffs & One-Hop Skill Routing**: Updated handoff templates for 100% cold-start portability across runners and split `jarn-brainstorm/SKILL.md` into one-hop `references/*.md` files.
- **Agent Skills Frontmatter Validation & Combined L0 Gate**: Enforced `name <= 64` chars, `description <= 1,024` chars, and combined `L0` (`AGENTS.md` + `jarn-core.md`) `<= 5,000` chars in `jarn verify --check-sizes`.
- **Gemini App CLI Preflight & Saved Info Alternative**: Added `doctor --check-project --json` support to `docs/howto/agents-preflight/SKILL.md` and a lightweight Saved Info snippet in `README.md`.

### Changed
- **Thin `install.sh` Bootstrap Downloader**: Replaced monolithic shell syncing with a concise POSIX `sh` bootstrapper that downloads the prebuilt `jarn` binary, verifies SHA-256, and delegates `sync`, `init`, and `clean` to `jarn`.
- **Updated Tiered Character Ceilings**: Expanded `SKILL.md` and L2 rules (`jarn-*.md`) ceilings to `6,000` chars and `jarn-core.md` per-file ceiling to `3,000` chars (keeping `L0` combined `<= 5,000` chars).

### Removed
- **Retired `.agents/scripts/jarn-verify.sh` & `version.txt`**: Consolidated verification solely into `jarn verify` and release versioning solely into Git tags (`-ldflags`).

## [2.4.0] - 2026-12-20

### Added
- **Multi-Agent Brainstorming & Structured Design Review (`jarn-brainstorm`, `,,b`)**: Added on-demand `jarn-brainstorm` skill and bundled templates (`brainstorm.md`, `brainstorm-round.md`, `brainstorm-synthesis.md`) implementing self-driving `docs/exp/YYMM-<seq>-<slug>.brainstorm.md` task plans, `Independent First` blind Round 1 reviews (`.brainstorm.r1-review-<agent>.md`), Round 2 cross-critiques (`.brainstorm.r2-critique-<agent>.md`), `[FACT]`/`[EVIDENCE]`/`[ASSUMPTION]`/`[OPINION]` epistemic tags, non-flattened `.brainstorm.synthesis.md`, `Owner Decision Log`, bounded `max_rounds` + Zero-Delta Stop, capability-aware orchestrator/subagent dispatch, and 3-way Spec/ADR/Archived crystallization.
- **Explicit `docs/exp/` Intent Namespaces & Pre-Merge Crystallization Gate (`jarn-verify.sh --pre-merge`)**: Differentiated active `docs/exp/` files into `.brainstorm.md` (+ nested `.brainstorm.<step>.md` children), `.draft.md` (1:1 parked drafts), and `.handoff.md` (cross-machine Cloud packets), and added `--pre-merge` (plus `safe`-mode `main` check) in `jarn-verify.sh` to block merging uncrystallized `docs/exp/*.md` files.

### Security
- **Installer Checksum Verification & Pinned CI Actions (`install.sh`, `.github/workflows/*`, `SECURITY.md`)**: Verified SHA-256 checksums (`checksums.txt`) when downloading release `jarn.tar.gz` archives and pinned GitHub Actions workflows to immutable commit SHAs.

## [2.3.2] - 2026-12-13

### Changed
- **Minimal `AGENTS.md` Entrypoints (`AGENTS.md`, `templates/AGENTS.md`, `jarn-framework-update`)**: Removed the remaining `Core Rules` summary line from `AGENTS.md` (`1,202` chars) and `templates/AGENTS.md` (`1,087` chars) so `AGENTS.md` carries zero duplicated `jarn-core.md` rules or hotkeys.

## [2.3.1] - 2026-12-13

### Changed
- **DRY `AGENTS.md` Entrypoints (`AGENTS.md`, `templates/AGENTS.md`, `jarn-framework-update`)**: Removed the duplicated `Hard Invariants` and `1-to-1 Hotkeys` block from `AGENTS.md` and `templates/AGENTS.md` (which already lives in global `jarn-core.md`), replacing it with a single concise `Core Rules` reference line (`AGENTS.md`: `1,362` chars; `templates/AGENTS.md`: `1,247` chars).

## [2.3.0] - 2026-12-13

### Added
- **Mandatory Skill & Rule Reload in Prompts and Installer Directives**: Updated `README.md` (`Initialize`, `Migrate`, `Update` prompts) and all `install.sh` `[AI NEXT STEP]` blocks to instruct agents to re-read newly synced `rules/jarn-*.md` and `skills/jarn-*/SKILL.md` before editing so stale in-memory context is replaced.

### Fixed
- **Global Migration Link Hygiene (`jarn-framework-update` & `README.md`)**: Explicitly prohibited writing machine-local `~/.jarn/...` or `$HOME/.jarn/...` paths into repository docs during `-g` Global migrations; agents now remove `.agents/templates/*` links (templates live in skill `assets/`) and replace `.agents/rules/*` or `.agents/skills/*` links with logical names (`jarn-core`, `jarn-gates`, `jarn-conventions`, `jarn-architecture`, `jarn-naming`, `jarn-spec`, `jarn-review`) or `AGENTS.md`.

## [2.2.2] - 2026-12-13

### Changed
- **Task-Paired AI-First `README.md` & Gemini App Setup**: Reorganized `README.md` (`Installation & Usage`) so each task pairs **Via AI (Recommended)** prompts directly with **Manual CLI** commands, and added a self-contained copy-paste prompt in `README.md` and `docs/howto/workflow-multi-agent-cheatsheet.md` for installing `agents-preflight` into Gemini Skills without cloning the repository.

## [2.2.1] - 2026-12-13

### Changed
- **Self-Contained `AI Quick Prompts` (`README.md`)**: Expanded the `Migrate Local Jarn (.agents/) to Global`, `Initialize a Clean Project`, and `Update Global Jarn` prompts so agents with zero prior Jarn context understand what is being migrated/installed, where Global Jarn lives (`~/.jarn/`), and what post-install steps to execute.

## [2.2.0] - 2026-12-13

### Added
- **Global-First Machine Sync & `--clean` Migration (`install.sh`)**: Flipped `install.sh` default to Global + Rules (`-g --rules`, with `--no-rules` and `-l|--local` opt-outs), syncing `${HOME}/.jarn/`, native skill homes, and `~/.local/bin/jarn-verify`; added `--clean [target-dir]` to migrate local `.agents/` projects to Global Jarn while preserving custom files, plus next-step directives for `--init` and `--clean`.
- **Skill-Bundled Templates (`assets/`)**: Bundled `spec.md`, `adr.md`, `plan.md`, `task-packet.md`, and `exp.md` directly into owning `jarn-{spec,decisions,consult}/assets/` directories during install and release packaging for sandbox-safe access across Antigravity and Gemini App Tasks.
- **Declarative `agents-dependencies` Preflight Guard**: Adopted `package.json`-style `agents-dependencies` YAML frontmatter in `AGENTS.md` and `templates/AGENTS.md` paired with the Jarn-agnostic Cloud `agents-preflight` skill (`docs/howto/agents-preflight/SKILL.md`), retiring `build-gemini-skill.sh` and `dist/jarn-SKILL.md`.
- **Heritage L2 Rule & Skill Restoration**: Restored `jarn-naming.md`, Semantic Numbering, Data-First & No Spec Drift, Blast-Radius, Architectural Threshold & two-way ADR superseding, Expected-Reason Red & 4-part `fix:` logbooks, `No AI Slop`, `templates/.editorconfig`, English-only `templates/.gitignore`, and `docs/howto/workflow-multi-agent-cheatsheet.md`.

### Changed
- **Direct `ci-release` Pipeline**: Switched `AGENTS.md` and `.github/workflows/release.yml` back to tag-triggered (`v*.*.*`) blueprint packaging and updated `jarn-release` so `release` executes auto-merge, changelog/version bump, tag, and push end-to-end.
- **GitHub-Only User Quick Prompts**: Updated `README.md` and `docs/howto/workflow-multi-agent-cheatsheet.md` to use GitHub-hosted installer commands with no local checkout instructions.

## [2.1.2] - 2026-12-10

### Fixed
- **IDE Swarm & Goal Interop**: Explicitly recognized IDE execution commands (`/goal`, `/swarm`) as `autonomous` triggers and prioritized tool-native worktree/isolation before falling back to `.scratch/worktrees/<slug>` across `AGENTS.md`, `templates/AGENTS.md`, `jarn-core.md`, and `jarn-conventions.md`.

## [2.1.1] - 2026-12-10

### Added
- **Sandbox-Safe Auto-Worktree Isolation**: Mandated isolating concurrent tasks and parallel subagents inside `.scratch/worktrees/<slug>` (`git worktree add` / `git worktree remove`) in `AGENTS.md`, `templates/AGENTS.md`, `jarn-core.md`, and `jarn-conventions.md` so sandboxed agents never collide on a shared working tree or hit out-of-workspace permission blocks.

## [2.1.0] - 2026-12-10

### Added
- **Interactive-Only Jarn Version & Presence Check**: Added `- **Jarn**: \`v2.1.0\`` metadata to `AGENTS.md` requiring `interactive` agents to verify `jarn-*` skill availability and detect version drift against `assets/VERSION`, while `autonomous` subagents skip the check completely.
- **Bundled Global Migration Assets (`jarn-framework-update/assets/`)**: `install.sh` now bundles `VERSION`, `MIGRATIONS.md`, and reference templates directly inside `jarn-framework-update/assets/` across all synced native tool homes so global-mode repos can run Shadow Merge and doc migrations without a local `.agents/` directory.

## [2.0.0] - 2026-12-10

### Added
- **Jarn v2 Swarm-Native Architecture (`adr-0012`)**: Upgraded blueprint for Orchestrator + Subagents / AI Swarm workflows across Antigravity, Gemini CLI, Claude Code, and Cursor.
- **Two-Axis Control (`interactive`/`autonomous` x `safe`/`fast`)**: Preserves source-code Read-Only by Default during human chat (`interactive`) while removing human ceremony for dispatched `Task Packet` subagents (`autonomous`), paired with `safe` (production/swarm) vs `fast` (solo R&D/PoC) profiles.
- **Capability-Aware Living Draft Surgical Patching**: In `interactive` mode, apps/IDEs supporting file patching or inline-commentable plan views iterate on a single living draft via targeted line patches and emit concise chat deltas instead of re-dumping full plans.
- **Role-Agnostic AI Team Gates**: Supports human or independent AI agents across `Planner`, `Executor`, and `Reviewer` (`VERDICT: APPROVE | REQUEST_CHANGES`) roles.
- **Tool-Agnostic Automated Verification (`.agents/scripts/jarn-verify.sh`)**: POSIX sh gate runner verifying branch/mode, secret safety, `write_scope` boundaries, diff hygiene, and agent file size/language budgets.
- **Swarm Task Packet Template (`.agents/templates/scratch/task-packet.md`)** and Parallel Waves `plan.md`.
- **Native Tool-Home Global Skill Sync (`install.sh --global`)**: Syncs on-demand `jarn-*` skills directly into detected native homes (`~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) without modifying global `GEMINI.md`/`CLAUDE.md`, alongside `--local`, `--shims`, `--mode`, and `--from-local`.

### Changed
- **Machine-Dense Token Budgets (>90% L0 Reduction)**: Compressed `AGENTS.md` (<= 2,500 chars) and single `always_on` `.agents/rules/jarn-core.md` (<= 2,500 chars); consolidated remaining rules into 3 compact on-demand files (`jarn-gates.md`, `jarn-conventions.md`, `jarn-architecture.md`) and slimmed all 8 skills under 3,500 chars.
- **Scoped Subsystem Specs & Lightweight ADRs**: Upgraded `spec.md` with `write_scope`/`read_only`/`interface_contract`/`verify_cmd` Ownership Matrix and `adr.md` with `Do-Not-Undo Invariants`.
- **Extracted Stack Presets**: Moved language verification presets out of `AGENTS.md` into `docs/howto/language-presets.md`.

### Removed
- **IDE-Specific Hook & Legacy Ceremony**: Removed `.agents/hooks.json`, `.agents/scripts/hook-guard.sh`, 7 legacy v1 rule files, and default seeding of `REVIEW.md` / `DESIGN.md`.


## [0.17.0] - 2026-10-14

### Features
- **Project-Relative Path Invariant**: Mandated project-relative paths for all internal project file references, documentation links, code comments, and frontmatter synapses across `.agents/rules/jarn-coding.md`, `.agents/rules/jarn-communication.md`, and `.agents/rules/jarn-quality.md`, strictly prohibiting host-specific absolute paths (`/home/...`, `/Users/...`, `file://`) with an explicit exception for operating system filesystem concepts.

## [0.16.0] - 2026-10-11

### Changed
- **Exploration Taxonomy (`docs/exp/`)**: Transitioned `docs/drafts/` to `docs/exp/` (Explorations) for architectural spikes, discovery, and high-level planning with `YYMM-<seq>-<slug>.md` naming and YAML `id` (`exp-YYMM-<seq>`) to prevent work stagnation.
- **How-to Guides & Operations Wiki (`docs/howto/`)**: Transitioned `docs/development/` to `docs/howto/` as an actionable procedural wiki and runbook hub using Pure Slug naming (`<slug>.md`), backed by a master `README.md` table of contents and hierarchical sub-topic directories for progressive disclosure.
- **Document ID & Taxonomy Dictionary**: Established centralized Document ID Dictionary Table across `.agents/rules/jarn-naming.md` and `docs/README.md`, standardizing lowercase domain prefixes (`adr-XXXX`, `exp-YYMM-<seq>`, `issue-XXXX`) in YAML frontmatter and in-document references while keeping filenames DRY.
- **Template Metadata Standardization**: Standardized default `status` across documentation templates, added `superseded_by` support in `adr.md`, standardized `issue-XXXX` for task units in `transient-task-memory.md`, and eradicated redundant Status bullets from Markdown bodies.

## [0.15.0] - 2026-10-11

### Features
- **Scratch Hygiene Enforcement**: Added hook-guard checks and rule invariants preventing loose files directly under `.scratch/` and `.scratch/<task-slug>/`, requiring all throwaway files to reside inside `tmp/`.
- **Dual-Tier Transient Sandbox**: Defined formal topology distinguishing global task-agnostic scratch (`.scratch/tmp/`) from branch-scoped scratch (`.scratch/<task-slug>/tmp/`).

## [0.14.1] - 2026-10-10

### Changed
- **Governance (Spec is Law)**: Added `Strict Spec Adherence (No Spec, No Code)` invariant to strictly prohibit speculative coding, aliases, and unauthorized backward compatibility.

## [0.14.0] - 2026-10-09

### Features
- **Documentation Language Policy**: Added a dynamic language policy configuration to `AGENTS.md` supporting `en`, `th`, and `en-th`, and updated the framework rules to enforce it.

### Changed
- **Draft Template**: Translated the draft template (`draft.md`) from Thai to English to support international teams by default.

## [0.13.2] - 2026-10-09

### Changed
- **Status Dictionary Standard**: Transitioned inline document status postfix examples to a centralized Status Dictionary table in `jarn-naming.md` to ensure DRY compliance and prevent AI hallucination.
- **Rules & Skills Alignment**: Refactored `jarn-architecture.md`, `jarn-lifecycle.md`, `jarn-quality.md`, and `jarn-decisions` skill to strictly enforce naming referencing the Status Dictionary instead of explicit examples.

### Rejected
- **Global Installation Architecture (ADR-0011)**: Rejected `~/.jarn` global injection architecture in favor of the current `.agents` local-repo encapsulation to maintain portability.

## [0.13.1] - 2026-10-09

### Changed
- **Governance & Safety Boundaries**: Strengthened "Step 0 Branch Isolation" to mandate empirical `git branch --show-current` checks before file modification tools are invoked.
- **Workflow State Machine**: Added new **Context Switching Guard** to prevent the agent from abandoning uncommitted work when transitioning tasks.
- **Planning Lifecycle**: Added **Mandatory Planning Invariant** to enforce formal blast-radius impact analysis and execution plans before any target files are modified.
- **Directive Shortcuts**: Expanded shorthand aliases in `jarn-governance.md` to include `\a` (amend), `\s` (status), `\t` (test), `\d` (discard), `\m` (merge), and `\y` (yield/auto-pilot).

## [0.13.0] - 2026-10-08

### Added
- **Task & Spec Summary Skill (`jarn-summary`)**: Added `.agents/skills/jarn-summary` to analyze chat conversations, living specs, and task state to synthesize structured scope, status, and action item digests.
- **Drafts & Working Knowledge Taxonomy (`docs/drafts/`)**: Introduced `docs/drafts/` for active brainstorming and unclassified working knowledge, accompanied by `.agents/templates/docs/draft.md`.
- **Knowledge Preservation via Archiving (`docs/archived/`)**: Formalized archiving lifecycle to move finalized drafts containing significant reasoning to `docs/archived/` rather than discarding them.
- **Architectural Decision Record 0010**: Documented token-optimized draft lifecycle and status-in-filename protocol in `docs/adr/0010-token-optimized-draft-lifecycle.md`.

### Changed
- **ADR Lifecycle Postfixes**: Added `.rejected.md` to ADR lifecycle in `jarn-naming.md` and `jarn-architecture.md` for zero-token AI filtering of non-accepted proposals.

## [0.12.0] - 2026-10-07

### Added
- **Foundational Domain Principles**: Enforced `Data-First Design`, `State Machine Invariant`, and `Domain Isolation` in `jarn-architecture.md`.
- **Directive Shortcuts (Aliases)**: Added `\p` (Proceed), `\ok`, and `\c` (Commit) to `jarn-governance.md` for explicit execution without typing out full directives.
- **Technical Communication Standard**: Added `jarn-communication.md` enforcing the Diátaxis structure, strict word economy, and exact codebase vocabulary for all agent outputs.

### Changed
- **Ubiquitous Language Invariant**: Formalized `Domain Alignment` into a strict invariant in `jarn-naming.md` prohibiting invented synonyms.
- **Two-Pass Migration Pattern**: Mandated first introducing new interfaces before deleting legacy ones during refactors in `jarn-governance.md`.
- **Defect Inquiry Invariant**: Enforced that agents MUST present a 4-step Diagnostic Report and wait for authorization before writing bug fixes, shifting defect resolution to a read-only Inquiry Mode default.

## [0.11.0] - 2026-10-06

### Added
- **Safety Hook Guard**: `.agents/hooks.json` registers a `PreToolUse` hook (`.agents/scripts/hook-guard.sh`, POSIX sh) that denies edits and commits on `main`, force pushes, `.env` access, and root-level scratch files.

### Changed
- **Skill Authoring Alignment**: All skill descriptions use third person; `jarn-review`, `jarn-release`, and `jarn-diagnostics` gain a tickable checklist with go-back lines; `jarn-release` and `jarn-consult` gain a contents list.
- **Release Notes from CHANGELOG**: The release workflow now publishes the matching `CHANGELOG.md` version section as GitHub Release notes and fails the run if no section exists for the tag.

## [0.10.1] - 2026-10-05

### Changed
- **Declared Release Mode**: `jarn-release` now resolves a project-declared `Release Mode` (`tag-only`, `host-release`, `ci-release`) from `AGENTS.md` instead of treating platform release creation as optional. Missing mode is inferred and confirmed, or the pipeline halts, so releases no longer degrade silently to tag-only.

### Removed
- **Legacy Installer Stub (`scripts/jarn.sh`)**: Deleted the redirect stub; `install.sh` at the repository root is the only installer entrypoint. Live references in `REVIEW.md` and `docs/specs/installer-asset-distribution.md` were updated.

## [0.10.0] - 2026-10-05

### Added
- **Blueprint Release Asset Packaging (`jarn.tar.gz`)**: Automated packaging of `.agents/` and `templates/` into `jarn.tar.gz` attached to GitHub Releases for fast, lightweight distribution.
- **Living Spec for Installer Asset Distribution**: Formalized distribution architecture and fallback invariants in `docs/specs/installer-asset-distribution.md`.

### Changed
- **Root Installer Relocation (`install.sh`)**: Moved unified installer from `scripts/jarn.sh` to root `install.sh` for standard one-line curl installation (`curl -fsSL .../install.sh | sh`).
- **Dual-Tier Download Hierarchy**: Upgraded `install.sh` to download release asset `jarn.tar.gz` as primary tier with automated fallback to repository tarballs for branches and legacy tags.
- **Platform-Agnostic Release Lifecycle**: Refactored `jarn-release` skill to support standard Git tags across any Git host (GitLab, Gitea, Bitbucket, GitHub) without hard dependencies on specific platform CLIs.

## [0.9.2] - 2026-10-04

### Added
- **Unified Template Registry (`.agents/templates/`)**: Centralized all framework boilerplate templates under `.agents/templates/` (`.agents/templates/scratch/` for transient task memory and `.agents/templates/docs/` for living specs, ADRs, architecture, design, and runbooks).
- **Installer Template Synchronization**: Updated `scripts/jarn.sh` to automatically synchronize `.agents/templates/` and clean up legacy static template files from `.scratch/` and `scratch/`.

### Changed
- **Separation of Templates and Documentation**: Removed placeholder `0000-template.md` files from `docs/` and `templates/docs/`, ensuring `docs/` contains strictly production project documentation while templates are tracked in `.agents/templates/`.
- **Pure Transient Scratch Runtime**: Removed static template files from `templates/.scratch/`, ensuring `.scratch/` remains 100% dynamic runtime memory created on-demand during GATE 1.

## [0.9.1] - 2026-10-04

### Fixes
- **Scratch Templates Path**: Moved template files from `templates/scratch/` to `templates/.scratch/` to prevent seeding an un-ignored `scratch/` directory at the project root during installation or framework update.
- **Installer Cleanup**: Added automatic cleanup in `scripts/jarn.sh` for legacy `scratch/issues/0000-template.md` and `scratch/plan.md` created by earlier versions.

## [0.9.0] - 2026-10-02

### Added
- **Spec is Law & Current System Truth Invariant**: Formalized that `docs/specs/<subsystem>.md` represents permanent current subsystem truth, strictly prohibiting transient feature-request specs (e.g. `docs/specs/add-oauth.md`). Enforced that code implementations must never conflict with living specs in `README.md`, `docs/README.md`, `templates/docs/README.md`, and `.agents/rules/jarn-governance.md`.
- **Transient Task Memory & .scratch Architecture**: Established git-ignored `.scratch/<task-slug>/` directory layout (`plan.md`, `issues/`, `tmp/`), discrete issue execution, and Never Derail workflow. Codified in [docs/adr/0009-transient-task-memory-and-scratch-architecture.md](docs/adr/0009-transient-task-memory-and-scratch-architecture.md) and [docs/specs/transient-task-memory.md](docs/specs/transient-task-memory.md).
- **Zero-Token Filename Lifecycle Postfixes**: Formally specified lifecycle postfixes (`.done.md`, `.blocked.md`, `.deferred.md`, `.dropped.md`) with Anti-Cycle DAG and Max Block Depth = 2 safety invariants.
- **Root Cleanliness Invariant**: Enforced prohibition against creating temporary scripts, mock payloads, or test runners in project root; all throwaway artifacts must reside in `.scratch/<task-slug>/tmp/`.

### Changed
- **Unified Frontmatter Synapses**: Consolidated parent/related document references into YAML frontmatter `synapses: [...]` as single source of truth across all templates and ADRs, eliminating redundant body link sections.

## [0.8.1] - 2026-10-02

### Changed
- **Taxonomy Migration to docs/adr/**: Adopted `docs/adr/` as canonical taxonomy directory for Architectural Decision Records, superseding `docs/decisions/` across all rules, templates, specs, and skills.
- **ADR-0008**: Codified adoption of `docs/adr/` taxonomy in [docs/adr/0008-adopt-docs-adr-taxonomy.md](docs/adr/0008-adopt-docs-adr-taxonomy.md).

## [0.8.0] - 2026-09-29

### Added
- **Rules Frontmatter**: Added YAML frontmatter (`trigger: always_on`, `description`) to all 7 `.agents/rules/jarn-*.md` files for compliance with the Antigravity Customization System, preventing silent rule discarding.

### Changed
- **Agent File Standards**: Updated [docs/specs/agent-file-standards.md](docs/specs/agent-file-standards.md) to formally specify YAML frontmatter requirements on all `.agents/rules/*.md` files.

## [0.7.0] - 2026-09-28

### Governance & Workflow
- **Two-Tier Review Model & Working Tree Loop**: Established the Working Tree Loop as the default protocol across all tasks. Codified Plan Approval != Commit Authority, requiring explicit confirmation before committing sub-task milestones in GATE 2 (Dev Pairing), and delineated Senior/Lead Pre-Merge Audit in GATE 3 in `jarn-lifecycle.md`, `jarn-governance.md`, `jarn-git.md`, `AGENTS.md`, and `CONTRIBUTING.md`.
- **ADR-0007**: Codified Two-Tier Review Model and Working Tree Loop Protocol in [docs/adr/0007-two-tier-review-and-working-tree-loop.md](docs/adr/0007-two-tier-review-and-working-tree-loop.md).

## [0.6.2] - 2026-09-27

### Documentation & Architecture
- **Linear Version Lifecycle Philosophy**: Codified Jarn's linear version model ("A new release supersedes the previous release. Development proceeds forward on a single canonical line; Jarn does not maintain parallel version branches unless explicitly required by an external compatibility obligation.") in `README.md`, `ARCHITECTURE.md`, `templates/ARCHITECTURE.md`, and [ADR-0006](docs/adr/0006-linear-version-lifecycle.md).
- **Minimizing Concurrent State**: Formalized serial-by-default execution and graph-governed concurrency, permitting parallelism strictly when tasks are proven orthogonal via the Dependency & Blast-Radius Matrix.

## [0.6.1] - 2026-09-27

### Templates & Chores
- **Comprehensive .gitignore Template**: Expanded `templates/.gitignore` and root `.gitignore` to support polyglot runtimes (Python, Node/TS, Java/JVM, Rust, Go, C/C++), modern AI agent state/scratch directories (`.cursor/`, `.windsurf/`, `.cline/`, `.claude/`, `.gemini/`, `.agents/scratch/`), security & secret patterns, local containers/infrastructure overrides, and test coverage caches.

## [0.6.0] - 2026-09-23

### Governance & Workflow
- **Event-Driven Handoff Protocol**: Replaced static Team Topologies with a fluid Continuous Flow (default) vs Brake Flow (handoff interruption via git commit) mechanism in `CONTRIBUTING.md`, templates, and `jarn-lifecycle.md`.

### Documentation
- **README Revamp**: Overhauled README.md to serve as an inviting landing page highlighting Jarn's value propositions (AI-Native Governance, Fluid Collaboration, 3-Gate Model, Zero-Conflict Seeding) and explicit policy on external PRs vs forks.
- **Core Philosophy**: Added `Consult Before Code`, `Spec is Law`, and `Record the "Why"` explicitly to the project entrypoint.
- **ADR-0005**: Documented Event-Driven Handoff Protocol.

### Rules
- **Slug & Document Path Notation Standard**: Codified hierarchical path notation (`[Domain]-[Modifier]-[Entity]`) for file slugs across `docs/**`, ADRs, specs, and Git branches in `jarn-naming.md` to prevent conversational sentence slugs and enable alphabetical grouping.
- **3-Gate Operational Lifecycle**: Re-architected operational gates into a clean, unified, 1-based **GATE 1 → GATE 2 → GATE 3** model in `jarn-lifecycle.md` and `jarn-governance.md` (GATE 1: Living Spec & Mission Approval embedding `jarn-consult`, GATE 2: Surgical Execution & Self-Verification, GATE 3: Knowledge Capture & Pre-Merge Audit).
- **jarn-quality.md (Universal Standard)**: Renamed `jarn-testing.md` to `jarn-quality.md` (`# Universal Quality Gates & Pre-Merge Standard`) to accurately reflect its role as the universal pre-merge quality and review standard across all three gates.
- **Jarn File Immutability Invariant**: Added `Do not modify this file` notice to all `jarn-*.md` rule files and `jarn-*/SKILL.md` skill files. Downstream projects must not edit these files directly — they will be overwritten by `jarn-framework-update`. Project-specific extensions belong in `REVIEW.md` and `AGENTS.md` only.
- **Agent File Size Compliance**: Added size limit enforcement — soft limit 8,000 characters, hard limit 12,000 characters per agent file — with `wc -m` verification command in GATE 3 checklist.
- **Agent Language Purity**: Strengthened Bilingual Annotation Standard checklist item with explicit `grep` verification command to enforce English-only in `.agents/` files.

### Skills
- **jarn-framework-update Skill**: Added explicit **Ingest Updated Rules & Modular Skills** phase instructing the AI agent to re-discover and re-read all active `.agents/rules/jarn-*.md` and `.agents/skills/` immediately after installer execution to realign its operational mental model before performing shadow merges on project root files.
- **jarn-consult Skill (GATE 1)**: Integrated `jarn-consult` into GATE 1 with proactive **Brainstorming & Socratic Coaching** for junior developers (scaffolding questions for security, race conditions, edge cases, and performance), early viability triage (Proceed, Defer, or Won't Do YAGNI filter), and emergency hotfix bypass clause.
- **jarn-review Skill (GATE 3)**: Aligned review runbook to audit against `jarn-quality.md` and verify GATE 1..3 DoD compliance.

### Templates
- **templates/REVIEW.md & templates/AGENTS.md & templates/CONTRIBUTING.md**: Synchronized all templates with the 3-Gate operational model and `jarn-quality.md` universal rule references.

### Specs & Decisions
- **ADR-0004**: Updated architectural record reflecting the 3-Gate lifecycle evolution and GATE 1 Consultation/Brainstorming integration.

## [0.5.0] - 2026-09-23

### Governance
- **TASK.md Quality Bar**: Added quality criteria to GATE 2 and review checklist requiring backlog items to include specific deliverable scope. Vague entries are now explicitly prohibited.
- **Release Exception on Main**: Added explicit exception to the Step 0 Branch Isolation rule allowing `chore(release):` commits directly on `main` as a post-merge ceremony.
- **English-Only Agent Internals**: Removed all Thai heading annotations from `.agents/rules/` and `.agents/skills/` files. Clarified bilingual annotation scope to user-facing documents only, reducing token consumption per agent session.

### Skills
- **Release Composite Intent**: Redesigned `jarn-release` skill with two trigger levels: `release` (inform & confirm) and `จบงาน release` (execute full pipeline). Agent now automatically resolves pre-conditions (uncommitted changes, non-main branch) without stopping to ask at each step, while preserving all quality gates.
- **Release Branch Removal**: Release preparation now commits directly on `main` instead of requiring a `chore/release-*` branch, eliminating unnecessary ceremony for mechanical changelog-only commits.

### Scripts
- **Scenario-Aware Output**: `jarn.sh` now detects installation scenario (Greenfield, Brownfield, Update-Same, Update-Upgrade) and displays tailored output with context-appropriate next steps instead of a one-size-fits-all adoption directive.
- **Version Upgrade Hint**: Cross-version upgrades now show `v0.x.x -> v0.y.y` transition and link to CHANGELOG.md.
- **SC2115 Safety Fix**: Added `${var:?}` guard on `SHADOW_DIR` to prevent catastrophic `rm -rf /*` if the variable is empty.
- **Visual Hygiene**: Replaced emoji in script output with plain text prefixes.

### Templates
- **Standard .gitignore**: Added language-agnostic `.gitignore` template covering OS-generated files (`.DS_Store`, `Thumbs.db`) and environment secrets (`.env`, `.env.local`).

### Documentation
- **README.md**: Removed emoji from tip marker to comply with Visual Hygiene Invariant.
- **ARCHITECTURE.md**: Consolidated stale `init.sh`/`adopt.sh` references into a single Unified Installer entry pointing to `scripts/jarn.sh`.
- **TASK.md**: Refined all backlog items with specific deliverable scope per the new Quality Bar.

## [0.4.5] - 2026-09-20

### Documentation & Templates
- **Universal Documentation Templates**: Seeded standard `0000-template.md` across all 5 taxonomy directories (`docs/specs/`, `docs/decisions/`, `docs/development/`, `docs/architecture/`, and `docs/design/`).
- **Development Workflow Runbooks**: Added `0000-template.md` for developer onboarding, migration runbooks, and SOPs with standard 4-digit numbering (`docs/development/0001-*.md`).
- **Architecture & Design Templates**: Added comprehensive deep-dive templates for system topologies (`docs/architecture/0000-template.md`) and UI components (`docs/design/0000-template.md`).
- **Frontmatter Synapses Alignment**: Aligned YAML frontmatter `synapses` with header parent and related references across all templates for deterministic AI knowledge graph indexing.

## [0.4.4] - 2026-09-20

### Chores & Documentation
- **Templates**: Added a `Self-Destruct` instruction to the `DESIGN.md` AI Shadow Merge Directive to prevent meta-instructions from persisting in downstream projects.
- **Documentation**: Applied the strict Headless Constraint block to Jarn's own root `DESIGN.md` to properly represent the repository's headless nature and remove the UI-specific sections.

## [0.4.3] - 2026-09-20

### Chores & Documentation
- **Templates**: Enhanced the AI Shadow Merge Directive in `DESIGN.md` to provide a concrete, strict "Headless Backend Library" constraint block example for downstream agents to adopt when initializing non-UI projects.

## [0.4.2] - 2026-09-20

### Chores & Documentation
- **Documentation**: Refactored `README.md` to use an AI-First workflow for installation and adoption.
- **Documentation**: Removed Jarn unified installer snippet from `REVIEW.md` templates.
- **Skill Workflows**: Updated `jarn-framework-update` skill to instruct AI to be context-aware during shadow merges.
- **Templates**: Added an AI Shadow Merge Directive to `DESIGN.md` to prevent UI tokens from leaking into CLI/Backend projects.

## [0.4.1] - 2026-09-19

### Chores & Documentation
- **License**: Added MIT License to the project.
- **Documentation**: Explicitly codified TASK.md pruning rules after a release.

## [0.4.0] - 2026-09-19

### Changed
- **Agent Bootstrap**: Require downstream agents to discover and read every active Jarn rule before starting work.
- **Rule Manifest**: Designate dynamic rule discovery as authoritative while retaining a synchronized navigation manifest.
- **Skill Workflows**: Add approval checkpoints before skills modify files, update frameworks, or publish releases.
- **Framework Update Naming**: Unified installer under `scripts/jarn.sh` for unambiguous framework synchronization and shadow merge.
- **Verification Routing**: Match updater scripts under `.agents/scripts/*.sh` in the Agent Change Routing Matrix.
- **Garbage Collection**: Added automatic cleanup of legacy `.agents/rules/jarn*` and `.agents/skills/jarn-*` files in `jarn.sh` before synchronization to prevent orphaned files when Jarn renames or deletes rules.

## [0.3.2] - 2026-09-19

### Fixes
- **Scripts**: Skip `pending-merge` for project-specific root files.

## [0.3.1] - 2026-09-19

### Fixes
- **Strict Template Whitelisting**: Updated `init.sh` and `jarn-update.sh` to use an exact filename whitelist for `docs/` and root templates, preventing internal Jarn project files (like ADRs) from leaking into downstream projects.

## [0.3.0] - 2026-09-19

### Features
- **Core Architecture Overhaul**: Flattened AI rules from `.agents/rules/jarn/*.md` to `.agents/rules/jarn-*.md` for shallow scan compatibility.
- **Template Modernization**: Standardized ADR and Specs templates with YAML frontmatter.
- **Update Engine Enhancements**: Upgraded `jarn-update.sh` with `.pending-merge` template synchronization.
- Unified `init.sh` and `adopt.sh` workflows.


### Fixes
- Updated legacy rule paths in remaining docs (`CONTRIBUTING.md`, `README.md`, `CHANGELOG.md`).
- Fixed broken rule path references in Jarn skills.

## [0.2.4] - 2026-09-18

### Features
- support self-updating via internal exec state using `cmp` in `jarn-update.sh`

## [0.2.3] - 2026-09-18

### Changed
- Separated Jarn-specific documentation into root `*.md` files and provided generic templates in `templates/`.
- Fixed `adopt.sh` to correctly prioritize generic templates over root files during synchronization.

## [0.2.2] - 2026-09-18

### Fixes
- Added clean `README.md` and `CONTEXT.md` to `templates/` to prevent leaking Jarn-specific documentation into downstream projects during initialization.

## [0.2.1] - 2026-09-18

### Fixes
- **Docs**: Simplified installation instructions in `README.md` by removing the explicit `-- gh` flags, as the scripts now automatically detect private repositories and fallback to the GitHub CLI.

## [0.2.0] - 2026-09-18

### Features
- Added `jarn-release` AI skill to automate the GitHub Release lifecycle (SemVer calculation, CHANGELOG generation, and tag publishing).
- Switched default version targeting in `init.sh`, `adopt.sh`, and `jarn-update.sh` to rely on the GitHub `releases/latest` API instead of raw tags for safer consumption.
- Implemented auto-detection in installation scripts to seamlessly fallback to the `gh` CLI if the target repository is private or requires authentication.

### Fixes
- Removed fallback to `main` when tags/releases are missing; the installation scripts now fail safely with an explicit error message instead.

## [0.1.2] - 2026-09-18

### Added
- Created `templates/` directory to distribute clean stateful files (e.g., `TASK.md`, `CHANGELOG.md`) without polluting downstream projects.
- Updated `scripts/init.sh` to automatically deploy templates and remove the directory.
- Updated `scripts/adopt.sh` to safely exclude the `templates/` directory during integration.

## [0.1.1] - 2026-09-18

### Added
- **Ambiguous Directive Fallback (Safety Brake)** rule in `.agents/rules/jarn-workflow.md` to prevent execution of vague commands without prior context or explicit scoping.

## [0.1.0] - 2026-09-18

### Added
- Official **Jarn (`jarn`)** identity: AI-Driven Software Development Blueprint & Baseline Environment.
- Companion Test Invariant and Zero-Regression Guarantee in `AGENTS.md` and `REVIEW.md` requiring AI agents to automatically create unit/integration tests alongside logic modifications and verify zero breakage via Terminal logs before handoff.
- Architectural Decision Record `docs/adr/0001-project-identity-jarn.md` documenting Jarn identity adoption.
- **Why Jarn (จารย์)** philosophy and background section in `README.md`.
- Jarn Skills Suite under `.agents/skills/jarn-*/`:
  - `jarn-spec`: Interactive runbook to debate, author, and maintain vertical slice living specifications (`docs/specs/`) with Code-Spec Parity and blast-radius matrices.
  - `jarn-decisions`: Manage the lifecycle of Architectural Decision Records (`docs/adr/`) with zero-token filtering.
  - `jarn-review`: Autonomous quality gate audit runbook to inspect `git status`, map touched surfaces to the Change Routing Matrix, execute targeted verification, audit commit conventions, and synthesize pre-merge evidence.
  - `jarn-diagnostics`: Isolated defect investigation procedure bounded strictly to the living spec's blast-radius matrix without blind codebase scans.
- Jarn Update Utility script under `.agents/scripts/jarn-update.sh` for atomic downstream synchronization.
- Brownfield Adoption Command in `scripts/adopt.sh` providing a non-destructive installation workflow for existing projects: synchronizes core `.agents/` invariants, scaffolds missing governance files, stages conflicting files as `*.pending-merge`, and outputs an AI Adoption Directive for automated semantic merge.
- Non-Empty Safety Guard in `scripts/init.sh` to prevent accidental clobbering of existing codebases, rejecting non-empty targets and guiding developers to use `scripts/adopt.sh`.
- Mandatory Pre-Flight Action Guard in `AGENTS.md`, `safety.md`, and `workflow.md` strictly enforcing Step 0 Branch Isolation (`git checkout -b`) before any codebase modifications can take place.
- Mandatory Pre-Merge Audit Execution trigger in `AGENTS.md` requiring AI agents to activate `jarn-review` before declaring task completion.
- Universal Code Review & Pre-Merge Standard in `.agents/rules/jarn-review.md` extracting project-agnostic quality gates, safety invariants, targeted verification, and AI accountability rules into the syncable governance kernel.
- Targeted Verification Policy in `REVIEW.md`, `AGENTS.md`, and `.agents/rules/jarn-workflow.md` requiring verification commands to strictly match modified surfaces via `git status`.
- Semantic Numbering Invariant and Stable References Standard in `.agents/rules/jarn-standards.md`.
- System Documentation Taxonomy in `docs/README.md` (`architecture/`, `design/`, `specs/`, `decisions/`, `development/`).
- Default-to-Consultation State Machine in `AGENTS.md` and `.agents/rules/jarn-workflow.md`.
- Change Taxonomy Protocol distinguishing Spec-Altering Changes from Spec-Conforming Bug Fixes.
- Domain Glossary and Ubiquitous Language specification template in `CONTEXT.md`.
