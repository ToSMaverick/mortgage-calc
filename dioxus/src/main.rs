mod calculator;
mod cli;
mod models;

use crate::calculator::MortgageCalculator;
use crate::models::{MortgageInputs};
use clap::Parser;
use cli::Cli;
use dioxus::prelude::*;

fn main() {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return;
    }

    // Otherwise, launch the GUI
    dioxus::launch(App);
}

#[component]
fn App() -> Element {
    let mut inputs = use_signal(MortgageInputs::default);
    let mut show_amortization = use_signal(|| false);
    let mut num_amortization_entries = use_signal(|| 12.0);
    
    // Detect system theme (initial)
    let mut is_dark = use_signal(|| {
        match dark_light::detect() {
            Ok(dark_light::Mode::Dark) => true,
            _ => false,
        }
    });

    // Recalculate payment whenever inputs change
    let payment = use_memo(move || {
        MortgageCalculator::calculate_payment(&inputs())
    });

    let theme_class = if is_dark() { "dark-theme" } else { "light-theme" };

    rsx! {
        style { {include_str!("./style.css")} }
        div { class: "app-container {theme_class}",
            div { class: "header",
                h1 { "Mortgage Calculator" }
                div { class: "theme-toggle",
                    label {
                        input {
                            r#type: "checkbox",
                            checked: is_dark(),
                            onchange: move |evt| is_dark.set(evt.value().parse().unwrap_or(false))
                        }
                        span { " Dark Mode" }
                    }
                }
            }

            div { class: "main-layout",
                div { class: "input-section",
                    h2 { "Loan Information" }
                    
                    InputSlider {
                        label: "Property Value",
                        value: inputs().property_value,
                        min: 50000.0,
                        max: 2000000.0,
                        step: 5000.0,
                        prefix: "$",
                        on_change: move |v| {
                            let mut i = inputs.write();
                            i.property_value = v;
                            if i.down_payment > v { i.down_payment = v; }
                            i.loan_amount = i.property_value - i.down_payment;
                        }
                    }

                    InputSlider {
                        label: "Down Payment",
                        value: inputs().down_payment,
                        min: 0.0,
                        max: inputs().property_value,
                        step: 5000.0,
                        prefix: "$",
                        on_change: move |v| {
                            let mut i = inputs.write();
                            i.down_payment = v;
                            i.loan_amount = i.property_value - i.down_payment;
                        }
                    }

                    div { class: "info-text",
                        "Down Payment: {(inputs().down_payment / inputs().property_value * 100.0).fixed(1)}%"
                    }
                    div { class: "info-text",
                        "Loan Amount: ${inputs().loan_amount.fixed(2)}"
                    }

                    InputSlider {
                        label: "Interest Rate",
                        value: inputs().interest_rate,
                        min: 0.0,
                        max: 15.0,
                        step: 0.125,
                        suffix: "%",
                        on_change: move |v| inputs.write().interest_rate = v
                    }

                    InputSlider {
                        label: "Loan Term (Years)",
                        value: inputs().loan_term_years as f64,
                        min: 1.0,
                        max: 40.0,
                        step: 1.0,
                        on_change: move |v| inputs.write().loan_term_years = v as u32
                    }

                    h2 { "Additional Costs" }

                    InputSlider {
                        label: "Property Tax ($/year)",
                        value: inputs().property_tax_annual,
                        min: 0.0,
                        max: 20000.0,
                        step: 100.0,
                        prefix: "$",
                        on_change: move |v| inputs.write().property_tax_annual = v
                    }

                    InputSlider {
                        label: "Home Insurance ($/year)",
                        value: inputs().home_insurance_annual,
                        min: 0.0,
                        max: 5000.0,
                        step: 50.0,
                        prefix: "$",
                        on_change: move |v| inputs.write().home_insurance_annual = v
                    }

                    InputSlider {
                        label: "PMI Rate",
                        value: inputs().pmi_rate,
                        min: 0.0,
                        max: 2.0,
                        step: 0.01,
                        suffix: "%",
                        on_change: move |v| inputs.write().pmi_rate = v
                    }

                    InputSlider {
                        label: "HOA Fees ($/month)",
                        value: inputs().hoa_monthly,
                        min: 0.0,
                        max: 1000.0,
                        step: 10.0,
                        prefix: "$",
                        on_change: move |v| inputs.write().hoa_monthly = v
                    }
                }

                div { class: "results-section",
                    h2 { "Monthly Payment Breakdown" }
                    
                    div { class: "total-payment-container",
                        div { class: "total-label", "Total Monthly Payment" }
                        div { class: "total-amount", "${payment.read().total_monthly.fixed(2)}" }
                    }

                    div { class: "breakdown-list",
                        BreakdownItem { label: "Principal & Interest", value: payment.read().principal_interest }
                        BreakdownItem { label: "Property Tax", value: payment.read().property_tax }
                        BreakdownItem { label: "Home Insurance", value: payment.read().home_insurance }
                        if payment.read().pmi > 0.0 {
                            BreakdownItem { label: "PMI", value: payment.read().pmi }
                        }
                        if payment.read().hoa > 0.0 {
                            BreakdownItem { label: "HOA Fees", value: payment.read().hoa }
                        }
                    }

                    hr {}

                    h2 { "Loan Statistics" }
                    div { class: "stats-list",
                        StatItem { label: "Loan-to-Value Ratio", value: "{MortgageCalculator::calculate_ltv(inputs().property_value, inputs().loan_amount).fixed(1)}%" }
                        StatItem { label: "Total Loan Cost", value: "${MortgageCalculator::calculate_total_cost(inputs().loan_amount, payment.read().principal_interest, inputs().loan_term_years).fixed(2)}" }
                        StatItem { label: "Total Interest Paid", value: "${(MortgageCalculator::calculate_total_cost(inputs().loan_amount, payment.read().principal_interest, inputs().loan_term_years) - inputs().loan_amount).fixed(2)}" }
                    }

                    button {
                        class: "amortization-toggle",
                        onclick: move |_| show_amortization.set(!show_amortization()),
                        if show_amortization() { "Hide Amortization Schedule" } else { "Show Amortization Schedule" }
                    }
                }
            }

            if show_amortization() {
                div { class: "amortization-section",
                    h2 { "Amortization Schedule" }
                    div { class: "controls",
                        span { "Number of payments to show: " }
                        input {
                            r#type: "range",
                            min: "1",
                            max: "480",
                            step: "1",
                            value: num_amortization_entries(),
                            oninput: move |evt| num_amortization_entries.set(evt.value().parse().unwrap_or(12.0))
                        }
                        span { " {num_amortization_entries()}" }
                    }

                    div { class: "table-container",
                        table {
                            thead {
                                tr {
                                    th { "Pmt #" }
                                    th { "Payment" }
                                    th { "Principal" }
                                    th { "Interest" }
                                    th { "Balance" }
                                }
                            }
                            tbody {
                                {
                                    let schedule = MortgageCalculator::generate_amortization_schedule(
                                        inputs().loan_amount,
                                        inputs().interest_rate,
                                        inputs().loan_term_years,
                                    );
                                    rsx! {
                                        for entry in schedule.into_iter().take(num_amortization_entries() as usize) {
                                            tr { key: "{entry.payment_number}",
                                                td { "{entry.payment_number}" }
                                                td { "${entry.payment_amount.fixed(2)}" }
                                                td { "${entry.principal_payment.fixed(2)}" }
                                                td { "${entry.interest_payment.fixed(2)}" }
                                                td { "${entry.remaining_balance.fixed(2)}" }
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

#[component]
fn InputSlider(
    label: String,
    value: f64,
    min: f64,
    max: f64,
    step: f64,
    #[props(default = String::new())] prefix: String,
    #[props(default = String::new())] suffix: String,
    on_change: EventHandler<f64>,
) -> Element {
    rsx! {
        div { class: "input-slider",
            label { "{label}: {prefix}{value.fixed(2)}{suffix}" }
            input {
                r#type: "range",
                min: "{min}",
                max: "{max}",
                step: "{step}",
                value: "{value}",
                oninput: move |evt| on_change.call(evt.value().parse().unwrap_or(value))
            }
        }
    }
}

#[component]
fn BreakdownItem(label: String, value: f64) -> Element {
    rsx! {
        div { class: "breakdown-item",
            span { class: "label", "{label}:" }
            span { class: "value", "${value.fixed(2)}" }
        }
    }
}

#[component]
fn StatItem(label: String, value: String) -> Element {
    rsx! {
        div { class: "stat-item",
            span { class: "label", "{label}:" }
            span { class: "value", "{value}" }
        }
    }
}

trait FixedFormat {
    fn fixed(&self, precision: usize) -> String;
}

impl FixedFormat for f64 {
    fn fixed(&self, precision: usize) -> String {
        format!("{:.1$}", self, precision)
    }
}
