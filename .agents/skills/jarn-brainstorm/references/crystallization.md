# Reference: Owner Decision & Crystallization

Load ONLY when the Proposal Owner submits final dispositions (`ACCEPTED` | `AMENDED` | `REJECTED` | `DEFERRED`) on `<stem>.brainstorm.synthesis.md`.

## Procedure
- Merge `Consolidation Map` and `Owner Decision Log` (including overridden dissent rationale) into `<stem>.brainstorm.md`.
- Remove round and synthesis sidecars:

```sh
git rm docs/exp/<stem>.brainstorm.r*.md docs/exp/<stem>.brainstorm.synthesis.md
```

- Author or update `target_spec` (`docs/specs/<subsys>.md`) with every `ACCEPTED`/`AMENDED` contract.
- Author `docs/adr/XXXX-<slug>.md` when a cross-cutting `Do-Not-Undo` invariant is warranted (`origin_exp` + two-way `synapses` with the archived record; keep `docs/archived/` out of `Spec` `synapses`).
- Set `crystallization.resolved_to` in `<stem>.brainstorm.md` frontmatter and archive the record:

```sh
git mv docs/exp/<stem>.brainstorm.md docs/archived/<stem>.md
```

- Run `jarn-verify --mode safe --pre-merge`, commit, and present the `Phase 3` checkpoint (`,,p` | `,,a` | `,,h`).
