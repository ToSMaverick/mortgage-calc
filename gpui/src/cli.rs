use crate::models::MortgageInputs;
use clap::{CommandFactory, Parser, Subcommand, error::ErrorKind};

#[derive(Parser)]
#[command(version, about)]
struct Cli {
    /// Use the command-line interface
    #[arg(short, long)]
    cli: bool,
    #[command(subcommand)]
    command: Option<Command>,
}

#[derive(Subcommand)]
enum Command {
    /// Calculate a mortgage payment and loan statistics
    Calculate {
        #[command(flatten)]
        inputs: MortgageInputs,
        /// Include the Amortization Schedule
        #[arg(long)]
        amortization: bool,
        /// Maximum number of monthly payments to display
        #[arg(long, default_value_t = 12)]
        payments: usize,
    },
}

pub fn run_cli() -> bool {
    let args = Cli::parse();
    let Some(Command::Calculate {
        inputs,
        amortization,
        payments,
    }) = args.command
    else {
        if args.cli {
            Cli::command().print_help().unwrap();
        }
        return args.cli;
    };
    if inputs.property_value <= 0.
        || inputs.down_payment > inputs.property_value
        || [
            inputs.property_value,
            inputs.down_payment,
            inputs.interest_rate,
            inputs.property_tax,
            inputs.insurance,
            inputs.pmi_rate,
            inputs.hoa,
        ]
        .iter()
        .any(|v| !v.is_finite() || *v < 0.)
    {
        Cli::command().error(ErrorKind::ValueValidation,
            "Amounts and rates must be finite and nonnegative. Property Value must be positive and cover the Down Payment.").exit();
    }
    let result = inputs.calculate();
    println!("Property Value: ${:.2}", inputs.property_value);
    println!(
        "Down Payment: ${:.2} ({:.1}%)",
        inputs.down_payment,
        100. - result.ltv
    );
    println!("Loan Amount: ${:.2}", inputs.loan_amount());
    println!("Interest Rate: {:.3}%", inputs.interest_rate);
    println!("Loan Term: {} years", inputs.term);
    println!("\nMonthly Payment Breakdown");
    for (label, amount) in result.breakdown() {
        println!("{label}: ${amount:.2}");
    }
    println!("Total Monthly Payment: ${:.2}", result.total_monthly);
    println!("\nLoan Statistics");
    println!("Loan-to-Value (LTV): {:.1}%", result.ltv);
    println!("Total Loan Cost: ${:.2}", result.total_cost);
    println!("Total Interest: ${:.2}", result.total_interest);

    if amortization {
        println!("\nAmortization Schedule");
        println!(
            "{:<8} {:<15} {:<15} {:<15} Balance",
            "#", "Payment", "Principal", "Interest"
        );
        for row in inputs.schedule().take(payments) {
            println!(
                "{:<8} ${:<14.2} ${:<14.2} ${:<14.2} ${:.2}",
                row.number, row.payment, row.principal, row.interest, row.balance
            );
        }
    }
    true
}
