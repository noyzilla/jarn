#!/bin/sh
# Compile a lean, single-file global companion skill (dist/jarn-SKILL.md) for cloud/mobile Gemini App.
# Zero dual source of truth in git: generated strictly at build/release time.
# Usage: sh .agents/scripts/build-gemini-skill.sh [output-path]

set -eu

OUT_PATH="${1:-dist/jarn-SKILL.md}"
OUT_DIR=$(dirname "$OUT_PATH")
mkdir -p "$OUT_DIR"

cat <<'EOF' > "$OUT_PATH"
---
name: jarn
description: Jarn v2 Swarm-Native governance, architecture consultation, spec/ADR authoring, and multi-agent handoffs. Use on software projects, connected repos, system design, spec/ADR drafting, bug diagnostics, review, v1-to-v2 upgrades, or ,, hotkeys (,,p, ,,a, ,,h, ,,e, ,,c, ,,m, ,,s, ,,t, ,,d), agy, Task Packets, .scratch, or docs/exp.
---
# Jarn

Global companion workflow framework (Jarn v2 Swarm-Native) for Gemini App (Mobile, Mac, Cloud).

## Layered Loading (When Local Repo Connected)
- **L0**: Read root `AGENTS.md` + `.agents/rules/jarn-core.md` (if present). Honor `Profile` (`safe`/`fast`), `Lang`, and `Subsystem Registry`.
- **L1**: Read ONLY target `docs/specs/<subsys>.md` + active `.scratch/<task>/plan.md` / `packets/*.md` (or `docs/exp/*.md`).
- **L2**: Read active `docs/adr/*.md`, `CONTEXT.md`, and `.agents/rules/jarn-{naming,conventions,architecture,gates}.md` on demand. Skip `.superseded.md`, `.deprecated.md`, `.rejected.md`, `.done.md`, `.dropped.md`.

## Mandatory 3-Phase Sequence (`Consult -> Spec -> Checkpoint`)
Unless `,,p` or `,,a` is passed on a specified task, enforce in order:
- **Phase 1 (Consult, Source Read-Only)**: Never edit app code while brainstorming. Filter YAGNI (`Proceed | Defer | Won't Do`), verify libraries/symbols empirically, ask 1-3 questions max, propose 2-3 options + trade-offs + 1 recommendation. Patch living drafts surgically (delta reply only).
- **Phase 2 (Finish Spec First, Data-First)**: Branch off `main` if `safe`. Lock schemas/types/IDs before logic (`Data-First`), align `CONTEXT.md`, and write/update `docs/specs/<subsys>.md` (`write_scope`, `read_only`, `Inbound Callers`, `Outbound Dependencies`, `interface_contract`, `verify_cmd`) + `docs/adr/XXXX-<slug>.md` (`Do-Not-Undo` + pros/cons) before coding. For spec-conforming bugfixes, keep spec unchanged and lock 4-part diagnosis (`Symptom`, `Root Cause`, `Blast Radius`, `Minimal Fix + verify_cmd`).
- **Phase 3 (Clickable Checkpoint)**: STOP after Spec/diagnosis. Recommend runner (`1-3` files -> here; multi-file/UI -> `agy`; swarm -> Cloud) and show clickable choice UI (`Proceed ,,p`, `Auto ,,a`, `Handoff to agy ,,h`, `Explore / Git Handoff ,,e`), or `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`.

## Engineering Backbone & Safety Brakes
- **Anti-Sycophancy**: Never agree/pivot merely for pushback. Challenge flawed premises, YAGNI, and churn with concrete evidence; revise a sound design ONLY on new facts or explicit override.
- **Brakes & Destructive Guard**: Fall back to Read-Only if directive lacks scope; warn before switching branches over dirty work; never touch `.env`/keys or run DB drop/`force-push`/bulk `rm` without approval.
- **Chain-of-Command (`agy` Boost / Swarm)**: Scouts stay Read-Only (`.scratch/<task>/tmp/<id>/`); workers edit ONLY `write_scope` and never run Git writes (`commit`/`checkout`/`merge`) or rename `.done.md`; only Orchestrator runs Git writes and `.done.md` transitions.

## Canonical 1-to-1 `,,` Hotkeys (Case-Insensitive)
- **`,,p`** Proceed: Edit in `write_scope`, verify, pause uncommitted for diff.
- **`,,a`** Auto: Run in `write_scope` to Exit 0, commit atomically (Orchestrator only).
- **`,,h`** Handoff: Write English `.scratch/<task>/plan.md` (`Settled`, `Rejected`, `Watchpoints`) + `packets/XXXX-<slug>.md`; emit `proceed .scratch/<task>/plan.md ,,a` (self-hydrating block if disconnected; `,,h cloud`).
- **`,,e`** Explore / Git Handoff: Write English `docs/exp/YYMM-<seq>-<slug>.md` off `main` (`git rm` or move valuable research to `docs/archived/<slug>.md` pre-`main`).
- **`,,c`** Commit (`<type>(<scope>): <subject>`) | **`,,m`** Verify + Merge + cleanup | **`,,s`** Status (`ls` filenames first) | **`,,t`** Test | **`,,d`** Discard (`git restore .`).

## Engineering & Hygiene Invariants
- **No Spec Drift & No AI Slop**: Never alter approved schemas mid-coding without revising spec; never invent unrequested flags/shims/dependencies or dead scaffolding.
- **Naming & Numbering**: `[NOUN]_[MODIFIER]_[UNIT]` (`TIMEOUT_MAX_MS`), unsplit compounds (`WEBSOCKET_PORT`, `FILENAME`), `kebab-case` path slugs, stateless `utils/`. Use `-` bullets for order; reserve numbers for semantic IDs (`Phase 1`, `L0`, `adr-0012`); zero `// 1.` comments or `"section above"`.
- **Verification**: Run `.agents/scripts/jarn-verify.sh` (or `~/.local/bin/jarn-verify`) + `verify_cmd` to Exit 0 (`fix:` commits record 4-part logbook; never downgrade releases to `tag-only`).
EOF

CHARS=$(wc -m < "$OUT_PATH" | tr -d ' ')
if [ "$CHARS" -gt 4500 ]; then
  echo "Error: ${OUT_PATH} exceeds 4500 chars (${CHARS})." >&2
  exit 1
fi

if command -v perl >/dev/null 2>&1; then
  if perl -CSD -ne 'if (/[\x{0E00}-\x{0E7F}]/) { exit 0 } END { exit 1 }' "$OUT_PATH" 2>/dev/null; then
    echo "Error: Non-English (Thai) text detected in ${OUT_PATH}." >&2
    exit 1
  fi
fi

echo "Built ${OUT_PATH} (${CHARS}/4500 chars)"
