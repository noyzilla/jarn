---
title: "Jarn Go CLI (jarn)"
status: active
owner: "jarn-cli"
tags: [spec, cli, go, verify, doctor, sync, help, embed, v2]
synapses: ["docs/adr/0013-jarn-go-cli.md", "docs/specs/agent-file-standards.md", "docs/specs/transient-task-memory.md", "AGENTS.md"]
---

# Spec: Jarn Go CLI (`jarn`)

- **Last Verified**: 2026-12-20

## Domain Vocabulary
- **Canonical Terms**: `jarn` (single-binary Go CLI), `embedded bundle` (`//go:embed all:.agents templates`), `doctor` (global surface + project dependency preflight check), `verify` (Go single-source verification gate).
- **Forbidden Synonyms**: `jarn-cli repo` (lives inside `noyzilla/jarn`), `fallback alias` (one canonical command/flag per behavior).

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `go.mod`, `embed.go`, `cmd/jarn/**`, `internal/**`, `docs/specs/jarn-cli.md`
- **`read_only`**: `docs/adr/0013-jarn-go-cli.md`, `docs/specs/agent-file-standards.md`
- **Inbound Callers**: Developers, AI agents (`agents-preflight`, `jarn-consult`, `jarn-brainstorm`, `jarn-review`), `install.sh` bootstrapper, and CI/Release workflows.
- **Outbound Dependencies**: Go standard library only (`CGO_ENABLED=0`), host `git` and POSIX `sh` (or `cmd /C` on Windows for `--cmd` execution inside `jarn verify`).
- **`interface_contract`**: Deterministic CLI exit codes (`0` = pass/help, `1` = gate/check failure, `2` = usage/invalid arguments), descriptive top-level and per-subcommand `--help` (`jarn -h`, `jarn <cmd> -h`, `jarn help <cmd>`) with local `~/.jarn/` and online GitHub Handbook references, interspersed positional/flag support on `init` and `clean`, optional `--json` output on `version`, `doctor`, and `verify`, and single source of truth replacing `.agents/scripts/jarn-verify.sh`.
- **`verify_cmd`**: `go vet ./... && go test ./... && CGO_ENABLED=0 go build -o .scratch/tmp/jarn-bin ./cmd/jarn`

## Scope & Wave Breakdown

### Wave 1 (Core MVP — Implemented)
- `jarn version [--json]`: Print installed SemVer (injected via `-ldflags "-X main.Version=X.Y.Z"` at release; defaults to `"dev"` locally).
- `jarn doctor [--check-project] [--project <dir>] [--json]`: Inspect global surfaces (`~/.jarn/VERSION`, `~/.gemini/skills`, `~/.gemini/config/rules`, `~/.claude/skills`, `~/.cursor/skills`, `~/.local/bin/jarn`) and, with `--check-project`, validate root `AGENTS.md` `agents-dependencies.jarn` SemVer compatibility.
- `jarn sync [--targets gemini,claude,cursor] [--no-rules] [--from-local <dir>]`: Sync embedded rules, `[jarn X.Y.Z]`-stamped skills, per-skill `assets/`, `$HOME/.jarn/` bundle (+ Gemini App user mirrors when present), and install `jarn-verify` compatibility shim on POSIX hosts.
- `jarn init [dir] [--mode safe|fast]`: Zero-conflict seed of clean root blueprint files (`templates/`) with zero `.agents/` Jarn boilerplate and initial `git init` if missing (accepting `[dir]` either before or after `--mode`).
- `jarn clean [dir]`: Remove only Jarn-managed files from `<dir>/.agents/` while preserving custom project files (refuses to run inside the Jarn source repo itself).
- `jarn verify [--mode safe|fast] [--pre-merge] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<cmd>"] [--json]`: Enforce branch isolation (`safe` mode rejects dirty `main`, auto-detecting `Profile`, `Safety Profile`, or `Safety` in `AGENTS.md`), secret/key leak checks, `git diff --check`, rename-aware `write_scope` matching, root hygiene, recursive `--pre-merge` `docs/exp/` crystallization, `.scratch/` loose-file hygiene, tiered character ceilings (`AGENTS.md`/`templates/AGENTS.md` `<= 2500`, `jarn-core.md` `<= 3000`, combined `L0 <= 5000`, L2 rules `<= 6000`, `SKILL.md` `<= 6000` with frontmatter `name <= 64` / `description <= 1024`, `references/*.md` `<= 8000`), Thai Unicode purity (`U+0E00..U+0E7F`), and optional `--cmd`.
- `jarn help [command]` / `jarn -h` / `jarn <command> -h`: Print human- and AI-readable command descriptions, workflows, exit codes (`0`/`1`/`2`), and local (`~/.jarn/`) + GitHub Handbook links to `stdout` with Exit `0`.

### Wave 2 (Planned Token-Saving State Automation)
- `jarn status [--json]`: Zero-token scan of `.scratch/*/plan.md`, `packets/*.md`, and `docs/exp/*.md`.
- `jarn brainstorm new|next|check <stem>`: Monotonic `YYMM-<seq>-<slug>` allocation, next-step state resolution, and `seen_reviews` / `new_evidence` validation.
- `jarn handoff new|check <slug>`: Scaffold cold-start `.scratch/` or `docs/exp/*.handoff.md` packets and reject unresolved placeholders.

## Acceptance & Verification
- **Happy Path**: `go vet ./...`, `go test ./...`, and `CGO_ENABLED=0 go build` succeed cleanly with zero external deps; `.scratch/tmp/jarn-bin verify --mode safe --check-sizes` and `.scratch/tmp/jarn-bin help verify` exit `0`.
- **Edge / Error Path**: Invalid SemVer constraints or unknown `--mode` values fail fast with Exit `2` (no silent fallbacks), dirty `main` in `safe` mode fails `verify`, out-of-scope edits fail `--scope`, Thai text in `.agents/` fails `--check-sizes`, and `clean` refuses to strip the Jarn source repo itself.
- **Automated Command**: `go vet ./... && go test ./... && CGO_ENABLED=0 go build -o .scratch/tmp/jarn-bin ./cmd/jarn` -> Exit `0`.
