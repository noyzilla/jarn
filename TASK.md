# Project Roadmap & Backlog

Project-level roadmap only. Active branch/swarm work lives in `.scratch/<task>/plan.md` and `.scratch/<task>/packets/`.

## Current Mission
- Ship **Jarn v2 (Swarm-Native Blueprint)** with 2-axis control (`interactive`/`autonomous` x `safe`/`fast`), adaptive checkpoints & 1-to-1 `,,` hotkeys, zero-drift `,,h`/`,,e` handoffs, and safe v1->v2 project migration.

## Backlog
- Add minimal runnable example repo/fixture demonstrating 2 parallel subagent `Task Packet` waves with disjoint `write_scope`.

## Completed Milestones
- Added GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `sh .agents/scripts/jarn-verify.sh --check-sizes` and `shellcheck` on push/PR, and hardened `release.yml` packaging.
