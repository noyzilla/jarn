---
id: "adr-0013"
title: "Single-Binary Go CLI (jarn) with Embedded Blueprint Assets"
status: active
date: 2026-12-20
tags: [adr, cli, go, zero-dep, global-mode, token-efficiency]
synapses: ["docs/specs/jarn-cli.md", "docs/adr/0012-swarm-native-v2-architecture.md", "AGENTS.md"]
---

# ADR-0013: Single-Binary Go CLI (`jarn`) with Embedded Blueprint Assets

## Context
Jarn v2 operates Global-First (`~/.jarn/`, `~/.gemini/skills/`, `~/.claude/skills/`, `~/.cursor/skills/`) with `agents-dependencies` preflight checks in downstream `AGENTS.md` files. Previously, lifecycle and verification mechanics relied on separate shell scripts (`install.sh`, `jarn-verify.sh`) and multi-step AI filesystem scans for preflight, status, and brainstorm sequencing.

## Decision
Introduce a pure-Go (`CGO_ENABLED=0`), zero-external-dependency single binary **`jarn`** (`cmd/jarn/`) housed directly inside the `noyzilla/jarn` repository using `//go:embed` to bundle `.agents/`, `templates/`, and `version.txt`.

## Do-Not-Undo Invariants
- **Single Repository:** Keep `jarn` CLI inside `noyzilla/jarn` (never split into a separate `jarn-cli` repository) to eliminate version drift between CLI validation logic and blueprint assets.
- **Zero External Dependencies (Stdlib Only):** Implement SemVer, frontmatter extraction, glob matching, sync, and verification strictly with the Go standard library so builds stay reproducible, offline-friendly, and free of third-party supply-chain bloat.
- **Pure `CGO_ENABLED=0` Cross-Compilation:** Release targets MUST remain statically linked (`darwin/{arm64,amd64}`, `linux/{arm64,amd64}`) for seamless execution on macOS hosts and ephemeral Linux Cloud VMs.
- **Transition Compatibility:** Retain `.agents/scripts/jarn-verify.sh` and `install.sh` (thin bootstrapper) until Wave 1 achieves 1:1 parity across CI and downstream projects.
- **No Cloud Duplication:** `jarn` verifies machine-installed assets on disk (`jarn doctor --check-project`) rather than duplicating Jarn rules into Cloud skills.

## Consequences
- **Positive:**
  - Single-command deterministic preflight (`jarn doctor --check-project --json`) and verification (`jarn verify`) drastically reduce AI token spend and tool round-trips.
  - Strict SemVer constraint evaluation (`^`, `~`, `>=`, exact) and Unicode/glob checks replace fragile POSIX `sed`/`grep` parsing.
  - Matches operator CLI ergonomics established by `oops` and `saphan`.
- **Negative:**
  - Introduces a Go build/test step and multi-arch release matrix alongside existing shell checks.
  - First-time machines still require a thin bootstrap (`install.sh` or prebuilt release binary download).
