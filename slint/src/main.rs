mod calculator;
mod cli;
mod format;
mod models;

use crate::calculator::MortgageCalculator;
use crate::models::MortgageInputs;
use clap::Parser;
use cli::Cli;
use format::{currency, percent, whole_dollars};
use slint::ModelRc;

slint::include_modules!();

fn main() -> Result<(), slint::PlatformError> {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return Ok(());
    }

    let ui = MortgageCalculatorUI::new()?;

    ui.on_whole_dollars(|value| whole_dollars(value.into()).into());
    ui.on_percent(|value, precision| percent(value.into(), precision as usize).into());
    ui.on_schedule_model(schedule_model);

    // Initial state
    let initial_inputs = MortgageInputs::default();
    update_ui(&ui, &initial_inputs);

    // Detect system theme
    let is_dark = matches!(dark_light::detect(), Ok(dark_light::Mode::Dark));
    ui.invoke_apply_theme(is_dark);

    // Callbacks
    let ui_handle = ui.as_weak();
    ui.on_inputs_changed(move |prop_val, down_pay, rate, term, tax, ins, pmi, hoa| {
        if let Some(ui) = ui_handle.upgrade() {
            let down_pay = down_pay.min(prop_val);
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
            ui.invoke_apply_theme(!ui.get_is_dark());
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
    let years = inputs.loan_term_years as i32;
    ui.set_loan_term(years);
    ui.set_num_payments_to_show(
        ui.get_num_payments_to_show()
            .round()
            .clamp(1.0, (years * 12) as f32),
    );
    ui.set_property_tax(inputs.property_tax_annual as f32);
    ui.set_home_insurance(inputs.home_insurance_annual as f32);
    ui.set_pmi_rate(inputs.pmi_rate as f32);
    ui.set_hoa_monthly(inputs.hoa_monthly as f32);

    // Set result properties
    ui.set_total_monthly(currency(payment.total_monthly).into());
    ui.set_principal_interest(currency(payment.principal_interest).into());
    ui.set_tax_monthly(currency(payment.property_tax).into());
    ui.set_insurance_monthly(currency(payment.home_insurance).into());
    ui.set_pmi_monthly(currency(payment.pmi).into());
    ui.set_hoa_fee(currency(payment.hoa).into());

    // Stats
    let ltv = MortgageCalculator::calculate_ltv(inputs.property_value, inputs.loan_amount);
    let total_cost = MortgageCalculator::calculate_total_cost(
        inputs.loan_amount,
        payment.principal_interest,
        inputs.loan_term_years,
    );
    let total_interest = total_cost - inputs.loan_amount;

    ui.set_ltv_ratio(percent(ltv, 1).into());
    ui.set_total_loan_cost(currency(total_cost).into());
    ui.set_total_interest(currency(total_interest).into());
}

fn schedule_model(amount: f32, rate: f32, years: i32, limit: i32) -> ModelRc<AmortizationEntry> {
    let rows = MortgageCalculator::generate_amortization_schedule(
        amount.into(),
        rate.into(),
        years as u32,
    )
    .into_iter()
    .take(limit as usize)
    .map(|e| AmortizationEntry {
        payment_number: e.payment_number as i32,
        payment_amount: currency(e.payment_amount).into(),
        principal_payment: currency(e.principal_payment).into(),
        interest_payment: currency(e.interest_payment).into(),
        remaining_balance: currency(e.remaining_balance).into(),
    })
    .collect::<Vec<_>>();
    ModelRc::new(slint::VecModel::from(rows))
}

#[cfg(test)]
mod tests {
    use super::*;
    use slint::Model;

    #[test]
    fn schedule_model_contains_only_selected_payments() {
        let rows = schedule_model(12_000.0, 0.0, 1, 2);
        assert_eq!(rows.row_count(), 2);
        let last = rows.row_data(1).unwrap();
        assert_eq!(last.payment_number, 2);
        assert_eq!(last.remaining_balance, "$10,000.00");
        assert_eq!(schedule_model(12_000.0, 0.0, 1, 360).row_count(), 12);
    }
}
