---
title: Agent File Standards (v2 Machine-Dense)
status: active
tags: [spec, agent-rules, token-budget, v2]
synapses: ["AGENTS.md", ".agents/rules/jarn-core.md", ".agents/scripts/jarn-verify.sh", "docs/adr/0012-swarm-native-v2-architecture.md"]
---

# Specification: Agent File Standards

- **Last Verified**: 2026-12-10
- **Owner / Subsystem**: `agent-standards`

## Ownership Matrix (Swarm Contract)
- **`write_scope`**: `.agents/rules/*.md`, `.agents/skills/*/SKILL.md`, `AGENTS.md`, `templates/AGENTS.md`, `docs/specs/agent-file-standards.md`
- **`read_only`**: `docs/adr/0012-swarm-native-v2-architecture.md`, `.agents/scripts/jarn-verify.sh`
- **`interface_contract`**: Character ceilings and language rules enforced by `.agents/scripts/jarn-verify.sh --check-sizes`
- **`verify_cmd`**: `sh .agents/scripts/jarn-verify.sh --check-sizes`

## Invariants & Token Budgets
All machine-readable agent files MUST be **English-only**, **zero emojis**, and **machine-dense** (imperative bullets, compact tables, exact paths/commands; zero filler prose, zero "Core Philosophy" essays).

| File Class | Path Pattern | Hard Ceiling (chars) | Loading Tier |
| :--- | :--- | :---: | :--- |
| Root Entry | `AGENTS.md`, `templates/AGENTS.md` | `<= 2,500` | L0 (Always) |
| Core Always-On Rule | `.agents/rules/jarn-core.md` | `<= 2,500` | L0 (Always) |
| On-Demand Rules | `.agents/rules/jarn-*.md` (non-core) | `<= 3,000` | L2 (On-Demand) |
| On-Demand Skills | `.agents/skills/jarn-*/SKILL.md` | `<= 3,500` | L2 (On-Demand) |

## Authoring Rules
- **L0 Budget:** `AGENTS.md` + `jarn-core.md` combined MUST stay `<= 5,000` chars (~1,200 tokens).
- **Frontmatter:**
  - Rules: `trigger: always_on` (ONLY for `jarn-core.md`) or `trigger: on_demand`, plus `description`.
  - Skills: `name` and concise `description`.
  - `AGENTS.md`: no YAML frontmatter.
- **No Thai / Emojis in `.agents/`:** `grep -rn '[ก-๙]' .agents/rules/ .agents/skills/` must return empty.
- **Project-Relative Paths Only:** Never commit host-absolute paths (`/Users/...`, `/home/...`).

## Verification Criteria
- `sh .agents/scripts/jarn-verify.sh --check-sizes` exits `0`.
- Every file under `.agents/rules/` and `.agents/skills/` satisfies its character ceiling above.
