# Framework Comparison & Benchmark Report

This report evaluates all **Framework Implementations** in this repository from
human, AI-agent, runtime, and platform/accessibility perspectives. Because all
eight Rust and Go desktop apps implement the same
[Feature Parity Baseline](../GLOSSARY.md) and the same unified visual design
([design reference](design-reference.md),
[ADR 0002](adr/0002-wails-visual-design-reference.md)), this repository provides
an apples-to-apples comparison across declarative, reactive WebView, retained-mode
GPU, Elm-architecture, and immediate-mode toolkits.

Terminal (`bubbletea/`) and .NET (`avalonia/`) implementations are covered in
the [Appendix](#appendix-bubble-tea-and-avalonia).

## Test Environment & Methodology

All quantitative numbers in this document were collected with a single
non-mutating run of `mise run bench`
([`scripts/benchmark-frameworks.sh`](../scripts/benchmark-frameworks.sh)).

| Field | Value |
| :--- | :--- |
| Date (UTC) | `2026-12-24T19:00:01Z` |
| Commit SHA | `8c290b556ca799d4fcef1eae82c745d4d5ebea69` |
| OS | macOS 27.2.1 (build 26B131) |
| Kernel | `Darwin 27.2.0 arm64` |
| CPU | Apple M4 (10 cores) |
| Memory | 16 GiB |
| Go | `go version go1.27.5 darwin/arm64` |
| Rust | `rustc 1.100.1 (20ddd0171 2026-11-25)` / `cargo 1.100.1 (3acc79c0c 2026-11-05)` |
| Node / pnpm | `node v26.15.1` / `pnpm 12.30.1` |
| Swift | `Apple Swift version 6.4.2 (swiftlang-6.4.2.1.9 clang-2100.4.1.1)` |
| .NET SDK | Not installed |
| shellcheck | Not installed |

### How each metric is measured

- **Source LOC:** Physical line counts (`wc -l` semantics) across source files
  only. Excludes `node_modules`, `dist`, `target`, `bin`, `obj`, lockfiles,
  generated Wails bindings/build artifacts, CI files, and Helm charts. Inline
  Rust `#[cfg(test)]` modules are split into the **Tests** column so UI and
  domain counts reflect production code.
- **Dependencies:**
  - Rust apps report direct runtime/build dependencies plus the macOS host
    resolved graph from `cargo metadata --locked --filter-platform aarch64-apple-darwin`.
    All-target `Cargo.lock` totals are noted for reference because cross-platform
    crates inflate lockfiles with Windows/Linux/Android/Wasm backends.
  - Go apps report direct vs. indirect modules from `go list -mod=readonly -m all`.
  - Wails reports Go modules and `wails/frontend` pnpm packages separately
    (`pnpm-lock.yaml` top-level `packages:`). Svelte compiles to static JS/CSS
    embedded via `//go:embed all:frontend/dist` at build time.
  - Avalonia counts `<PackageReference>` items in
    [`avalonia/MortgageCalculator.csproj`](../avalonia/MortgageCalculator.csproj);
    transitive counts require the .NET SDK.
- **Build times & binary sizes:** Every build runs inside an isolated temporary
  directory deleted on exit (`trap cleanup EXIT INT TERM`), leaving
  `git status --short` unchanged. Rust builds use a fresh `CARGO_TARGET_DIR`
  per app (`cargo build --locked --release`). Go builds use a fresh `GOCACHE`
  per app with a warm module cache (`go build -mod=readonly -ldflags="-s -w"`,
  plus `CGO_ENABLED=0` for `gogpu` and `bubbletea`). Incremental builds append a
  single comment line to one UI source file inside the temporary copy.
  Wails embeds prebuilt `wails/frontend/dist` (~436 KiB on disk, dominated by
  `Inter-Medium.ttf` at 308 KiB; Vite JS/CSS/HTML is ~87 KiB raw).
- **Live macOS runtime metrics:** Measured sequentially on an unlocked desktop
  from the release binaries:
  - **First Window (ms):** Monotonic wall delta (`CLOCK_MONOTONIC`) from process
    launch until a compiled Swift probe sees an on-screen window `>= 100×100` px
    owned by the launched PID via `CGWindowListCopyWindowInfo` (10 ms poll).
  - **RSS (MiB) & WebKit helper attribution:** After a 3.0 s settle, resident
    memory is sampled via `ps`. On macOS, `WKWebView` hosts
    `com.apple.WebKit.WebContent`, `GPU`, and `Networking` as `launchd` XPC
    services (`PPID=1`), not direct child processes of the app PID. To keep
    WebView vs. GPU comparisons honest, the harness snapshots running
    `com.apple.WebKit.*` PIDs immediately before launch and attributes newly
    spawned live helpers to that app. Independent rounding to 0.1 MiB means
    `Main + Helpers` can differ by `0.1` from `Total` (e.g., `dioxus` below).
  - **Idle CPU (%):** Delta CPU time over a 3.0 s idle window divided by wall
    duration. Reported as `main / total` (including attributed WebKit helpers).
  - Every launched process is terminated cleanly (`SIGTERM`, fallback `SIGKILL`)
    before the next app starts.

---

## Executive Summary

| Framework | Lang / Paradigm | UI LOC | Cold Build (s) | Inc. UI (s) | Binary (MiB) | First Win (ms) | Total RSS (MiB) | PR Rounds | Best For |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :--- |
| **[`wails`](../wails)** | Go + Svelte 5 / WebView | 419 | 13.68 | 0.49 | 10.90 | 704.0 | 198.1 | 2 | Fastest UI authoring & web design fidelity |
| **[`dioxus`](../dioxus)** | Rust + RSX/CSS / WebView | 533 | 34.81 | 1.02 | 6.77 | 748.6 | 186.5 | 2 | Smallest desktop binary with CSS ergonomics in Rust |
| **[`slint`](../slint)** | Rust + DSL / Native GPU | 726 | 51.16 | 3.44 | 17.18 | 709.6 | 105.6 | 1 | Best agent ergonomics, a11y & declarative native UI |
| **[`gpui`](../gpui)** | Rust + Builder / GPU | 777 | 82.03 | 1.58 | 17.28 | 572.2 | 88.7 | 2 | Lowest RSS, native text/DPI & IDE-grade GPU UI |
| **[`iced`](../iced)** | Rust + Elm / GPU | 805 | 28.66 | 1.80 | 11.00 | 548.7 | 97.2 | 2 | Predictable state architecture & fastest cold Rust build |
| **[`egui`](../egui)** | Rust + Immediate / GPU | 795 | 35.82 | 1.20 | 15.10 | 567.2 | 122.7 | 3 | Rapid debug/tool UIs & straightforward Rust hacking |
| **[`gio`](../gio)** | Go + Immediate / CGO GPU | 1,678 | 8.46 | 0.45 | 7.85 | 493.8 | 172.1 | 2 | Fastest startup & lean Go GPU dependency graph |
| **[`gogpu`](../gogpu)** | Go + Retained / Pure Go GPU | 2,420 | 5.15 | 0.40 | 13.07 | 513.4 | 130.9 | 2 | Zero-CGO Go GPU builds & fastest desktop compilation |

---

## 1. Human Readability & Maintainability

### Source LOC Breakdown

| Framework | Domain | UI & Styling | Entry / CLI | Tests | Total | UI Share of Non-Test |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `egui` | 171 | 795 | 258 | 47 | 1,271 | 65.0% |
| `iced` | 171 | 805 | 256 | 81 | 1,313 | 65.3% |
| `dioxus` | 171 | 533 | 222 | 22 | 948 | 57.6% |
| `gpui` | 132 | 777 | 134 | 126 | 1,169 | 74.5% |
| `slint` | 171 | 726 | 225 | 97 | 1,219 | 64.7% |
| `wails` | 115 | 419 | 46 | 91 | 671 | 72.2% |
| `gio` | 115 | 1,678 | 0 | 329 | 2,122 | 93.6% |
| `gogpu` | 138 | 2,420 | 0 | 759 | 3,317 | 94.6% |
| `bubbletea` | 115 | 534 | 0 | 451 | 1,100 | 82.3% |
| `avalonia` | 129 | 269 | 121 | 0 | 519 | 51.8% |

> **Key takeaway:** Identical mortgage math requires **115–171 LOC** in every
> language, yet UI & Styling spans a **5.8× range** across the eight desktop
> apps — from **419 LOC** (`wails`) to **2,420 LOC** (`gogpu`).

### Paradigm Comparison & "Design Diff" Cost

| Paradigm | Implementations | Typical Design Diff (token, spacing, or row) | Signal-to-Noise & Separation of Concerns |
| :--- | :--- | :--- | :--- |
| **Declarative Web / DSL** | `wails` (Svelte 5 + CSS), `dioxus` (RSX + CSS), `slint` (`.slint`) | **Lowest.** Change one CSS custom property or `.slint` palette entry; layout, flex ratios, sticky headers, and states stay localized in markup/styles. | **High.** Visual design lives cleanly separate from Go/Rust calculation code (`App.svelte` / `app.css`, `style.css`, `mortgage_calculator.slint`). Wails adds an async RPC boundary (`CalculatorService` promises in `$effect`), whereas Dioxus and Slint call domain logic synchronously in-process. |
| **Retained / Elm / Builder** | `gpui` (`gpui-component`), `iced` (Elm `Message` + `update` + `view`), `gogpu` (`gogpu/ui` Signals + custom painters) | **Low–Medium.** Palette tokens live cleanly in `style.rs` / `theme.go`. Adding a breakdown row updates the data array and row builder; styling custom widgets ranges from concise (`gpui`, `iced` `Style` closures) to verbose (`gogpu` `painters.go`, 1,140 LOC). | **High in `iced`/`gpui`; verbose in `gogpu`.** Iced's Elm loop (`src/gui.rs` + `controls.rs` + `display.rs` + `style.rs`) makes every state transition explicit. GPUI chains Tailwind-like builders cleanly via `gpui-component`. GoGPU cleanly separates `theme.go`, `format.go`, `ui.go`, and `painters.go`, but its v0.1 toolkit requires hand-authoring painters for sliders, switches, bars, cards, and table overlays. |
| **Immediate Mode** | `egui`, `gio` | **Medium–High.** Palette edits are still one-file (`style.rs` / `theme.go`), but layout geometry, hitboxes, focus rings, clipping rectangles, and custom widgets are intertwined with per-frame draw calls. | **Moderate in `egui`; low in `gio`.** `egui` keeps total UI at 795 LOC because built-in widgets cover much of the layout, though custom painting (`StartDrag`, painted chevron, focus locks) still concentrates inside the 620-line `gui.rs`. `gio` reaches 1,678 UI LOC (`main.go` 831 + `controls.go` 599) because achieving reference-quality sliders, pill switches, buttons, and table headers requires manual `clip.Rect`/`paint.FillShape` operations. |

### Notable Code-Level Observations

- **Wails** separates Go domain code (`calculator.go`, `models.go`, 115 LOC)
  from Svelte 5 runes (`App.svelte`, `Slider.svelte`, 243 LOC) and CSS
  (`app.css`, 152 LOC). The only subtle human-readability tax is managing
  async RPC cancellation inside `$effect` (added in PR #40).
- **Dioxus** achieves the smallest Rust UI (**533 LOC**) by pairing RSX
  components with plain CSS (`style.css`, 173 LOC), avoiding RPC boilerplate
  while keeping WebKit's layout engine.
- **Slint** keeps all UI geometry, theme switching, keyboard handling, and
  accessibility roles declarative in one 563-line `.slint` file, leaving only
  140 non-test lines of Rust glue in `src/main.rs`.
- **GPUI** reads much like Tailwind CSS in Rust (`gpui/src/gui.rs`, 515 LOC),
  though `field.rs` (137 LOC) encapsulates slider state and keyboard focus.
- **GoGPU** carries the largest UI + test footprint (2,420 UI LOC + 759 test
  LOC). Because `gogpu/ui` v0.1.59 lacks themeable internals for every control,
  `painters.go` hand-draws slider thumbs, pill endcaps, the house illustration,
  and table header overlays, while `ui_test.go` verifies layouts headlessly via
  `uitest.MockCanvas`.

---

## 2. Agent / AI Ergonomics

Grounded in repository commit history and actual `sol-loop` review transcripts
across Forgejo PRs `#36`–`#46`, `#50`, `#51`, `#53`, and `#54`.

### Web-to-Native Portability

Translating [`docs/design-reference.md`](design-reference.md) (originally
defined in CSS/HTML/SVG) varied dramatically by toolkit:

- **Direct CSS transfer (`wails`, `dioxus`):** Custom properties, CSS Grid,
  `tabular-nums`, `position: sticky`, `:focus-visible`, `border-radius`, and
  inline SVG (`house` + `chevron`) copy almost verbatim. Styling the filled
  range track takes one CSS linear gradient driven by `--fill`.
- **High-level declarative translation (`slint`, `gpui`):** Slint maps tokens
  cleanly onto properties/states and supports explicit `accessible-*`
  attributes. GPUI's utility-method builder syntax mirrors Flexbox and Tailwind
  closely, reducing mental translation cost for agents.
- **Custom widget & canvas translation (`iced`, `egui`, `gio`, `gogpu`):**
  Toolkits without CSS layout require manual implementations of proportional
  bars, custom thumb-and-ring sliders, pill switches, 3 px offset focus rings,
  and sticky-header zebra tables. Agents succeed here, but write 1.9×–5.8× more
  code and spend extra rounds on hit-testing, clipping, and focus geometry.

### API Churn, Footguns & Real `sol-loop` Review Friction

Every desktop alignment/addition PR went through `sol-loop` review with Gemini
Neon (high). The table below cites the exact round counts and defect classes
found:

| PR | Framework | Rounds | Real Defects Caught in Review (from PR history & commits) |
| :--- | :--- | ---: | :--- |
| [#39](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/39) | `wails` | 1 | Stale generated Wails 3.1.0 icons (`icons.icns`, `icon.ico`) and event index blank line dirtied `git status` after cold `wails3 build DEV=true`. |
| [#40](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/40) | `wails` | 2 | `InvisibleTitleBarHeight: 44` swallowed header switch clicks (fixed by removing it in favor of CSS `--wails-draggable: drag`/`no-drag`); missing RPC cancellation guards in `$effect`; narrow hero padding & `font-weight: 700`. |
| [#41](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/41) | `iced` | 2 | Near-zero USD dust (`$-0.00`), plural `"1 years"`, keyboard shortcuts firing when `Cmd`/`Ctrl`/`Alt` held, untoggled switch hover color. |
| [#42](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/42) | `dioxus` | 2 | `dioxus::desktop::window().drag()` triggered on non-primary mouse buttons (fixed with `MouseButton::Primary` guard). |
| [#43](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/43) | `egui` | 3 | Unicode chevron glyph mismatch (replaced with painted 3-point chevron); header drag rect overflow/focusability (bounded to `ui.max_rect().with_max_x(controls_left)` with non-focusable `Sense::DRAG`); non-clickable `"Dark Mode"` label; arrow-key table scrolling with vertical focus lock; inter-column `item_spacing.x`. |
| [#44](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/44) | `gpui` | 2 | Needed `app_owns_titlebar_drag: true` on macOS with app-driven header drag/double-click strictly outside Dark Mode switch; hardcoded `.SystemUIFont` replaced with `cx.theme().font_family.clone()`. Prior PR [#23](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/23) (closing #15) also had to enable `font-kit` on `gpui_platform` (without it, macOS text rendered with a no-op text system) and `QuitMode::LastWindowClosed`. |
| [#45](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/45) | `slint` | 1 | **Zero blocking defects.** Approved in 1 round (only minor declined nits: trailing space in empty-unit `accessible-label`, `visible-height` vs. `height` for non-default styles). |
| [#46](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/46) | `gio` | 2 | Clipped 3 dp focus rings (fixed by popping `clip.Rect` before `drawFocusRing`); clipped inner `dragRect` prevented full-thumb dragging at Min/Max; unused `gesture.Hover` fields; contrast helpers moved to `ui_test.go`. |
| [#54](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/54) | `gogpu` | 2 | `app.Window.HandleEvent` passed untranslated window-space pointer coords during slider capture (fixed via coordinate-translating wrapper); layout cache invalidation; scroll clamping; rounded pill endcaps on Metal; `datatable` v0.1.59 lacked configurable scrollbar painter / header divider color (worked around with padding & row-0 overlay). |

The two most frequent cross-framework bugs — **macOS inset title-bar dragging**
(`wails`, `egui`, `dioxus`, `gpui`) and **negative-zero `$-0.00` currency
dust** (`iced`, `slint`, `dioxus`, `bubbletea`, `gogpu`) — were codified as a
checklist in [`docs/design-reference.md`](design-reference.md) via
[PR #50](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/50).

### Compiler Feedback & Headless Testability

- **Fastest edit-verify loop:** Go apps rebuild incrementally in
  **0.40–0.49 s** (`gogpu` 0.40 s, `gio` 0.45 s, `wails` 0.49 s), versus
  **1.02–3.44 s** for Rust (`dioxus` 1.02 s, `egui` 1.20 s, `gpui` 1.58 s,
  `iced` 1.80 s, `slint` 3.44 s because `.slint` compilation triggers Rust
  re-codegeneration).
- **Strongest compile-time safety:** `slint` and `iced` catch missing bindings,
  invalid state transitions, and mismatched types before opening a window.
  `gpui` enforces strict ownership/context lifetimes, though its `font-kit`
  feature omission shows cargo feature flags remain an easy AI trap.
- **Headless UI testing:**
  - `gogpu` provides `uitest.MockCanvas`, enabling 598 LOC of headless layout
    and interaction assertions (though offscreen GPU pixmap capture deferred
    draws off-CPU when `gg/gpu` was blank-imported).
  - `gio` tests formatting, clamping, breakdown proportions, schedule slicing,
    and WCAG contrast ratios directly in `ui_test.go` (238 LOC).
  - `gpui` includes a dedicated AppKit main-thread executable test
    (`tests/macos_text.rs`, `harness = false`) verifying glyph rendering.
  - Pure visual fidelity across all 8 apps still required live macOS window
    captures and manual inspection; `CGEventPost` synthetic clicks can fail in
    headless/unprivileged agent shells (observed in PR #54).

---

## 3. Objective Build & Runtime Metrics (macOS arm64)

### Dependency Counts

| Framework | Ecosystem | Direct Runtime | Direct Build/Dev | Transitive | Total Resolved | Notes |
| :--- | :--- | ---: | ---: | ---: | ---: | :--- |
| `egui` | Cargo (Rust) | 5 | 0 | 219 | 224 | Host macOS graph (`Cargo.lock` all-target total: 438) |
| `iced` | Cargo (Rust) | 5 | 0 | 195 | 200 | Host macOS graph (`Cargo.lock` all-target total: 448) |
| `dioxus` | Cargo (Rust) | 5 | 0 | 337 | 342 | Host macOS graph (`Cargo.lock` all-target total: 616) |
| `gpui` | Cargo (Rust) | 5 | 0 | 438 | 443 | Host macOS graph (`Cargo.lock` all-target total: 722) |
| `slint` | Cargo (Rust) | 5 | 1 | 354 | 360 | Host macOS graph (`Cargo.lock` all-target total: 584) |
| `wails` (Go) | Go modules | 1 | 0 | 145 | 146 | `go list -m all` (macOS CGO for WebKit/AppKit) |
| `wails` (frontend) | pnpm / npm | 1 | 10 | 109 | 120 | `pnpm-lock.yaml` packages (build-time; Svelte compiles to static JS/CSS) |
| `gio` | Go modules | 1 | 0 | 21 | 22 | Uses CGO on macOS for AppKit/Metal/GL |
| `gogpu` | Go modules | 3 | 0 | 13 | 16 | Pure Go (`CGO_ENABLED=0` via `goffi`) |
| `bubbletea` | Go modules | 3 | 0 | 27 | 30 | Pure Go TUI (zero CGO) |
| `avalonia` | NuGet (.NET) | 6 | 1 | N/A | N/A | N/A — no local .NET SDK (`Avalonia.Diagnostics` is Debug-only) |

Go's native GPU stacks (`gogpu`: 16 modules, `gio`: 22 modules) carry roughly an
**order of magnitude fewer** resolved dependencies than Rust desktop stacks
(200–443 host crates).

### Build Times & Release Binary Sizes

| Framework | Cold Release (s) | Incremental UI (s) | Binary Size (MiB) | Binary Size (Bytes) | Notes |
| :--- | ---: | ---: | ---: | ---: | :--- |
| `egui` | 35.82 | 1.20 | 15.10 | 15,835,840 | Includes CLI mode |
| `iced` | 28.66 | 1.80 | 11.00 | 11,533,568 | Includes CLI mode |
| `dioxus` | 34.81 | 1.02 | 6.77 | 7,094,080 | Links system macOS `WKWebView` (not bundled) |
| `gpui` | 82.03 | 1.58 | 17.28 | 18,118,448 | Includes CLI mode |
| `slint` | 51.16 | 3.44 | 17.18 | 18,016,112 | Includes CLI mode |
| `wails` | 13.68 | 0.49 | 10.90 | 11,426,258 | Embeds Svelte `dist/` (~436 KiB); uses system `WKWebView` |
| `gio` | 8.46 | 0.45 | 7.85 | 8,232,370 | Uses CGO on macOS for AppKit/Metal |
| `gogpu` | 5.15 | 0.40 | 13.07 | 13,707,874 | Pure Go (`CGO_ENABLED=0`) |
| `bubbletea` | 2.80 | 0.21 | 4.33 | 4,543,346 | Pure Go TUI (`CGO_ENABLED=0`) |
| `avalonia` | N/A | N/A | N/A | N/A | N/A — no local .NET SDK |

Observations:
- **Cold compilation:** `gogpu` (**5.15 s**) is **15.9× faster** to cold-build
  in release mode than `gpui` (**82.03 s**) and **5.6× faster** than the
  fastest Rust app (`iced`, **28.66 s**).
- **Binary size caveat:** `dioxus` (6.77 MiB) and `wails` (10.90 MiB) appear
  compact on disk only because both rely on the operating system's preinstalled
  `WKWebView` runtime rather than bundling a renderer/browser engine.

### Live macOS Runtime Metrics

| Framework | First Window (ms) | Main RSS (MiB) | WebKit Helper RSS (MiB, count) | Total RSS (MiB) | Idle CPU (main / total) | Notes |
| :--- | ---: | ---: | ---: | ---: | ---: | :--- |
| `egui` | 567.2 | 122.7 | 0.0 (0) | 122.7 | 0.00% / 0.00% |  |
| `iced` | 548.7 | 97.2 | 0.0 (0) | 97.2 | 0.00% / 0.00% |  |
| `dioxus` | 748.6 | 102.1 | 84.3 (3) | 186.5 | 0.00% / 0.66% | Includes newly spawned `com.apple.WebKit.*` XPC helpers |
| `gpui` | 572.2 | 88.7 | 0.0 (0) | 88.7 | 0.00% / 0.00% |  |
| `slint` | 709.6 | 105.6 | 0.0 (0) | 105.6 | 0.00% / 0.00% |  |
| `wails` | 704.0 | 110.3 | 87.8 (3) | 198.1 | 0.00% / 0.66% | Includes newly spawned `com.apple.WebKit.*` XPC helpers |
| `gio` | 493.8 | 172.1 | 0.0 (0) | 172.1 | 0.00% / 0.00% |  |
| `gogpu` | 513.4 | 130.9 | 0.0 (0) | 130.9 | 0.00% / 0.00% |  |
| `bubbletea` | N/A | N/A | 0.0 (0) | N/A | N/A | TUI app — no GUI window |
| `avalonia` | N/A | N/A | N/A | N/A | N/A | N/A — no local .NET SDK |

Key runtime findings:
- **Hidden WebView memory cost:** Looking only at the main PID makes `dioxus`
  (102.1 MiB) and `wails` (110.3 MiB) look competitive with native GPU apps.
  Including the **3 newly spawned `com.apple.WebKit.*` XPC helpers** raises
  total RSS to **186.5 MiB** (`dioxus`) and **198.1 MiB** (`wails`) — roughly
  **2.1×–2.2×** `gpui` (**88.7 MiB**) and **1.9×–2.0×** `iced` (**97.2 MiB**).
- **Idle CPU:** Every native GPU app measured **0.00%** CPU over the 3-second
  idle window. Both WebView apps showed **0.00%** on the main process and
  **0.66%** across WebKit helper processes.
- **Startup latency:** Go native GPU apps opened windows fastest (`gio`
  **493.8 ms**, `gogpu` **513.4 ms**), followed closely by Rust GPU apps
  (`iced` **548.7 ms**, `egui` **567.2 ms**, `gpui` **572.2 ms**), with
  `wails` (**704.0 ms**), `slint` (**709.6 ms**), and `dioxus` (**748.6 ms**)
  ~150–255 ms behind.
- **Gio RSS surprise:** `gio` used **172.1 MiB** despite a 7.85 MiB binary —
  higher than every other native GPU app (`gpui` 88.7, `iced` 97.2, `slint`
  105.6, `egui` 122.7, `gogpu` 130.9).

---

## 4. UX, Platform Fidelity & Accessibility (a11y)

| Framework | Title Bar Chrome | System Appearance Sync | Font & Tabular Digits | Accessibility Semantics | CGO / Native Runtime Prereqs |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`wails`** | Inset (`MacTitleBarHiddenInset` + CSS `--wails-draggable`) | `matchMedia('(prefers-color-scheme: dark)')` | Embedded `Inter-Medium.ttf` + `tabular-nums` | **Strongest.** Full HTML/ARIA (`role="switch"`, `aria-valuetext`, `aria-expanded`, `aria-label`, `<table>`) via `WKWebView` → VoiceOver | macOS CGO + `WKWebView`; Windows WebView2; Linux WebKitGTK |
| **`dioxus`** | Inset (transparent + `window().drag()` primary-button guard) | `dark-light` crate at launch | System sans + CSS `tabular-nums` | **Strong.** Native HTML/ARIA semantics via `WKWebView` → VoiceOver | System `WKWebView` (macOS), WebView2 (Windows), WebKitGTK (Linux) |
| **`slint`** | Standard native title bar | `dark-light` crate + `Palette.color-scheme` | Platform font metrics | **Strongest native.** `accesskit` (`_macos`, `_windows`, `_unix`, `_ios`, `_winit`) + explicit `accessible-role`/`label`/`value`/`action-*` in `.slint` | Native compiler/backend; pure Rust core with platform bindings |
| **`gpui`** | Inset (`appears_transparent` + `app_owns_titlebar_drag: true`) | `Theme::sync_system_appearance` | `cx.theme().font_family` + `FontFeatures("tnum")` (requires `font-kit`!) | **Good foundation.** `accesskit` crates linked in `Cargo.lock` via `gpui` (`_macos`, `_windows`, `_unix`) | Metal/AppKit on macOS; Wayland/X11 feature flags on Linux |
| **`egui`** | Inset (fullsize content + bounded `StartDrag`) | `ctx.theme() == Theme::Dark` | Reads macOS `SFNS.ttf` + `Arial.ttf` (tabular digits fallback) | **Good foundation.** `accesskit` crates linked in `Cargo.lock` (`_macos`, `_windows`, `_unix`, `_ios`, `_winit`) | OpenGL/wgpu backends + windowing libs |
| **`iced`** | Standard native title bar | `dark-light` crate at launch | `Helvetica Neue` on macOS | **Weakest in Rust.** No `accesskit` crate in Iced 0.14's `Cargo.lock` here | Pure Rust `wgpu`/`tiny-skia` + winit |
| **`gio`** | Standard native title bar | `defaults read -g AppleInterfaceStyle` | Bundled/system shaping (`go-text/typesetting`) | **Minimal.** No explicit accessibility annotations in `gio/*.go` | **Uses CGO** on macOS (AppKit/Metal/GL); X11/Wayland/Vulkan libs on Linux |
| **`gogpu`** | Standard native title bar | `defaults read -g AppleInterfaceStyle` | Pure-Go vector/SDF font shaping | **Partial / evolving.** `github.com/gogpu/ui/a11y` implemented on `themeSwitchWidget` (`RoleSwitch`, labels, actions); v0.1 toolkit does not yet match mature `accesskit` / DOM bridges | **Zero external CGO (`CGO_ENABLED=0`)** via `goffi`; Metal/Vulkan/DX12/GLES/Software |

### Cross-Platform Packaging Notes

- **Zero-dependency Go builds:** Only `gogpu` (desktop GPU) and `bubbletea`
  (TUI) compile with `CGO_ENABLED=0` and no C/Objective-C compiler toolchain.
- **WebView trade-off:** `wails` and `dioxus` ship lean binaries and get mature
  OS accessibility, crisp text, and CSS responsiveness "for free", but require
  WebKitGTK on Linux, WebView2 on Windows, and spawn ~84–88 MiB of WebKit XPC
  helpers on macOS.
- **Wails tooling footprint:** `wails` is the only desktop app requiring a
  second language toolchain (`node` + `pnpm`) and `wails3` CLI generators,
  though `mise run setup:wails-frontend` automates the frozen build.
- **Rust CLI parity:** All five Rust desktop apps include the `--cli` mode in
  the same binary; the Go apps omit it per [GLOSSARY.md](../GLOSSARY.md).

---

## Verdict & Recommendation Matrix

| Goal / Constraint | Recommended Framework(s) | Why |
| :--- | :--- | :--- |
| **Fastest UI iteration & web design fidelity** | **`wails`** | Lowest UI LOC (419), direct CSS/Svelte authoring, native ARIA accessibility, 0.49 s Go incremental rebuilds. |
| **Web-style ergonomics inside Rust** | **`dioxus`** | Smallest Rust UI (533 LOC), smallest desktop binary (6.77 MiB), familiar RSX + CSS workflow with zero RPC boilerplate. |
| **Best overall native desktop balance (design + a11y + AI ergonomics)** | **`slint`** | Only framework approved in 1 `sol-loop` round; clean `.slint` DSL separation, explicit AccessKit semantics, 105.6 MiB RSS, 0.00% idle CPU. |
| **Lowest memory footprint & IDE-grade GPU feel** | **`gpui`** | Lowest total RSS (88.7 MiB), native OpenType `tnum` font features, Tailwind-like Rust builder ergonomics — accept the 82 s cold release build. |
| **Clean Elm architecture & fast cold Rust build** | **`iced`** | Fastest Rust cold build (28.66 s), second-lowest RSS (97.2 MiB), explicit `Message`/`update`/`view` loop — note missing AccessKit in this version. |
| **Pragmatic tool / debug UIs in Rust** | **`egui`** | Straightforward immediate-mode code and AccessKit support, though custom inset chrome and keyboard locks took 3 review rounds. |
| **Lean, zero-CGO pure-Go GPU desktop app** | **`gogpu`** | Fastest desktop cold build (5.15 s), smallest dependency tree (16 modules), `CGO_ENABLED=0` — trade-off is v0.1 API churn and 2,420 LOC of custom painters. |
| **Mature Go immediate-mode GPU app** | **`gio`** | Fastest startup (493.8 ms) and compact binary (7.85 MiB) with 22 modules — trade-off is CGO, higher RSS (172.1 MiB), and verbose drawing code (1,678 LOC). |

---

## Appendix: Bubble Tea and Avalonia

Both `bubbletea/` and `avalonia/` are outside
[ADR 0002](adr/0002-wails-visual-design-reference.md)'s desktop visual parity
scope, so they are summarized separately.

### Bubble Tea v2 (`bubbletea/`, Go TUI)

- **Measured metrics (`mise run bench`):**
  - **Source LOC:** 115 Domain, 534 UI/TUI (`main.go`), 451 Tests (`calculator_test.go`, `layout_test.go`, `main_test.go`), **1,100 total** (82.3% UI share of non-test).
  - **Dependencies:** 3 direct (`bubbletea/v2`, `bubbles/v2`, `lipgloss/v2`), 27 indirect, **30 total Go modules** (pure Go, zero CGO).
  - **Build & binary:** **2.80 s** cold release, **0.21 s** incremental UI, **4.33 MiB** (`4,543,346` bytes).
  - **Runtime:** `N/A` (terminal UI — no GUI window or WebKit helpers).
- **Trade-offs:** Fastest build and smallest binary in the entire repo, ideal
  for SSH/headless workflows and snapshot-style `View()` unit tests (see PRs
  [#38](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/38) and
  [#53](https://forgejo.michaelfischer.at/maverick/mortgage-calc/pulls/53)).
  However, text input parsing introduced non-finite (`$NaN`/`$+Inf`) and
  negative-zero edge cases that slider-only desktop UIs never expose (tracked in
  open issue #52).

### AvaloniaUI (`avalonia/`, C# / .NET 10 MVVM)

- **Static metrics (no local .NET SDK):**
  - **Source LOC:** 129 Domain (`Models/*.cs`), 269 UI & ViewModel (`Views/MainWindow.axaml` 140, `MainWindow.axaml.cs`, `MainWindowViewModel.cs` 111), 121 Entry (`Program.cs`, `ViewLocator.cs`, `App.axaml*`), **0 Tests**, **519 total** (51.8% UI share of non-test).
  - **Direct NuGet dependencies:** 6 runtime (`Avalonia`, `Avalonia.Controls.DataGrid`, `Avalonia.Desktop`, `Avalonia.Themes.Fluent`, `Avalonia.Fonts.Inter`, `CommunityToolkit.Mvvm`) + 1 Debug-only (`Avalonia.Diagnostics`). Transitive count: `N/A — no local .NET SDK`.
  - **Build times, binary size, startup, RSS, idle CPU:** `N/A — no local .NET SDK`.
- **Static readability & design assessment:** The smallest non-test codebase in
  the repository (519 LOC). Compiled XAML bindings
  (`AvaloniaUseCompiledBindingsByDefault`) plus `CommunityToolkit.Mvvm`
  `[ObservableProperty]` source generators yield crisp MVVM separation with
  very low boilerplate, built-in `DataGrid`, and `RequestedThemeVariant="Default"`.
  It has not yet been updated to the unified Wails design reference
  (uses default Fluent controls, lacks the proportional breakdown bar and unit
  tests, and retains older labels like `Total Interest Paid`).

---

## Reproducing These Benchmarks

From the repository root (after `mise run setup:wails-frontend`):

```sh
mise run bench
```

`mise run bench` is intentionally optional and is **not** part of
`mise run check` or `mise run test`. Individual sections can also be run
directly:

```sh
./scripts/benchmark-frameworks.sh --section loc
./scripts/benchmark-frameworks.sh --section deps
./scripts/benchmark-frameworks.sh --section build --app gogpu
./scripts/benchmark-frameworks.sh --section runtime --app wails
```
