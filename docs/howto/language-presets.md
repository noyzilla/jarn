# Language & Stack Verification Presets

Copy the matching commands into the **Core Verification Commands** section of your project's `AGENTS.md`.

## Go
- **Setup**: `go mod download && go mod verify`
- **Test**: `go test -race ./...`
- **Lint**: `go vet ./... && golangci-lint run`
- **Build**: `go build ./...`

## Node.js / TypeScript (pnpm / bun)
- **Setup**: `pnpm install` (or `bun install`)
- **Test**: `pnpm test` (or `bun test`)
- **Lint**: `pnpm run lint`
- **Build**: `pnpm run build`

## Python (uv / pytest / ruff)
- **Setup**: `uv sync`
- **Test**: `uv run pytest`
- **Lint**: `uv run ruff check && uv run ruff format --check`
- **Build**: `uv build`

## Rust (Cargo)
- **Setup**: `cargo check`
- **Test**: `cargo test`
- **Lint**: `cargo clippy --all-targets -- -D warnings && cargo fmt --check`
- **Build**: `cargo build --release`

## Java / Kotlin (Gradle)
- **Setup**: `./gradlew build -x test`
- **Test**: `./gradlew test`
- **Lint**: `./gradlew check`
- **Build**: `./gradlew assemble`
