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

Measured on macOS 27.2.1 (Apple M4, 16 GiB) against application revision `26a6578`. See the full
[framework comparison and benchmark report](docs/framework-comparison.md) for
readability, AI-agent ergonomics, `sol-loop` review findings, accessibility,
and the Bubble Tea appendix.

| Framework | UI LOC | Cold Build (s) | Binary (MiB) | First Win (ms) | Total RSS (MiB) | Best For |
| :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| **[Wails v3](./wails)** | 419 | 15.54 | 9.01 | 655.4 | 197.8\* | Lowest UI LOC, web fidelity & HMR |
| **[Dioxus](./dioxus)** | 521 | 45.90 | 6.77 | 886.6 | 179.6\* | Compact Rust binary with CSS ergonomics |
| **[AvaloniaUI](./avalonia)** | 644 | 2.53 | 84.23† | 2002.4 | 176.0 | C# MVVM and compiled XAML bindings |
| **[Slint](./slint)** | 726 | 67.82 | 17.18 | 658.7 | 105.7 | Best AI ergonomics, a11y & declarative native UI |
| **[GPUI](./gpui)** | 809 | 108.33 | 17.30 | 516.4 | 89.0 | Lowest RSS & native text/DPI |
| **[Iced](./iced)** | 805 | 37.68 | 11.00 | 539.6 | 97.0 | Clean Elm loop & fast cold Rust build |
| **[egui](./egui)** | 795 | 48.56 | 15.10 | 631.7 | 122.8 | Rapid tool/debug UIs in Rust |
| **[Gio](./gio)** | 1,678 | 9.41 | 7.85 | 494.2 | 172.0 | Fastest startup & small CGO Go graph |
| **[GoGPU](./gogpu)** | 2,420 | 6.10 | 13.07 | 525.3 | 131.4 | Zero-CGO Go GPU, smallest dependency graph |

† Avalonia's 84.23 MiB executable embeds .NET. The **102.87 MiB** distribution includes
three native libraries. Self-contained publishing avoids the native compiler
requirements of NativeAOT. The framework-dependent publish needs an installed
runtime and totals **26.62 MiB**. Both totals exclude PDBs.

\* Includes three new macOS WebKit helpers per app (88.3 MiB for Wails,
84.1 MiB for Dioxus). Run `mise run bench` on an unlocked Mac after
[setting up Avalonia](#net-version-avaloniaui) for the full comparison.
Without a local SDK, the harness still reports Avalonia LOC and dependencies.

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
- `mise run check:scripts` runs `bash -n` on each file matching `scripts/*.sh`
  and lints them all with ShellCheck.
- `mise run check` runs all five checks. Use `mise run test` for just the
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
Avalonia is GUI-only. Its [local mise configuration](avalonia/mise.toml)
pins the .NET 10 SDK independently of the Go and Rust checks. From the
repository root, install the SDK, verify the solution, and launch the app.

```bash
cd avalonia
mise trust && mise install
mise run check
mise exec -- dotnet run
```

The local check restores both projects in locked mode, verifies formatting,
builds with warnings as errors, and runs xUnit. Use `mise run test` from
`avalonia/` for the tests alone.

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
Slint, Gio, GoGPU and AvaloniaUI).

### Light Mode

![Light Mode showing the default $1,712.69 Total Monthly Payment](docs/design-reference/wails-light.png)

### Dark Mode

![Dark Mode with the same loan and payment breakdown](docs/design-reference/wails-dark.png)
