# Domain Context & Ubiquitous Language

Official domain glossary for this project. Align variable names, DB columns, API fields, tests, and specs with canonical terms below.

| Concept | Canonical Identifier | Definition | Permitted Synonyms (Scoped) | Avoid (Prohibited) |
| :--- | :--- | :--- | :--- | :--- |
| `<Entity>` | `<entity_id>` | `<Functional meaning, boundary, and lifecycle>` | `<e.g., account_owner in billing UI only>` | `<ambiguous synonyms>` |

## Maintenance Guidelines
- **Consult Before Naming**: Check this glossary before creating models, tables, config keys, or endpoints.
- **Define During Planning**: Add newly introduced domain concepts here during `Phase 1`/`Phase 2` planning before naming code identifiers.
- **Reject Drift in Review**: Reject code or specs introducing terms listed under `Avoid`.
