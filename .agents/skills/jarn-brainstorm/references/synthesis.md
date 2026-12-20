# Reference: Non-Flattened Synthesis

Load ONLY when configured `rounds` are complete (or Zero-Delta Stop / `max_rounds` triggered / consolidate requested) and `<stem>.brainstorm.synthesis.md` is absent or stale.

## Procedure
- Read `<stem>.brainstorm.md` + all existing `docs/exp/<stem>.brainstorm.r*.md` round files.
- Write `docs/exp/<stem>.brainstorm.synthesis.md` using `assets/brainstorm-synthesis.md` (fallback: `.agents/templates/docs/brainstorm-synthesis.md`).
- Group every material point into three non-flattened buckets:
  - **`Converged`**: independently verified agreement backed by `[FACT]`/`[EVIDENCE]`.
  - **`Contested`**: competing `[EVIDENCE]` and dissent preserved side-by-side (never average or smooth away disagreement).
  - **`Unresolved`**: open questions lacking empirical proof or requiring Owner trade-off judgment.
- Do NOT mutate `<stem>.brainstorm.md` and do NOT delete `.brainstorm.r*.md` files during synthesis.
- Run `jarn-verify --scope "docs/exp/<stem>.brainstorm.synthesis.md"`, commit (`docs(exp): synthesize <exp-id>`), pause for **Owner Decision**, and show clickable choices (`Accept/Amend/Reject/Defer`, optional scoped `r<N>` if `N <= max_rounds` and `focus_next` is non-empty).
