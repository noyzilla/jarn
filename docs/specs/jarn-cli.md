---
title: "Jarn Go CLI (jarn)"
status: active
owner: "jarn-cli"
tags: [spec, cli, go, verify, doctor, sync, update, help, embed, v2]
synapses: ["docs/adr/0013-jarn-go-cli.md", "docs/specs/agent-file-standards.md", "docs/specs/installer-asset-distribution.md", "docs/specs/transient-task-memory.md", "AGENTS.md"]
---

# Spec: Jarn Go CLI (`jarn`)

- **Last Verified**: 2026-12-20

## Domain Vocabulary
- **Canonical Terms**: `jarn` (single-binary Go CLI), `embedded bundle` (`//go:embed all:.agents templates`), `doctor` (global surface + project dependency preflight check), `update` (self-update binary from GitHub Releases + global `sync`), `verify` (Go single-source verification gate).
- **Forbidden Synonyms**: `jarn-cli repo` (lives inside `noyzilla/jarn`), `fallback alias` (one canonical command/flag per behavior), `jarn-framework-update` (retired skill superseded by `jarn update` + `jarn clean` + `jarn init`).

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `go.mod`, `embed.go`, `cmd/jarn/**`, `internal/**`, `docs/specs/jarn-cli.md`
- **`read_only`**: `docs/adr/0013-jarn-go-cli.md`, `docs/specs/agent-file-standards.md`
- **Inbound Callers**: Developers, AI agents (`agents-preflight`, `jarn-consult`, `jarn-brainstorm`, `jarn-review`), `install.sh` Day-0 bootstrapper, and CI/Release workflows.
- **Outbound Dependencies**: Go standard library only (`CGO_ENABLED=0`), GitHub Releases API (`net/http` + `crypto/sha256`, optional `gh` CLI fallback), host `git`, and POSIX `sh` (or `cmd /C` on Windows for `--cmd` execution inside `jarn verify`).
- **`interface_contract`**: Deterministic CLI exit codes (`0` = pass/help/check, `1` = runtime/gate/check failure, `2` = usage/invalid arguments), descriptive top-level and per-subcommand `--help` (`jarn -h`, `jarn <cmd> -h`, `jarn help <cmd>`) with local `~/.jarn/` and online GitHub Handbook references, interspersed positional/flag support on `init` and `clean`, optional `--json` output on `version`, `doctor`, `update`, and `verify`, and single source of truth replacing `.agents/scripts/jarn-verify.sh` and `jarn-framework-update`.
- **`verify_cmd`**: `go vet ./... && go test ./... && CGO_ENABLED=0 go build -o .scratch/tmp/jarn-bin ./cmd/jarn`

## Scope & Wave Breakdown

### Wave 1 (Core CLI — Implemented)
- `jarn version [--json]`: Print installed SemVer (injected via `-ldflags "-X main.Version=X.Y.Z"` at release; defaults to `"dev"` locally).
- `jarn doctor [--check-project] [--project <dir>] [--json]`: Inspect global surfaces (`~/.jarn/VERSION`, `~/.gemini/skills`, `~/.gemini/config/rules`, `~/.claude/skills`, `~/.cursor/skills`) and, with `--check-project`, validate root `AGENTS.md` `agents-dependencies.jarn` SemVer compatibility (directing outdated machines to run `jarn update`).
- `jarn update [--check] [--version <vX.Y.Z>] [--targets gemini,claude,cursor] [--no-rules] [--json]`: Query GitHub Releases (`noyzilla/jarn`, with `gh` fallback when unauthenticated API access fails), compare against installed SemVer and `~/.jarn/VERSION`, optionally exit `0` after reporting status under `--check`, or download the matching `jarn-<os>-<arch>[.exe]` + `checksums.txt` into the executable's directory, verify SHA-256 fail-closed, atomically replace `os.Executable()` (using `.old` rename swap on Windows), and execute `<new_binary> sync` so global rules, skills, and `~/.jarn/` update in one command.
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
- **Happy Path**: `go vet ./...`, `go test ./...`, and `CGO_ENABLED=0 go build` succeed cleanly with zero external deps; `jarn update --check`, `jarn update` against a verified SHA-256 fixture server, `.scratch/tmp/jarn-bin verify --mode safe --check-sizes`, and `.scratch/tmp/jarn-bin help update` exit `0`.
- **Edge / Error Path**: Invalid SemVer constraints (`--version bad`) or unknown `--mode` values fail fast with Exit `2` (no silent fallbacks); missing `checksums.txt` or SHA-256 mismatch aborts `jarn update` with Exit `1` without modifying the existing binary; dirty `main` in `safe` mode fails `verify`; out-of-scope edits fail `--scope`; Thai text in `.agents/` fails `--check-sizes`; `clean` refuses to strip the Jarn source repo itself.
- **Automated Command**: `go vet ./... && go test ./... && CGO_ENABLED=0 go build -o .scratch/tmp/jarn-bin ./cmd/jarn` -> Exit `0`.
