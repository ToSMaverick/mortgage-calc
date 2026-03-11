# Mortgage Calculator - Multi-Framework Comparison

A simple mortgage calculator implemented in various Rust and .NET GUI frameworks to compare developer experience, performance, and architectural patterns.

This project is a port and expansion of the original [GitLab DevSecOps Rust Mortgage Calculator](https://gitlab.com/gitlab-da/tutorials/security-and-governance/devsecops/rust/mortgage-calculator).

## Frameworks Included

| Framework | Language | Paradigm | Rendering | Status |
| :--- | :--- | :--- | :--- | :--- |
| **[egui](./egui)** | Rust | Immediate Mode | GPU (wgpu/glow) | Original |
| **[iced](./iced)** | Rust | Retained Mode (Elm) | GPU (wgpu/tiny-skia) | Ported |
| **[Dioxus 0.7](./dioxus)** | Rust | Reactive (React-like) | WebView/Native (Blitz) | Ported |
| **[Slint](./slint)** | Rust | Declarative DSL | GPU/Software | Ported |
| **[AvaloniaUI](./avalonia)**| C# / .NET | MVVM (XAML-based) | Skia/Direct2D | Ported |
| **[Wails v3](./wails)** | Go | Reactive (Svelte 5) | WebView | Ported |
| **[Gio](./gio)** | Go | Immediate Mode | GPU (Native) | Ported |
| **[Bubble Tea](./bubbletea)** | Go | TUI (Terminal) | Terminal (ANSI) | Ported |

## Features

- **Monthly Payment Breakdown:** Principal & Interest, Property Tax, Home Insurance, PMI, and HOA.
- **Loan Statistics:** Loan-to-Value (LTV) ratio, Total Loan Cost, and Total Interest Paid.
- **Amortization Schedule:** Dynamic table showing the full life of the loan.
- **Dark Mode Support:** Automatic system theme detection and manual toggles (where applicable).
- **CLI Mode:** Core logic remains accessible via command line (in Rust versions).

## How to Run

### Rust Versions (egui, iced, dioxus, slint)
Ensure you have the Rust toolchain installed.

```bash
cd <framework-dir>
cargo run
```
*Note: For **Dioxus**, it is recommended to use the CLI: `dx run`.*

### Go Versions (wails, gio, bubbletea)
Ensure you have the Go toolchain installed.

```bash
cd <framework-dir>
go run .
```
*Note: For **Wails**, it is recommended to use the CLI: `wails3 dev` or `wails3 build`.*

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
Expanded with modern Rust (Dioxus 0.7, Slint 1.9) and .NET (Avalonia 11) implementations.

## Screenshots

![Mortgage Calculator Screenshot](egui/screenshot.png)