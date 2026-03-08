mod calculator;
mod cli;
mod models;

use crate::calculator::MortgageCalculator;
use crate::models::{MortgageInputs};
use clap::Parser;
use cli::Cli;
use slint::VecModel;
use std::rc::Rc;

slint::include_modules!();

fn main() -> Result<(), slint::PlatformError> {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return Ok(());
    }

    let ui = MortgageCalculatorUI::new()?;

    // Initial state
    let initial_inputs = MortgageInputs::default();
    update_ui(&ui, &initial_inputs);

    // Detect system theme
    let is_dark = match dark_light::detect() {
        Ok(dark_light::Mode::Dark) => true,
        _ => false,
    };
    ui.set_is_dark(is_dark);

    // Callbacks
    let ui_handle = ui.as_weak();
    ui.on_inputs_changed(move |prop_val, down_pay, rate, term, tax, ins, pmi, hoa| {
        if let Some(ui) = ui_handle.upgrade() {
            let inputs = MortgageInputs {
                property_value: prop_val as f64,
                down_payment: down_pay as f64,
                loan_amount: (prop_val - down_pay) as f64,
                interest_rate: rate as f64,
                loan_term_years: term as u32,
                property_tax_annual: tax as f64,
                home_insurance_annual: ins as f64,
                pmi_rate: pmi as f64,
                hoa_monthly: hoa as f64,
            };
            update_ui(&ui, &inputs);
        }
    });

    let ui_handle = ui.as_weak();
    ui.on_toggle_theme(move || {
        if let Some(ui) = ui_handle.upgrade() {
            ui.set_is_dark(!ui.get_is_dark());
        }
    });

    let ui_handle = ui.as_weak();
    ui.on_toggle_amortization(move || {
        if let Some(ui) = ui_handle.upgrade() {
            ui.set_show_amortization(!ui.get_show_amortization());
        }
    });

    ui.run()
}

fn update_ui(ui: &MortgageCalculatorUI, inputs: &MortgageInputs) {
    let payment = MortgageCalculator::calculate_payment(inputs);
    
    // Set input properties (to keep sliders in sync if changed by logic)
    ui.set_property_value(inputs.property_value as f32);
    ui.set_down_payment(inputs.down_payment as f32);
    ui.set_interest_rate(inputs.interest_rate as f32);
    ui.set_loan_term(inputs.loan_term_years as i32);
    ui.set_property_tax(inputs.property_tax_annual as f32);
    ui.set_home_insurance(inputs.home_insurance_annual as f32);
    ui.set_pmi_rate(inputs.pmi_rate as f32);
    ui.set_hoa_monthly(inputs.hoa_monthly as f32);

    // Set result properties
    ui.set_total_monthly(payment.total_monthly as f32);
    ui.set_principal_interest(payment.principal_interest as f32);
    ui.set_tax_monthly(payment.property_tax as f32);
    ui.set_insurance_monthly(payment.home_insurance as f32);
    ui.set_pmi_monthly(payment.pmi as f32);
    ui.set_hoa_fee(payment.hoa as f32);

    // Stats
    let ltv = MortgageCalculator::calculate_ltv(inputs.property_value, inputs.loan_amount);
    let total_cost = MortgageCalculator::calculate_total_cost(
        inputs.loan_amount,
        payment.principal_interest,
        inputs.loan_term_years,
    );
    let total_interest = total_cost - inputs.loan_amount;

    ui.set_ltv_ratio(ltv as f32);
    ui.set_total_loan_cost(total_cost as f32);
    ui.set_total_interest(total_interest as f32);

    // Amortization Schedule
    let schedule = MortgageCalculator::generate_amortization_schedule(
        inputs.loan_amount,
        inputs.interest_rate,
        inputs.loan_term_years,
    );

    let slint_schedule: Vec<AmortizationEntry> = schedule
        .into_iter()
        .map(|e| AmortizationEntry {
            payment_number: e.payment_number as i32,
            payment_amount: e.payment_amount as f32,
            principal_payment: e.principal_payment as f32,
            interest_payment: e.interest_payment as f32,
            remaining_balance: e.remaining_balance as f32,
        })
        .collect();
    
    let model = Rc::new(VecModel::from(slint_schedule));
    ui.set_amortization_schedule(model.into());
}
