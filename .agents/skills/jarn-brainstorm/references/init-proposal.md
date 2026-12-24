# Reference: Initialize Brainstorm Proposal

Load ONLY when `docs/exp/<stem>.brainstorm.md` is absent and a new multi-agent brainstorm topic is opened (`,,b`).

## Procedure
- Switch off `main` onto an isolated branch `exp/<stem>` (`<stem>` = `YYMM-<seq>-<slug>`).
- Create `docs/exp/<stem>.brainstorm.md` using `assets/brainstorm.md` (fallback: `.agents/templates/docs/brainstorm.md`).
- Populate required frontmatter and sections:
  - `id`: `"exp-YYMM-<seq>"`, `intent: brainstorm`, `branch: "exp/<stem>"`
  - `brainstorm.{owner,reviewers,rounds,max_rounds,focus_next,repro_dir}` (default `rounds: ["r1", "r2"]`, `max_rounds: 3`, `repro_dir: ".scratch/tmp/exp-YYMM-<seq>"`; use `<harness>/<model-family>[-<tier>]` IDs)
  - `target_spec`: `"docs/specs/<subsys>.md"` and `target_adr`: `true | false | undecided`
  - `Brainstorm Exit Criteria` and falsifiable proposals (`P1..Pn`) with explicit falsification gates
  - Baseline evidence tagged `[FACT]`, `[EVIDENCE]`, or `[ASSUMPTION]` (immutable after creation)
- Run `jarn-verify --scope "docs/exp/<stem>.brainstorm.md"` and commit (`docs(exp): open <exp-id> brainstorm proposal`).
- Before dispatching any reviewers automatically, show the **Pre-Dispatch Picker** (`references/orchestrator-dispatch.md`) so the Owner selects harness/models (or manual-only), unless explicit reviewers were already supplied. Emit the 1-line trigger:

```text
docs/exp/<stem>.brainstorm.md ,,b
```
