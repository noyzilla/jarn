---
id: "exp-YYMM-01.r1-review-[agent]"
parent: "docs/exp/YYMM-01-[slug].brainstorm.md"
round: "r1"        # r1 | r2 | r3
kind: "review"     # review (r1 blind) | critique (r2 cross-critique) | focus (r3+ scoped)
agent: "[harness/model-family-tier]" # e.g. agy/gemini-carbon-high (filename slug uses --)
model: "[exact-model-id]"             # optional exact model version string
effort: "[low|medium|high]"           # optional reasoning effort tier
context_isolation: "fresh"            # fresh (no parent chat) | shared
seen_reviews: []   # MUST be [] in r1; list prior-round suffixes (e.g. ["r1-review-agy--gemini-carbon-high"]) in r2+
repro_dir: ".scratch/tmp/exp-YYMM-01/r1-review-[slug]"
new_evidence: true # true if this round adds net-new [FACT] or [EVIDENCE]; false if [OPINION]-only
---

# Brainstorm `r1-review` (`[agent]`) -> exp-YYMM-01

<!-- Rules: (1) Same-Round Blindness: NEVER read sibling `*.brainstorm.r<N>-*.md` files of your current round. (2) Challenge, Not Agree: zero rubber-stamping without independent verification. (3) Tag every claim `[FACT]`, `[EVIDENCE]`, `[ASSUMPTION]`, or `[OPINION]`. (4) Never copy unchanged baseline tables from parent. -->

## Stance Matrix
| ID | Stance (`SUPPORT` \| `CHALLENGE` \| `AMEND` \| `UNRESOLVED`) | Primary Tag | Concise Finding / Condition |
| :--- | :---: | :---: | :--- |
| `P1` | `AMEND` | `[EVIDENCE]` | [1-line condition or amendment] |

## Independent Verification & Evidence
- **Code / Specs Audited**: [Exact project-relative paths inspected]
- **Repro Executed**: `.scratch/tmp/exp-YYMM-01/r1-review-[agent]/`
- `[FACT]` [Verified code behavior, invariant, or edge case]
- `[EVIDENCE]` [Exact query/test output, sample size `n`, and delta]

## Critique & Counter-Arguments
- **`P1`**:
  - `[ASSUMPTION]` [Untested premise challenged + exact falsification check]
  - `[EVIDENCE]` [Counter-metric, failure mode, or blind spot]
  - `[OPINION]` [Trade-off judgment and proposed amendment `P1a`]

## Additional Angles & Blind Spots
- **`P_new`**: [Missing failure mode, alternative design, or constraint not covered in parent]
