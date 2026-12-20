# Reference: Round Protocol (`r1` / `r2` / `r<N>-focus`)

Load ONLY when authoring a reviewer round file (`r1-review-<agent>.md`, `r2-critique-<agent>.md`, or `r<N>-focus-<agent>.md`).

## Allowed Reads & Blindness Lock
- **Round `r1` (`r1-review-<agent>.md` absent & no `r2` started):**
  - Read ONLY `<stem>.brainstorm.md`, `target_spec`, active ADRs, and target code/data.
  - NEVER open, read, or grep any sibling `*.brainstorm.r1-*.md` file. Set `seen_reviews: []`.
- **Round `r2` (all `reviewers` `r1-review-*` exist & `r2-critique-<agent>.md` absent):**
  - Read `<stem>.brainstorm.md` + all `*.brainstorm.r1-review-*.md`.
  - NEVER open, read, or grep any sibling `*.brainstorm.r2-*.md` file.
- **Scoped Focus `r<N>` (`N >= 3`):**
  - Run ONLY when `focus_next` / `open_focus_next` is non-empty AND `N <= max_rounds`.
  - Read `<stem>.brainstorm.md`, prior `< r<N>` round files, and latest `.synthesis.md`; NEVER read sibling `*.r<N>-*.md` files.

## Writing & Standalone Turn Exit
- Create `docs/exp/<stem>.brainstorm.<step>-<agent>.md` using `assets/brainstorm-round.md` (fallback: `.agents/templates/docs/brainstorm-round.md`).
- Store throwaway repro scripts/queries strictly under `.scratch/tmp/<exp-id>/<step>/`.
- Verify claims empirically against code/data and critique weak reasoning or untested assumptions in `r1` files and the root proposal (bare agreement is banned).
- Tag every claim `[FACT]` (verified code/schema), `[EVIDENCE]` (reproducible test/query metric + sample `n`), `[ASSUMPTION]` (unverified premise + falsification check), or `[OPINION]` (trade-off preference).
- Set `new_evidence: true | false` accurately for Zero-Delta Stop evaluation.
- Standalone turn (not under parallel Orchestrator): run `jarn-verify --scope "docs/exp/<target-file>"`, commit (`docs(exp): add <exp-id> <step> [<agent>]`), show clickable **Stage Choice UI** (auto-dispatch via Bridge/Subagents, consolidate, scoped `r3`, or Owner Decision), and emit 1-line fenced `text` trigger:

```text
docs/exp/<stem>.brainstorm.md ,,b
```
