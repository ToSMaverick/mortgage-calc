# Mortgage Calculator with Iced

This standalone Rust 2024 application uses Iced 0.14. Run commands from
`iced/`. The CLI and desktop UI use the same calculator within this crate.

## Application flow

1. `src/main.rs` parses arguments with Clap. When `src/cli.rs` handles a
   command, the process exits before opening a window. Otherwise,
   `iced::application` connects `MortgageCalculatorApp::new`, `update` and
   `view`, sets the window title and registers the `theme` callback.
2. In `src/gui.rs`, `new` calculates the initial payment from the default
   inputs, detects the system theme and starts with the schedule hidden.
3. Sliders, the theme toggle and the schedule button emit `Message` values.
   The synchronous `update` method applies each change, caps Down Payment at
   Property Value, updates Loan Amount and recalculates the payment.
4. `view` borrows the state to build the input and results columns. When the
   Amortization Schedule is visible, it generates the schedule and displays
   the selected number of payments in a scrollable table.

Keep the data types in `src/models.rs` and calculation logic and unit tests
in `src/calculator.rs`. Both interfaces use these modules directly.

## Development

```sh
cargo run --locked
cargo run --locked -- --cli calculate --property-value 300000 --down-payment 60000 --interest-rate 5.5
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
```
