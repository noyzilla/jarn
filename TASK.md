# Project Roadmap & Backlog

Project-level roadmap only. Active branch/swarm work lives in `.scratch/<task>/plan.md` and `.scratch/<task>/packets/`.

## Current Mission
- Ship **Jarn v2 (Swarm-Native Blueprint)** with 2-axis control (`interactive`/`autonomous` x `safe`/`fast`), adaptive checkpoints & 1-to-1 `,,` hotkeys, zero-drift `,,h`/`,,e` handoffs, restored `L2` heritage rules (`jarn-naming.md`, `Numbering Invariant`, `Engineering Backbone`), and safe v1->v2 project migration.

## Backlog
- Scan full commit history from `a1717e3` to `d5d2f17` once `agy` quota resets to verify any additional high-leverage v1 rules worth restoring into `L2`.
- Add minimal runnable example repo/fixture demonstrating 2 parallel subagent `Task Packet` waves with disjoint `write_scope`.

## Completed Milestones
- Added GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `sh .agents/scripts/jarn-verify.sh --check-sizes` and `shellcheck` on push/PR, and hardened `release.yml` packaging.
- Restored `jarn-naming.md` (`on_demand`), Semantic Numbering & Payload Preservation invariants, `Engineering Backbone` (Anti-Sycophancy), tiered `L2` ceilings (`5,000`/`5,500`), hardened `jarn-verify.sh` gates, `install.sh -g --rules` + `~/.local/bin/jarn-verify`, and `.agents/scripts/build-gemini-skill.sh` (`dist/jarn-SKILL.md`).
