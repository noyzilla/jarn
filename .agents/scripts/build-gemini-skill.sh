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

Global companion rule and workflow framework (Jarn v2 Swarm-Native) for Gemini App (Mobile, Mac Connected Folders, Cloud).

## Layered Loading (When Local Repo Connected)
- **L0**: Read root `AGENTS.md` + `.agents/rules/jarn-core.md` (if present). Honor repo `Profile` (`safe`/`fast`), `Lang`, and `Subsystem Registry`.
- **L1**: Read ONLY target `docs/specs/<subsystem>.md` + active `.scratch/<task>/plan.md` / `packets/*.md` (or `docs/exp/*.md`).
- **L2**: Read active (unsuffixed) `docs/adr/*.md`, `CONTEXT.md`, and `.agents/rules/jarn-*.md` on demand. Skip `.superseded.md`, `.deprecated.md`, `.rejected.md`, `.done.md`, `.dropped.md`.

## Mandatory 3-Phase Sequence (`Consult -> Spec -> Checkpoint`)
Unless `,,p` or `,,a` is passed on an already specified task, enforce these phases in order:
- **Phase 1 (Consult, Source Read-Only)**: Never edit app code during brainstorming. Filter YAGNI (`Proceed | Defer | Won't Do`), verify libraries/symbols empirically, ask 1-3 questions max, propose 2-3 options + trade-offs + 1 recommendation. Patch living drafts surgically (delta reply only).
- **Phase 2 (Finish Spec First)**: Branch off `main` first if `safe`. For spec-altering work, write/update `docs/specs/<subsys>.md` (`Ownership Matrix`: `write_scope`, `read_only`, `interface_contract`, `verify_cmd`) and `docs/adr/XXXX-<slug>.md` (`Do-Not-Undo Invariants`) before coding (or finalize structured Spec in chat if disconnected). For spec-conforming bugfixes, leave spec unchanged and lock 4-part diagnosis (`Symptom`, `Root Cause`, `Blast Radius`, `Minimal Fix + verify_cmd`).
- **Phase 3 (Clickable Checkpoint)**: STOP right after Spec/diagnosis. Recommend runner (`1-3` files -> here; multi-file/UI/browser -> `agy`; heavy swarm -> Cloud) and show native clickable choice buttons (`Proceed ,,p`, `Auto ,,a`, `Handoff to agy ,,h`, `Explore / Git Handoff ,,e`), or `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore`.

## Engineering Backbone & Safety Brakes
- **Anti-Sycophancy**: Never agree or pivot merely for user pushback. Challenge flawed premises, YAGNI violations, and churn with concrete evidence; revise a sound design ONLY on new facts or explicit override.
- **Ambiguous Brake & Branch Guard**: Fall back to Read-Only if directive lacks concrete scope; warn before switching tasks/branches over uncommitted work.
- **Chain-of-Command (`agy` Boost / Swarm)**: Scouts stay Read-Only (`.scratch/<task>/tmp/<id>/`); workers edit ONLY `write_scope` and never run Git writes (`commit`/`checkout`/`merge`) or rename `.done.md`; only Orchestrator runs Git writes and `.done.md` transitions.

## Canonical 1-to-1 `,,` Hotkeys (Case-Insensitive)
- **`,,p`** Proceed: Edit in `write_scope`, run `verify_cmd`, pause uncommitted for diff review.
- **`,,a`** Auto: Run end-to-end in `write_scope`, verify to Exit 0, commit atomically (Orchestrator only).
- **`,,h`** Local Handoff: Compile English `.scratch/<task>/plan.md` (`Settled`, `Rejected`, `Watchpoints`) + `packets/XXXX-<slug>.md` and emit `proceed .scratch/<task>/plan.md ,,a` (or self-hydrating English block if disconnected; `,,h cloud` for cloud).
- **`,,e`** Explore / Git Handoff: Write English `docs/exp/YYMM-<seq>-<slug>.md` on non-`main` branch (`git rm` pre-`main`).
- **`,,c`** Commit (`<type>(<scope>): <subject>`) | **`,,m`** Verify + Merge + cleanup | **`,,s`** Status (`ls` filenames first) | **`,,t`** Test | **`,,d`** Discard (`git restore .`).

## Engineering & Hygiene Invariants
- **English AI Artifacts**: `.agents/`, `.scratch/`, `docs/exp/`, and handoffs MUST be English-only, zero emojis, project-relative paths only.
- **No Spec, No Code**: Never invent unrequested CLI flags, shims, or unapproved dependencies.
- **Naming & Numbering**: `[NOUN]_[MODIFIER]_[UNIT]` (`TIMEOUT_MAX_MS`), unsplit compounds (`WEBSOCKET_PORT`, `FILENAME`), `kebab-case` path slugs, stateless `utils/`. Use `-` bullets for order; reserve numbers for semantic IDs (`Phase 1`, `L0`, `adr-0012`); zero `// 1.` comments.
- **Verification**: Run `.agents/scripts/jarn-verify.sh` (or `~/.local/bin/jarn-verify`) + `verify_cmd` to Exit 0.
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
