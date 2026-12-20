# Domain Context & Ubiquitous Language

On-demand glossary for `jarn`. Align identifiers, specs, and docs with canonical terms below.

| Concept | Canonical Term | Definition | Avoid |
| :--- | :--- | :--- | :--- |
| Blueprint | `jarn` | Swarm-native AI development blueprint and governance framework | `boilerplate`, `skeleton` |
| Execution Mode | `interactive` / `autonomous` | Read-only human chat alignment vs background/subagent execution | `chat_mode`, `auto_mode` |
| Safety Profile | `safe` / `fast` | Production/swarm strict gates vs solo R&D/PoC fast-track | `strict`, `loose` |
| Ownership Scope | `write_scope` | Project-relative paths/globs a subsystem or subagent may mutate | `blast_files`, `owned_dirs` |
| Subagent Brief | `Task Packet` | Self-contained autonomous work unit in `.scratch/<task>/packets/` | `subtask_doc`, `ticket` |
| Brainstorm Task | `Brainstorm Spec` | Self-driving multi-agent proposal (`docs/exp/YYMM-<seq>-<slug>.brainstorm.md`) | `debate_folder`, `panel_doc` |
| Decision Lock | `Do-Not-Undo Invariant` | Explicit constraint in an active ADR preventing subagent regressions | `hard_note`, `warning` |
