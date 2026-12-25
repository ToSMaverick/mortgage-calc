# Independent Framework Implementations and Hybrid `mise` Tooling

Status: accepted

Each **Framework Implementation** in this repository remains an independent, self-contained application directory (no root Cargo workspace, no shared Rust core crate, and no shared Go module), while shared language toolchains and verification tasks are managed through a hybrid `mise` layout.

## Context

This repository compares developer experience, ergonomics, and structure across multiple Rust, Go, and .NET GUI/TUI frameworks. Extracting shared domain code into a root workspace or shared library would couple every framework's build graph, edition, and dependency resolution together—making individual framework upgrades (such as breaking `egui`, `iced`, `wails`, or `bubbletea` updates) harder to isolate and making each directory less useful as a standalone reference.

At the same time, keeping tool versions (`go`, `rust`, `node`, `pnpm`, `golangci-lint`) and verification commands consistent across all Go and Rust implementations requires a single reproducible entry point without forcing every developer or agent to install optional platform-specific CLIs or the .NET SDK.

## Decision

1. **Independent per-framework projects:** Keep each Framework Implementation self-contained with its own manifest, lockfile, domain calculation code, and tests. Do not introduce a root Cargo workspace or shared Go module.
2. **Hybrid `mise` layout:**
   - A root `mise.toml` pins the exact versions of shared Go, Rust, and frontend toolchains (`go`, `rust`, `node`, `pnpm`, `golangci-lint`) and defines the non-mutating repository check and test entry points (`mise run check`, `mise run test`, plus language-scoped tasks).
   - App-specific CLIs that are only needed for one framework (such as `task` and `wails3` for `wails/`) live in that framework's local `mise.toml` rather than the root.
   - Alongside the local CLI pins in [wails/mise.toml](../../wails/mise.toml), [avalonia/mise.toml](../../avalonia/mise.toml) pins the .NET SDK through `core:dotnet` and defines local `check` and `test` tasks. Keep the solution, test project and both NuGet lockfiles inside `avalonia/`. The root `mise.toml` stays .NET-free so Go and Rust workflows do not require the SDK.

## Considered Options

- **Root Cargo workspace + shared core crate:** Rejected because it couples framework dependency trees and removes the self-contained per-framework layout.
- **Per-folder `mise.toml` only (no root `mise.toml`):** Rejected because it duplicates `go`/`rust` version pins across 8+ directories and leaves no single `mise run check` entry point.
- **Single monolithic root `mise.toml` including `.NET`, `wails3`, and `dx`:** Rejected because it forces heavy optional toolchain installs for unrelated work.

## Consequences

- `calculator.rs`/`models.rs` (Rust) and `calculator.go`/`models.go` (Go) remain intentionally duplicated across implementations; domain formula changes must be applied consistently and verified by each implementation's unit tests.
- Every Go and Rust implementation can be built and verified either independently in its own directory or collectively via root `mise run check`.
- Because this repository is publicly mirrored to GitHub, all `mise.toml` files and build instructions remain completely standalone with no external private repository dependencies.
