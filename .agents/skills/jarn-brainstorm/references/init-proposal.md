# Reference: Initialize Brainstorm Proposal

Load ONLY when `docs/exp/<stem>.brainstorm.md` is absent and a new multi-agent brainstorm topic is opened (`,,b`).

## Procedure
- Switch off `main` onto an isolated branch `exp/<stem>` (`<stem>` = `YYMM-<seq>-<slug>`).
- Create `docs/exp/<stem>.brainstorm.md` using `assets/brainstorm.md` (fallback: `.agents/templates/docs/brainstorm.md`).
- Populate required frontmatter and sections:
  - `id`: `"exp-YYMM-<seq>"`, `intent: brainstorm`, `branch: "exp/<stem>"`
  - `brainstorm.{owner,reviewers,rounds,max_rounds,focus_next,repro_dir}` (default `rounds: ["r1", "r2"]`, `max_rounds: 3`, `repro_dir: ".scratch/tmp/exp-YYMM-<seq>"`)
  - `target_spec`: `"docs/specs/<subsys>.md"` and `target_adr`: `true | false | undecided`
  - `Brainstorm Exit Criteria` and falsifiable proposals (`P1..Pn`) with explicit falsification gates
  - Baseline evidence tagged `[FACT]`, `[EVIDENCE]`, or `[ASSUMPTION]` (immutable after creation)
- Run `jarn-verify --scope "docs/exp/<stem>.brainstorm.md"`, commit (`docs(exp): open <exp-id> brainstorm proposal`), and emit the 1-line trigger:

```text
docs/exp/<stem>.brainstorm.md ,,b
```
