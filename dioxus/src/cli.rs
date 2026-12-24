use clap::{Parser, Subcommand};
use colored::*;

use crate::calculator::MortgageCalculator;
use crate::models::{MortgageInputs, MortgagePayment};

#[derive(Parser)]
#[command(author, version, about, long_about = None)]
pub struct Cli {
    /// Run in CLI mode instead of launching the GUI
    #[arg(short, long)]
    pub cli: bool,

    #[command(subcommand)]
    pub command: Option<Commands>,
}

#[derive(Subcommand)]
pub enum Commands {
    /// Calculate mortgage payment details
    Calculate {
        /// Property value in dollars
        #[arg(short, long, default_value_t = 300000.0)]
        property_value: f64,

        /// Down payment in dollars
        #[arg(short, long, default_value_t = 60000.0)]
        down_payment: f64,

        /// Annual interest rate (percentage)
        #[arg(short, long, default_value_t = 5.5)]
        interest_rate: f64,

        /// Loan term in years
        #[arg(short, long, default_value_t = 30)]
        term: u32,

        /// Annual property tax in dollars
        #[arg(long, default_value_t = 3000.0)]
        property_tax: f64,

        /// Annual home insurance in dollars
        #[arg(long, default_value_t = 1200.0)]
        insurance: f64,

        /// PMI rate as a percentage
        #[arg(long, default_value_t = 0.5)]
        pmi_rate: f64,

        /// Monthly HOA fees in dollars
        #[arg(long, default_value_t = 0.0)]
        hoa: f64,

        /// Display amortization schedule
        #[arg(long)]
        amortization: bool,

        /// Number of payments to show in amortization schedule
        #[arg(long, default_value_t = 12)]
        payments: usize,
    },
}

pub fn run_cli(args: &Cli) -> bool {
    match &args.command {
        Some(Commands::Calculate {
            property_value,
            down_payment,
            interest_rate,
            term,
            property_tax,
            insurance,
            pmi_rate,
            hoa,
            amortization,
            payments,
        }) => {
            // Create mortgage inputs from command line arguments
            let inputs = MortgageInputs {
                property_value: *property_value,
                down_payment: *down_payment,
                loan_amount: property_value - down_payment,
                interest_rate: *interest_rate,
                loan_term_years: *term,
                property_tax_annual: *property_tax,
                home_insurance_annual: *insurance,
                pmi_rate: *pmi_rate,
                hoa_monthly: *hoa,
            };

            // Calculate mortgage payment
            let payment = MortgageCalculator::calculate_payment(&inputs);

            // Display the results
            display_mortgage_details(&inputs, &payment);

            // Display amortization schedule if requested
            if *amortization {
                display_amortization_schedule(
                    inputs.loan_amount,
                    inputs.interest_rate,
                    inputs.loan_term_years,
                    *payments,
                );
            }

            true
        }
        None => {
            if args.cli {
                // Display help when --cli is used without subcommands
                println!(
                    "{}",
                    "Missing command. Use --help for usage information.".yellow()
                );
                println!("{}", "Example: mortgage-calculator --cli calculate --property-value 300000 --down-payment 60000 --interest-rate 5.5".cyan());
                true
            } else {
                // No CLI command and no --cli flag, run GUI
                false
            }
        }
    }
}

/// Display mortgage details in a formatted way
fn display_mortgage_details(inputs: &MortgageInputs, payment: &MortgagePayment) {
    println!("\n{}", "=== MORTGAGE PAYMENT DETAILS ===".green().bold());

    // Property and loan details
    println!("\n{}", "PROPERTY AND LOAN DETAILS:".cyan().bold());
    println!("Property Value: ${:.2}", inputs.property_value);
    println!(
        "Down Payment: ${:.2} ({:.1}%)",
        inputs.down_payment,
        (inputs.down_payment / inputs.property_value * 100.0)
    );
    println!("Loan Amount: ${:.2}", inputs.loan_amount);
    println!("Interest Rate: {:.3}%", inputs.interest_rate);
    println!("Loan Term: {} years", inputs.loan_term_years);

    // Payment breakdown
    println!("\n{}", "MONTHLY PAYMENT BREAKDOWN:".cyan().bold());
    println!(
        "{}: ${:.2}",
        "Principal & Interest".white().bold(),
        payment.principal_interest
    );
    println!("Property Tax: ${:.2}", payment.property_tax);
    println!("Home Insurance: ${:.2}", payment.home_insurance);

    if payment.pmi > 0.0 {
        println!("Private Mortgage Insurance: ${:.2}", payment.pmi);
    }

    if payment.hoa > 0.0 {
        println!("HOA Fees: ${:.2}", payment.hoa);
    }

    // Total monthly payment
    println!(
        "\n{}: ${:.2}",
        "TOTAL MONTHLY PAYMENT".green().bold(),
        payment.total_monthly
    );

    // Loan statistics
    println!("\n{}", "LOAN STATISTICS:".cyan().bold());
    let ltv = MortgageCalculator::calculate_ltv(inputs.property_value, inputs.loan_amount);
    println!("Loan-to-Value Ratio: {:.1}%", ltv);

    let total_cost = MortgageCalculator::calculate_total_cost(
        inputs.loan_amount,
        payment.principal_interest,
        inputs.loan_term_years,
    );
    println!("Total Loan Cost: ${:.2}", total_cost);

    let total_interest = total_cost - inputs.loan_amount;
    println!("Total Interest Paid: ${:.2}", total_interest);

    println!();
}

/// Display amortization schedule in a formatted table
fn display_amortization_schedule(
    loan_amount: f64,
    interest_rate: f64,
    term_years: u32,
    num_payments: usize,
) {
    let schedule =
        MortgageCalculator::generate_amortization_schedule(loan_amount, interest_rate, term_years);

    println!("\n{}", "=== AMORTIZATION SCHEDULE ===".green().bold());

    // Table header
    println!(
        "{:<10} {:<15} {:<15} {:<15} {:<15}",
        "Payment #".white().bold(),
        "Payment Amount".white().bold(),
        "Principal".white().bold(),
        "Interest".white().bold(),
        "Remaining".white().bold()
    );

    // Table rows
    let entries_to_show = num_payments.min(schedule.len());

    for entry in schedule.iter().take(entries_to_show) {
        println!(
            "{:<10} ${:<14.2} ${:<14.2} ${:<14.2} ${:<14.2}",
            entry.payment_number,
            entry.payment_amount,
            entry.principal_payment,
            entry.interest_payment,
            entry.remaining_balance
        );
    }

    println!();
}
