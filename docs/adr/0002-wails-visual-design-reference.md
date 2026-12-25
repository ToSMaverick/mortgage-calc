# Wails as the desktop visual design reference

Status: accepted

## Context

The [Feature Parity Baseline](../../GLOSSARY.md) defines what users can do.
A consistent layout and vocabulary also help users compare toolkits with the
same loan and appearance settings.

## Decision

Use the Wails/Svelte [visual design reference](../design-reference.md) in both
themes. Aim for 80–95% visual parity in egui, Iced, Dioxus, GPUI, Slint, Gio, GoGPU and Avalonia.
Prioritize information order, legibility, control behavior and numeric alignment.
Allow native window chrome, font metrics and drawing primitives to vary.
Only the Bubble Tea TUI is outside this decision.

## Consequences

Each implementation owns its styling, controls, calculations and tests under
[ADR 0001](0001-independent-framework-apps-and-hybrid-mise.md). The reference
introduces no shared runtime or build dependency. When intentionally changing
the reference, update the specification and both captures together and check
the expanded Amortization Schedule in the live app.
