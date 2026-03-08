# Mortgage Calculator (Rust + Iced)

## Project Overview
This project is a mortgage calculator application built with Rust. It provides both a Graphical User Interface (GUI) and a Command Line Interface (CLI).

**Note:** This project is currently being ported from `egui` to **`iced`**.

## Tech Stack
- **Language:** Rust (2021 Edition)
- **GUI Framework:** `iced`
- **CLI Parsing:** `clap`
- **Serialization:** `serde`

## Code Structure
- **`src/main.rs`**: The application entry point. Checks command-line arguments to decide whether to launch the GUI or run in CLI mode.
- **`src/gui.rs`**: Contains the `MortgageCalculatorApp` struct and implements the `iced::Sandbox` trait. Handles UI layout (Input, Results, Amortization) and update logic.
- **`src/calculator.rs`**: Core business logic for mortgage calculations.
- **`src/models.rs`**: Data models (`MortgageInputs`, `MortgagePayment`).
- **`src/cli.rs`**: Command-line interface logic.

## Key Features
- **Input:** Property value, down payment, interest rate, loan term, and additional costs.
- **Real-time Updates:** Recalculates payments immediately upon input changes.
- **Breakdown:** Shows principal & interest, taxes, insurance, etc.
- **Amortization:** Generates a monthly payment schedule.

## Porting Plan (egui -> iced)

1.  **Dependencies**:
    -   Remove: `egui`, `eframe`, `rfd`.
    -   Add: `iced` (latest features).

2.  **Entry Point (`src/main.rs`)**:
    -   Initialize the `iced` application instead of `eframe`.

3.  **GUI Implementation (`src/gui.rs`)**:
    -   Implement `iced::Sandbox` for `MortgageCalculatorApp`.
    -   **State**: Keep `MortgageInputs`, `MortgagePayment`, etc.
    -   **Messages**: Define a `Message` enum for all user interactions (e.g., `PropertyValueChanged(f64)`, `DownPaymentChanged(f64)`).
    -   **Update**: Handle `Message`s to update state and recalculate results.
    -   **View**: Recreate the UI using `iced` widgets (`Column`, `Row`, `Slider`, `Text`, `Scrollable`).
        -   *Grid Layout*: Use nested `Row`s and `Column`s to emulate the grid layout.
        -   *Amortization Table*: Use a `Scrollable` column of rows.

## Development Guide

### Running the App
```bash
cargo run
```

### Building
```bash
cargo build --release
```