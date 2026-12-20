---
title: "Installer and Asset Distribution"
status: active
owner: "installer"
tags: [spec, installer, distribution, release, ci, global, preflight, go-cli, v2]
synapses: ["CONTEXT.md", "install.sh", "docs/specs/jarn-cli.md", "README.md", ".github/workflows/ci.yml", ".github/workflows/release.yml", "docs/adr/0003-shadow-merge-architecture.md", "docs/adr/0012-swarm-native-v2-architecture.md", "docs/adr/0013-jarn-go-cli.md"]
---

# Spec: Installer and Asset Distribution

- **Last Verified**: 2026-12-20

## Domain Vocabulary
- **Canonical Terms**: `Zero-Conflict Seeding` (copy missing root files without overwriting existing ones), `Machine Jarn Bundle` (`$HOME/.jarn/`), `Machine Bootstrap Installer` (`install.sh`), `Single-Binary Go CLI` (`jarn`).
- **Forbidden Synonyms**: `overwrite mode`, `.pending-merge`, `cloud jarn bundle`, `jarn.tar.gz`.

## Ownership Matrix & Blast Radius (Swarm Contract)
- **`write_scope`**: `install.sh`, `templates/**`, `.github/workflows/*.yml`, `README.md`, `docs/specs/installer-asset-distribution.md`
- **`read_only`**: `AGENTS.md`, `docs/specs/jarn-cli.md`, `docs/specs/agent-file-standards.md`, `docs/adr/0003-shadow-merge-architecture.md`, `docs/adr/0012-swarm-native-v2-architecture.md`, `docs/adr/0013-jarn-go-cli.md`
- **Inbound Callers**: Developers running `install.sh` on fresh machines (`curl | sh`) or `jarn update` on installed machines, Turn-1 `agents-dependencies` Preflight Guards checking `[jarn X.Y.Z]` / `$HOME/.jarn/VERSION`, and GitHub Actions CI/Release workflows.
- **Outbound Dependencies**: POSIX `sh`, `curl` / `gh` CLI, `sha256sum` / `shasum`, Go toolchain (`--from-local` and CI/Release), and GitHub Releases API.
- **`interface_contract`**: Thin `install.sh` Day-0 bootstrap flags (`--targets`, `--no-rules`, `--gh`, `--from-local`), 6-target static Go release binaries (`darwin/{arm64,amd64}`, `linux/{arm64,amd64}`, `windows/{amd64,arm64}` `.exe`) + `checksums.txt`, and `jarn` CLI handoff for `update`, `sync`, `init`, `clean`, `doctor`, and `verify`
- **`verify_cmd`**: `sh -n install.sh`

