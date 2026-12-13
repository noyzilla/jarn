# Project Roadmap & Backlog

Project-level roadmap only. Active branch/swarm work lives in `.scratch/<task>/plan.md` and `.scratch/<task>/packets/`.

## Current Mission
- Ship **Jarn v2 (Swarm-Native Blueprint)** with 3-phase interactive checkpoints, `Engineering Backbone` (Anti-Sycophancy), 1-to-1 `,,` hotkeys, zero-drift `,,h`/`,,e` handoffs, full `v0.1`-`v0.17` `L2` heritage rule & skill restoration, and safe v1-to-v2 project migration.

## Backlog
- Create minimal runnable example fixture (`docs/howto/` or test script) demonstrating two parallel subagent `Task Packet` waves with disjoint `write_scope` validated by `.agents/scripts/jarn-verify.sh --scope`.

## Completed Milestones
- Added GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `sh .agents/scripts/jarn-verify.sh --check-sizes` and `shellcheck` on push/PR, and hardened `release.yml` packaging.
- Completed end-to-end `a1717e3`..`v2` heritage forensic audit and restored `jarn-naming.md`, Semantic Numbering, Data-First & No Spec Drift, Inbound/Outbound Blast-Radius, Architectural Threshold & two-way ADR superseding, Expected-Reason Red & 4-part `fix:` logbooks, No Silent `tag-only` downgrade, Dirty-Tree/Re-Ingestion/Headless update guards, `docs/archived/` preservation, `TASK.md` Quality Bar, `No AI Slop`, `templates/.editorconfig`, English-only `templates/.gitignore`, `install.sh -g --rules` + `$HOME/.jarn/` machine bundle, and pure-metadata `agents-dependencies` Preflight Guard in `AGENTS.md`.
