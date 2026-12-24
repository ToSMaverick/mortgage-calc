# Mortgage Calculator - Multi-Framework Comparison

A simple mortgage calculator implemented in various Rust, Go and .NET GUI frameworks to compare developer experience, performance, and architectural patterns.

This project is a port and expansion of the original [GitLab DevSecOps Rust Mortgage Calculator](https://gitlab.com/gitlab-da/tutorials/security-and-governance/devsecops/rust/mortgage-calculator).

## Frameworks Included

| Framework | Language | Paradigm | Rendering | Status |
| :--- | :--- | :--- | :--- | :--- |
| **[egui / eframe 0.38.1](./egui)** | Rust | Immediate Mode | GPU (wgpu/glow) | Original |
| **[iced 0.14.0](./iced)** | Rust | Retained Mode (Elm) | GPU (wgpu/tiny-skia) | Ported |
| **[Dioxus 0.7.10](./dioxus)** | Rust | Reactive (React-like) | WebView/Native (Blitz) | Ported |
| **[GPUI 0.3](./gpui)** | Rust | Retained Mode (gpui-component) | GPU (Native) | Ported |
| **[Slint 1.19.1](./slint)** | Rust | Declarative DSL | GPU/Software | Ported |
| **[AvaloniaUI](./avalonia)**| C# / .NET | MVVM (XAML-based) | Skia/Direct2D | Ported |
| **[Wails v3](./wails)** | Go | Reactive (Svelte 5) | WebView | Ported |
| **[Gio 0.10](./gio)** | Go | Immediate Mode | GPU (Native) | Ported |
| **[GoGPU (gogpu/ui 0.1)](./gogpu)** | Go | Retained Mode (Signals) | GPU (wgpu/Metal/Vulkan/DX12) | Ported |
| **[Bubble Tea v2](./bubbletea)** | Go | TUI (Terminal) | Terminal (ANSI) | Ported |

## Framework Comparison Summary

Measured on macOS 27.2.1 (Apple M4, 16 GiB) at commit `8c290b5`. See the full
[framework comparison and benchmark report](docs/framework-comparison.md) for
readability, AI-agent ergonomics, `sol-loop` review findings, accessibility,
and the `bubbletea`/`avalonia` appendix.

| Framework | UI LOC | Cold Build (s) | Binary (MiB) | First Win (ms) | Total RSS (MiB) | Best For |
| :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| **[Wails v3](./wails)** | 419 | 13.68 | 10.90 | 704.0 | 198.1\* | Fastest UI authoring & web fidelity |
| **[Dioxus](./dioxus)** | 533 | 34.81 | 6.77 | 748.6 | 186.5\* | Compact Rust binary with CSS ergonomics |
| **[Slint](./slint)** | 726 | 51.16 | 17.18 | 709.6 | 105.6 | Best AI ergonomics, a11y & declarative native UI |
| **[GPUI](./gpui)** | 777 | 82.03 | 17.28 | 572.2 | 88.7 | Lowest RSS & native text/DPI |
| **[Iced](./iced)** | 805 | 28.66 | 11.00 | 548.7 | 97.2 | Clean Elm loop & fast cold Rust build |
| **[egui](./egui)** | 795 | 35.82 | 15.10 | 567.2 | 122.7 | Rapid tool/debug UIs in Rust |
| **[Gio](./gio)** | 1,678 | 8.46 | 7.85 | 493.8 | 172.1 | Fastest startup & small CGO Go graph |
| **[GoGPU](./gogpu)** | 2,420 | 5.15 | 13.07 | 513.4 | 130.9 | Zero-CGO Go GPU & fastest desktop build |

\* Includes 3 newly spawned macOS `com.apple.WebKit.*` XPC helper processes
(`wails`: 87.8 MiB, `dioxus`: 84.3 MiB). Run `mise run bench` to reproduce
these metrics without mutating the repository (optional; not part of
`mise run check` or `mise run test`).

## Features

- **Monthly Payment Breakdown:** Principal & Interest, Property Tax, Home Insurance, PMI, and HOA Fee.
- **Loan Statistics:** Loan-to-Value (LTV) ratio, Total Loan Cost, and Total Interest.
- **Amortization Schedule:** Dynamic table showing the full life of the loan.
- **Dark Mode Support:** Automatic system theme detection and manual toggles (where applicable).
- **CLI Mode:** Core logic remains accessible via command line (in Rust versions).

## Verify the Go and Rust applications

Install [mise](https://mise.jdx.dev/getting-started.html) and the native build
dependencies for your platform's desktop frameworks. Run these commands from
the repository root in a POSIX shell.

```sh
mise trust && mise install
mise run setup:wails-frontend
mise run check
```

Run setup once per checkout and again after frontend changes. It runs
`pnpm --dir wails/frontend install --frozen-lockfile` and builds the assets
that Wails embeds at compile time. Both `node_modules` and `dist` are ignored.

- `mise run check:rust` checks formatting, runs Clippy with warnings denied,
  and tests egui, Iced, Dioxus, Slint and GPUI.
- `mise run check:go` checks formatting, runs vet and golangci-lint, and tests
  Bubble Tea, Gio, GoGPU and Wails.
- `mise run check:wails-frontend` runs Svelte diagnostics.
- `mise run check:wails-version` verifies that the Wails Go module, CLI and
  frontend runtime pin the same exact version.
- `mise run check` runs all four checks. Use `mise run test` for just the
  Rust and Go tests.

Checks and tests leave the working tree clean. Each application uses its own
manifest and lockfiles. Avalonia has a separate .NET setup.

## How to Run

### Rust Versions (egui, iced, dioxus, slint, gpui)
Each Rust application uses Edition 2024 and its own Cargo lockfile. Use the
Rust toolchain pinned in `mise.toml`. From any of the five application
directories, run the desktop UI or calculate a payment in the terminal.

```bash
cargo run --locked
cargo run --locked -- --cli calculate --property-value 300000 --down-payment 60000 --interest-rate 5.5
```
The Dioxus CLI (`dx`) is optional for desktop development.

For GPUI, run these commands from `gpui/`. Append `--amortization --payments 24` to print the first two years of payments.

### Go Versions (wails, gio, gogpu, bubbletea)
Ensure you have the Go toolchain installed.

```bash
cd <framework-dir>
go run .
```
For Wails development, install the local Task and Wails CLI pins from the
repository root.

```sh
cd wails
mise trust && mise install
mise exec -- wails3 dev
```

### .NET Version (AvaloniaUI)
Ensure you have the .NET 10.0 SDK (or newer) installed.

```bash
cd avalonia
dotnet run
```

## Project Structure

Each subdirectory is a self-contained project, but they all share the same core calculation logic:
- **Rust:** Located in `src/calculator.rs` and `src/models.rs`.
- **C#:** Ported to `Models/MortgageCalculator.cs` and `Models/MortgageModels.cs`.
- **Go:** Ported to `calculator.go` and `models.go`.
- **TUI:** Implemented in `bubbletea/main.go`.

## Credits

Based on the tutorial project by [GitLab DA](https://gitlab.com/gitlab-da).  
Expanded with modern Rust (Dioxus, Slint) and .NET (Avalonia 11) implementations.

## Screenshots

See the [Wails visual design reference](docs/design-reference.md) and
[ADR 0002](docs/adr/0002-wails-visual-design-reference.md) for the unified
desktop visual design across both themes (targeting egui, Iced, Dioxus, GPUI,
Slint, Gio and GoGPU).

### Light Mode

![Light Mode showing the default $1,712.69 Total Monthly Payment](docs/design-reference/wails-light.png)

### Dark Mode

![Dark Mode with the same loan and payment breakdown](docs/design-reference/wails-dark.png)
