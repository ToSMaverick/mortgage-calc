# Simple Rust Mortgage Calculator

A comprehensive mortgage calculator application written in Rust with a GUI. This tool helps you calculate monthly mortgage payments including principal, interest, property taxes, insurance, PMI, and HOA fees.

## Features

- Calculate complete monthly mortgage payment breakdown
- Adjust property value, down payment, interest rate, and loan term
- Include additional costs such as property taxes, home insurance, PMI, and HOA fees
- View key loan statistics like loan-to-value ratio and total interest paid
- Generate and explore amortization schedule
- Modern, intuitive GUI using the egui framework
- CLI for running in terminal

## Screenshots

See the shared [Wails visual design reference](../docs/design-reference.md)
and [ADR 0002](../docs/adr/0002-wails-visual-design-reference.md) for the
unified Light and Dark Mode captures.

## Installation

### Prerequisites

- Rust and Cargo (https://rustup.rs/)

### Building from Source

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/mortgage-calculator.git
   cd mortgage-calculator
   ```

2. Build the application:
   ```bash
   cargo build --release
   ```

3. Run the application:
   ```bash
   cargo run --release
   ```

The compiled binary will be available in `target/release/mortgage-calculator`.

## Usage

To run the application by only typing `mortgage-calculator` you need to:

1. Copy the binary to a location your `PATH`, for example:

```bash
# On Linux/macOS
sudo cp target/release/mortgage-calculator /usr/local/bin/

# Or to your user bin directory (no sudo needed)
cp target/release/mortgage-calculator ~/.local/bin/
```

2. Make the application executable

```bash
chmod +x /usr/local/bin/mortgage-calculator
# or
chmod +x ~/.local/bin/mortgage-calculator
```

### GUI Mode

1. Launch the application without any arguments:
   ```bash
   mortgage-calculator
   ```
2. Enter your loan details:
   - Property value
   - Down payment amount
   - Interest rate
   - Loan term
3. Add any additional costs:
   - Annual property tax
   - Annual home insurance
   - PMI rate (if applicable)
   - Monthly HOA fees (if applicable)
4. View the calculated monthly payment breakdown
5. Optionally, view the amortization schedule to see how payments are applied over time

### CLI Mode

You can run calculations directly from the command line:

```bash
mortgage-calculator --cli calculate [OPTIONS]
```

#### Options:

```
  -p, --property-value <VALUE>  Property value in dollars [default: 300000.0]
  -d, --down-payment <AMOUNT>   Down payment in dollars [default: 60000.0]
  -i, --interest-rate <RATE>    Annual interest rate (percentage) [default: 5.5]
  -t, --term <YEARS>            Loan term in years [default: 30]
      --property-tax <AMOUNT>   Annual property tax in dollars [default: 3000.0]
      --insurance <AMOUNT>      Annual home insurance in dollars [default: 1200.0]
      --pmi-rate <RATE>         PMI rate as a percentage [default: 0.5]
      --hoa <AMOUNT>            Monthly HOA fees in dollars [default: 0.0]
      --amortization            Display amortization schedule
      --payments <COUNT>        Number of payments to show in amortization schedule [default: 12]
  -h, --help                    Print help
```

#### Example:

```bash
mortgage-calculator --cli calculate --property-value 350000 --down-payment 70000 --interest-rate 6.0 --term 30 --property-tax 3500
```

will produce:

```
=== MORTGAGE PAYMENT DETAILS ===

PROPERTY AND LOAN DETAILS:
Property Value: $350000.00
Down Payment: $70000.00 (20.0%)
Loan Amount: $280000.00
Interest Rate: 6.000%
Loan Term: 30 years

MONTHLY PAYMENT BREAKDOWN:
Principal & Interest: $1678.74
Property Tax: $291.67
Home Insurance: $100.00

TOTAL MONTHLY PAYMENT: $2070.41

LOAN STATISTICS:
Loan-to-Value Ratio: 80.0%
Total Loan Cost: $604346.93
Total Interest Paid: $324346.93
```

## Project Structure

- `src/main.rs` - Application entry point with GUI/CLI handling
- `src/models.rs` - Data structures for mortgage inputs and calculations
- `src/calculator.rs` - Core calculation logic
- `src/gui.rs` - Graphical user interface implementation
- `src/cli.rs` - Command line interface implementation

## Development

### Running Tests

```bash
cargo test
```

### Building in Debug Mode

```bash
cargo build
cargo run
```

## License

This project is licensed under the MIT License - see the [LICENSE](./LICENSE) file for details.

## Acknowledgments

- [egui](https://github.com/emilk/egui) - Immediate mode GUI library in Rust
- [eframe](https://github.com/emilk/egui/tree/master/eframe) - egui framework for cross-platform applications