## Scope & Domain Rules
- **Purpose**: Governs machine-wide bootstrap installation via the thin POSIX `sh` `install.sh` script, static cross-platform `jarn` Go binary distribution via GitHub Releases, CI/Release automation, and separation between machine setup (`install.sh` + Gemini App preflight) and project operations (`jarn` CLI).
- **Invariants**:
  - **Thin POSIX `sh` Bootstrapper**: `install.sh` MUST execute under pure POSIX `sh` (`set -eu`, `shellcheck -s sh` clean), strictly responsible for installing the `jarn` binary to `~/.local/bin/jarn` (or `${JARN_INSTALL_DIR}`) and invoking `jarn sync`. Project initialization (`jarn init`), cleanup (`jarn clean`), diagnostics (`jarn doctor`), and verification (`jarn verify`) live solely in the Go binary (`docs/specs/jarn-cli.md`).
  - **Asset Distribution Hierarchy**:
    - **Release Binary (Default)**: Detect OS/arch (`darwin`/`linux`, `arm64`/`amd64`), fetch `jarn-${OS}-${ARCH}` and `checksums.txt` from GitHub Releases (`curl` default, auto-fallback to `gh` if API returns non-200 and `gh` is available, or forced via `--gh`), verify SHA-256, install mode `755`, and run `jarn sync`.
    - **Windows Distribution**: Release workflow publishes `jarn-windows-{amd64,arm64}.exe` for manual download or WSL2 use; `install.sh` rejects unsupported OS names with Exit `1`.
    - **Local Build (`--from-local <dir>`)**: Build `CGO_ENABLED=0 go build -trimpath -o "${BIN_PATH}" ./cmd/jarn` using the local Go toolchain and run `jarn sync`.
  - **Embedded Payload & Skill Version Stamping (`[jarn X.Y.Z]`)**:
    - All `.agents/` and `templates/` assets are embedded directly inside the `jarn` binary via `//go:embed all:.agents templates` (`embed.go`). No standalone `jarn.tar.gz` or `version.txt` is shipped.
    - Release builds inject the Git tag SemVer via `-ldflags "-X main.Version=${SEMVER}"` (local builds default to `"dev"`).
    - `jarn sync` stamps `[jarn ${SEMVER}] ` at the start of each synced `jarn-*/SKILL.md` `description:` field, writes `~/.gemini/config/rules/jarn-*.md` (unless `--no-rules`), populates `${HOME}/.jarn/` and existing `${HOME}/.gemini/users/*/.jarn/` sandbox mirrors, and writes a 2-line POSIX `~/.local/bin/jarn-verify` shim on non-Windows hosts. Global `~/.gemini/GEMINI.md` and `~/.claude/CLAUDE.md` are never modified (`ADR-0012`).
  - **Clean Project Initialization (`jarn init <dir>`)**:
    - Zero-conflict seeds `templates/` into `<dir>`, stamping `agents-dependencies.jarn: "^${SEMVER}"` and `--mode safe|fast` without writing `.agents/` Jarn files into the downstream project.
  - **Verification & CI (`.github/workflows/ci.yml`)**:
    - CI runs `go vet ./...`, `go test ./...`, `CGO_ENABLED=0 go build ./cmd/jarn`, `go run ./cmd/jarn verify --check-sizes --cmd "sh -n install.sh"`, and `shellcheck -s sh install.sh`.

## State Machine / Flow
- **Flow**: `Parse Flags (--targets, --no-rules, --gh, --from-local)` -> (`--from-local`: `go build` | remote: `Detect Platform` -> `Resolve Latest Tag` -> `Download Binary + checksums.txt` -> `Verify SHA-256` -> `Move to ~/.local/bin/jarn`) -> `Print Version` -> `Execute jarn sync [--targets ...] [--no-rules]`.
- **Failure / Rollback**: Temporary download directories (`mktemp -d`) are trapped on `EXIT INT TERM`; failed downloads, missing checksum entries, or SHA-256 mismatches abort with Exit `1` before replacing `${BIN_PATH}`.

## Interface & Data Contracts
- **CLI Usage (`install.sh`)**:
  - `sh install.sh [--targets gemini,claude,cursor] [--no-rules] [--gh] [--from-local <dir>]`
- **Project & Verification Commands (`jarn` Go CLI)**:
  - `jarn update [--check] [--version <vX.Y.Z>] [--targets gemini,claude,cursor] [--no-rules] [--json]`
  - `jarn init <dir> [--mode safe|fast]`
  - `jarn clean [dir]`
  - `jarn doctor [--check-project] [--json]`
  - `jarn sync [--targets gemini,claude,cursor] [--no-rules]`
  - `jarn verify [--mode safe|fast] [--pre-merge] [--scope "glob1,glob2"] [--check-sizes] [--cmd "<verify_cmd>"]`
  - `jarn version`
- **Release Packaging Contract (`.github/workflows/release.yml`)**:
  - Build static `CGO_ENABLED=0` binaries for `darwin/arm64`, `darwin/amd64`, `linux/arm64`, `linux/amd64`, `windows/amd64` (`.exe`), and `windows/arm64` (`.exe`), generate `checksums.txt`, and attach all assets to the GitHub Release (zero `jarn.tar.gz`).
- **Errors**: Exit `2` on unknown `install.sh` flags; Exit `1` on unsupported OS/arch, unresolved release tags, missing/mismatched checksums, or missing Go toolchain under `--from-local`.

## Acceptance & Verification
- **Happy Path**: `sh -n install.sh` and `go run ./cmd/jarn verify --check-sizes --cmd "sh -n install.sh"` exit `0`; `install.sh` installs `jarn` and invokes `jarn sync` cleanly.
- **Edge / Error Path**: Unknown flags fail fast with Exit `2`; unsupported OS/arch or SHA-256 mismatch aborts with Exit `1` without touching `${BIN_PATH}`.
- **Automated Command**: Run `sh -n install.sh`; MUST exit `0`.
