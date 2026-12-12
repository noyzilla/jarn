---
name: jarn-consult
description: "Interactive-mode discovery, surgical living-draft patching, adaptive pre-execution checkpoints, and ,,h / ,,e handoff packaging. Never loaded by autonomous subagents."
---

# Skill: jarn-consult

## Use When
- `interactive` mode only: ambiguous requirements, trade-offs, multi-round planning, parking explorations (`,,e`), or packaging cross-agent handoffs (`,,h`).
- Never load in `autonomous` subagent runs.

## Procedure
1. **Keep Source Read-Only:** Never edit application source code or dispatch subagents during consultation unless an explicit execution hotkey (`,,p` or `,,a`) was supplied.
2. **Classify Scope:** `spike` (answer only), `bounded` (compact spec update), or `architectural` (new subsystem/contracts/waves).
3. **Clarify Concisely:** Read relevant `docs/specs/`, active `docs/adr/`, or resumed `docs/exp/` file first. Ask only high-leverage missing questions (1-3 max).
4. **Living Draft & Surgical Patching (When App/IDE Supports It):**
   - Maintain a single living draft (native IDE plan view, `.scratch/<task>/plan.md`, or `docs/exp/YYMM-<seq>-<slug>.md`).
   - Apply **surgical line patches** on revisions; reply in chat with a brief 2-4 line delta + remaining questions (never re-dump the full plan).
5. **Present Trade-offs, Waves & Recommended Runner:** Propose 2-3 options with concrete trade-offs and 1 recommendation (YAGNI). Map disjoint `write_scope` waves (`A ∩ B == ∅`) and recommend the optimal target (`gemini-direct`, `agy-interactive`, `agy-swarm`, or `cloud-autonomous`).
6. **Adaptive Pre-Execution Checkpoint (Once Plan Settles):**
   - **Preferred (Native UI):** Invoke the host app's native clickable choice/question widget offering the applicable actions labeled with their canonical hotkeys: `Proceed (,,p)`, `Auto (,,a)`, `Handoff to agy (,,h)`, or `Park / Git Handoff (,,e)`.
   - **Fallback (Plain Text Chat):** Emit a compact 1-line prompt: `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`.
7. **Handoff & Park Execution (Machine-Dense English):**
   - **`,,h` (Local Shared-Disk Handoff):** Update agreed `docs/specs/` if spec-altering, write `.scratch/<task>/plan.md` (`Decision Context`: `Settled`, `Rejected`, `Watchpoints`) + `.scratch/<task>/packets/XXXX-<slug>.md` in **Machine-Dense English**, and output a 1-line trigger (`resume .scratch/<task>/plan.md` or `proceed .scratch/<task>/plan.md`; emit a single self-hydrating English block if disk is disconnected). Use `,,h cloud` for cloud packet packaging.
   - **`,,e` (Park Exploration / Cross-Machine Git Handoff):** Anytime mid-consultation or before switching machines/Cloud VMs, ensure a non-`main` branch (`exp/<slug>` or `feat/<slug>` in `safe` mode) and write `docs/exp/YYMM-<seq>-<slug>.md` in **Machine-Dense English** capturing `Evaluated Options` (`[*]`, `[!]`, `[ ]`), `Open Questions`, `write_scope`, and `verify_cmd` so remote machines can resume via `git pull` with zero `rsync` (`git rm` file before merging to `main`).
