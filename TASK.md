# Project Roadmap & Backlog

Project-level roadmap only. Active branch/swarm work lives in `.scratch/<task>/plan.md` and `.scratch/<task>/packets/`.

## Current Mission
- Ship **Jarn v2 (Swarm-Native Blueprint)** with 2-axis control (`interactive`/`autonomous` x `safe`/`fast`), machine-dense L0/L1/L2 context, automated verification gates, and native tool-home global skill sync.

## Backlog
- Add GitHub Actions CI workflow (`.github/workflows/ci.yml`) running `sh .agents/scripts/jarn-verify.sh --check-sizes` and `shellcheck install.sh .agents/scripts/jarn-verify.sh` on push/PR.
- Add minimal runnable example repo/fixture demonstrating 2 parallel subagent `Task Packet` waves with disjoint `write_scope`.

## Completed Milestones
- Upgraded Jarn to v2 Swarm-Native Blueprint (`feat/jarn-v2-swarm-native`).
