---
id: "exp-YYMM-01.synthesis"
parent: "docs/exp/YYMM-01-[slug].brainstorm.md"
covers_through_round: "r2"
included_files:
  - "r1-review-[agent-a]"
  - "r1-review-[agent-b]"
  - "r2-critique-[agent-a]"
  - "r2-critique-[agent-b]"
any_new_evidence_in_last_round: true
open_focus_next: [] # Empty unless Owner requests a scoped r3 round (<= max_rounds)
awaiting_owner_decision: true
---

# Brainstorm Synthesis -> exp-YYMM-01

<!-- Consolidate, Don't Flatten: preserve competing arguments and minority dissent side-by-side. Do NOT delete `*.brainstorm.r*.md` files or mutate parent `.brainstorm.md` until the Proposal Owner issues final decisions (`Owner Decision & Close`). -->

## Round Audit Trail
| Step File | Agent | Mode | New `[FACT]`/`[EVIDENCE]` | Key Shift / Contribution |
| :--- | :--- | :--- | :---: | :--- |
| `task` | `[owner]` | baseline | yes | Framed `P1..Pn` and baseline metrics |
| `r1-review-[agent-a]` | `[agent-a]` | blind | yes | [1-line summary] |
| `r1-review-[agent-b]` | `[agent-b]` | blind | yes | [1-line summary] |
| `r2-critique-[agent-a]` | `[agent-a]` | cross-critique | yes | [1-line summary] |

## Converged (Evidence-Backed Agreement)
- **`P3`**: [Shared finding backed by independent `[FACT]` / `[EVIDENCE]` citations across reviewers]

## Contested (Preserved Dissent — Side-by-Side)
- **`P1`**:
  - **Position A (`[agent-a]`)**: `[EVIDENCE]` / `[FACT]` — [Argument & proposed `P1a`]
  - **Position B (`[owner]`, `[agent-b]`)**: `[EVIDENCE]` / `[OPINION]` — [Counter-argument & trade-off]
  - **Decision Hinge**: [Exact trade-off or threshold the Owner must choose between]

## Unresolved / Missing Evidence
- **`P2`**: [Exact unverified `[ASSUMPTION]` + whether a scoped `r3-focus` check is warranted or Owner can decide directly]

## Owner Decision Prompt
- Decide final disposition (`ACCEPTED` | `AMENDED` | `REJECTED` | `DEFERRED`) for each contested/unresolved ID (`P1..Pn`) so `jarn-brainstorm` can record `Owner Decision Log`, update `target_spec`, archive the brainstorm record, and clean `.brainstorm.*.md` working files.
