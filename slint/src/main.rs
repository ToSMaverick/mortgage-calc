mod calculator;
mod cli;
mod format;
mod models;

use crate::calculator::MortgageCalculator;
use crate::models::MortgageInputs;
use clap::Parser;
use cli::Cli;
use format::{currency, loan_term, percent};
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

    ui.on_term_text(|years| loan_term(years).into());
    ui.on_currency(|value| currency(value.into()).into());
    ui.on_percent(|value, precision| percent(value.into(), precision as usize).into());
    ui.on_schedule_model(schedule_model);

    // Initial state
    let initial_inputs = MortgageInputs::default();
    update_ui(&ui, &initial_inputs);

    // Detect system theme
    let is_dark = matches!(dark_light::detect(), Ok(dark_light::Mode::Dark));
    ui.set_is_dark(is_dark);

    // Callbacks
    let ui_handle = ui.as_weak();
    ui.on_inputs_changed(move || {
        if let Some(ui) = ui_handle.upgrade() {
            let property_value = ui.get_property_value();
            let down_payment = ui.get_down_payment().min(property_value);
            let inputs = MortgageInputs {
                property_value: property_value.into(),
                down_payment: down_payment.into(),
                loan_amount: (property_value - down_payment).into(),
                interest_rate: ui.get_interest_rate().into(),
                loan_term_years: ui.get_loan_term() as u32,
                property_tax_annual: ui.get_property_tax().into(),
                home_insurance_annual: ui.get_home_insurance().into(),
                pmi_rate: ui.get_pmi_rate().into(),
                hoa_monthly: ui.get_hoa_monthly().into(),
            };
            update_ui(&ui, &inputs);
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
    ui.set_property_tax(inputs.property_tax_annual as f32);
    ui.set_home_insurance(inputs.home_insurance_annual as f32);
    ui.set_pmi_rate(inputs.pmi_rate as f32);
    ui.set_hoa_monthly(inputs.hoa_monthly as f32);

    // Set result properties
    ui.set_total_monthly(currency(payment.total_monthly).into());
    ui.set_breakdown(breakdown(&payment));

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

fn breakdown(payment: &models::MortgagePayment) -> ModelRc<PaymentPart> {
    let mut start = 0.0;
    let parts = [
        ("Principal & Interest", payment.principal_interest),
        ("Property Tax", payment.property_tax),
        ("Home Insurance", payment.home_insurance),
        ("PMI", payment.pmi),
        ("HOA Fee", payment.hoa),
    ]
    .map(|(label, amount)| {
        let share = if payment.total_monthly > 0.0 {
            amount / payment.total_monthly
        } else {
            0.0
        };
        let part = PaymentPart {
            label: label.into(),
            amount: currency(amount).into(),
            start: start as f32,
            share: share as f32,
        };
        start += share;
        part
    });
    ModelRc::from(parts.as_slice())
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
    fn breakdown_uses_unrounded_amounts_and_keeps_empty_rows() {
        let parts = breakdown(&models::MortgagePayment {
            principal_interest: 0.004,
            hoa: 0.012,
            total_monthly: 0.016,
            ..Default::default()
        });
        assert_eq!(parts.row_count(), 5);
        assert_eq!(parts.row_data(0).unwrap().amount, "$0.00");
        assert_eq!(parts.row_data(0).unwrap().share, 0.25);
        assert_eq!(parts.row_data(1).unwrap().share, 0.0);
        assert_eq!(parts.row_data(4).unwrap().start, 0.25);
        assert_eq!(parts.row_data(4).unwrap().share, 0.75);
        let empty = breakdown(&Default::default());
        assert_eq!(empty.row_count(), 5);
        assert!(
            empty
                .iter()
                .all(|part| part.share == 0.0 && part.start == 0.0)
        );
    }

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
