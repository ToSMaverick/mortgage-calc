mod calculator;
mod cli;
mod display;
mod models;

use crate::calculator::MortgageCalculator;
use crate::models::MortgageInputs;
use clap::Parser;
use cli::Cli;
use dioxus::desktop::{Config, LogicalSize, WindowBuilder};
use dioxus::prelude::*;
use display::usd;

fn main() {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return;
    }

    let window = WindowBuilder::new()
        .with_title("Mortgage Calculator")
        .with_inner_size(LogicalSize::new(1080, 780))
        .with_min_inner_size(LogicalSize::new(820, 600));
    #[cfg(target_os = "macos")]
    let window = {
        use dioxus::desktop::tao::platform::macos::WindowBuilderExtMacOS;
        window
            .with_titlebar_transparent(true)
            .with_title_hidden(true)
            .with_fullsize_content_view(true)
    };

    LaunchBuilder::desktop()
        .with_cfg(Config::new().with_window(window))
        .launch(App);
}

#[component]
fn App() -> Element {
    let inputs = use_signal(MortgageInputs::default);
    let count = use_signal(|| 12.0);
    let mut expanded = use_signal(|| false);
    let mut is_dark = use_signal(|| matches!(dark_light::detect(), Ok(dark_light::Mode::Dark)));
    let loan = inputs();
    let payment = MortgageCalculator::calculate_payment(&loan);
    let total = MortgageCalculator::calculate_total_cost(
        loan.loan_amount,
        payment.principal_interest,
        loan.loan_term_years,
    );
    let ltv = MortgageCalculator::calculate_ltv(loan.property_value, loan.loan_amount);
    let action = if expanded() { "Hide" } else { "Show" };

    rsx! {
        style { {include_str!("style.css")} }
        div { class: "shell", class: if is_dark() { "dark-theme" },
            header { class: if cfg!(target_os = "macos") { "inset" },
                h1 {
                    onmousedown: move |evt| {
                        if evt.trigger_button() == Some(dioxus::html::input_data::MouseButton::Primary) {
                            dioxus::desktop::window().drag();
                        }
                    },
                    "Mortgage Calculator"
                }
                label {
                    "Dark Mode"
                    input {
                        r#type: "checkbox", role: "switch", checked: is_dark(),
                        onchange: move |evt| is_dark.set(evt.checked())
                    }
                }
            }
            main {
                LoanInputs { inputs }
                div { class: "results",
                    PaymentCard { payment }
                    section { class: "panel details",
                        h2 { "Loan Statistics" }
                        dl {
                            div { dt { "Loan-to-Value (LTV)" } dd { "{ltv:.1}%" } }
                            div { dt { "Total Loan Cost" } dd { {usd(total)} } }
                            div { dt { "Total Interest" } dd { {usd(total - loan.loan_amount)} } }
                        }
                        button {
                            aria_expanded: expanded(),
                            onclick: move |_| expanded.toggle(),
                            "{action} Amortization Schedule"
                            svg { "aria-hidden": "true", width: "16", view_box: "0 0 16 16",
                                path { d: "m3 6 5 5 5-5", fill: "none", stroke: "currentColor", stroke_width: "2" }
                            }
                        }
                    }
                }
            }
            if expanded() {
                Schedule { loan, count }
            }
        }
    }
}

#[component]
fn LoanInputs(mut inputs: Signal<MortgageInputs>) -> Element {
    let loan = inputs();
    let down_pct = loan.down_payment / loan.property_value * 100.0;
    rsx! {
        section { class: "panel inputs",
            h2 { "Loan Information" }

            InputSlider {
                label: "Property Value",
                value: loan.property_value,
                min: 50000.0,
                max: 2000000.0,
                step: 5000.0,
                on_change: move |v| {
                    let mut i = inputs.write();
                    i.property_value = v;
                    if i.down_payment > v { i.down_payment = v; }
                    i.loan_amount = i.property_value - i.down_payment;
                }
            }

            InputSlider {
                label: "Down Payment",
                value: loan.down_payment,
                min: 0.0,
                max: loan.property_value,
                step: 1000.0,
                on_change: move |v| {
                    let mut i = inputs.write();
                    i.down_payment = v;
                    i.loan_amount = i.property_value - i.down_payment;
                }
            }

            div { class: "summary",
                span { "Down Payment " b { "{down_pct:.1}%" } }
                span { "Loan Amount " b { {usd(loan.loan_amount)} } }
            }

            InputSlider {
                label: "Interest Rate",
                value: loan.interest_rate,
                min: 0.0,
                max: 15.0,
                step: 0.125,
                display: format!("{:.3}%", loan.interest_rate),
                on_change: move |v| inputs.write().interest_rate = v
            }

            InputSlider {
                label: "Loan Term",
                display: format!("{} {}", loan.loan_term_years, if loan.loan_term_years == 1 { "year" } else { "years" }),
                value: loan.loan_term_years as f64,
                min: 1.0,
                max: 40.0,
                step: 1.0,
                on_change: move |v| inputs.write().loan_term_years = v as u32
            }

            h2 { "Additional Costs" }

            InputSlider {
                label: "Property Tax",
                unit: "annual",
                value: loan.property_tax_annual,
                min: 0.0,
                max: 20000.0,
                step: 100.0,
                on_change: move |v| inputs.write().property_tax_annual = v
            }

            InputSlider {
                label: "Home Insurance",
                unit: "annual",
                value: loan.home_insurance_annual,
                min: 0.0,
                max: 5000.0,
                step: 50.0,
                on_change: move |v| inputs.write().home_insurance_annual = v
            }

            InputSlider {
                label: "PMI Rate",
                value: loan.pmi_rate,
                min: 0.0,
                max: 2.0,
                step: 0.01,
                unit: "annual",
                display: format!("{:.2}%", loan.pmi_rate),
                on_change: move |v| inputs.write().pmi_rate = v
            }

            InputSlider {
                label: "HOA Fee",
                unit: "monthly",
                value: loan.hoa_monthly,
                min: 0.0,
                max: 1000.0,
                step: 10.0,
                on_change: move |v| inputs.write().hoa_monthly = v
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
    unit: Option<String>,
    display: Option<String>,
    on_change: EventHandler<f64>,
) -> Element {
    let display = display.unwrap_or_else(|| usd(value));
    let fill = (value - min) / (max - min) * 100.0;
    rsx! {
        label { class: "slider",
            span {
                span { "{label}" if let Some(unit) = unit { small { "{unit}" } } }
                b { "{display}" }
            }
            input {
                r#type: "range", min, max, step, value: "{value}",
                aria_valuetext: "{display}", style: "--fill: {fill}%",
                oninput: move |evt| on_change.call(evt.value().parse().unwrap_or(value))
            }
        }
    }
}

#[component]
fn PaymentCard(payment: models::MortgagePayment) -> Element {
    let breakdown = [
        ("Principal & Interest", payment.principal_interest, "accent"),
        ("Property Tax", payment.property_tax, "blue"),
        ("Home Insurance", payment.home_insurance, "gold"),
        ("PMI", payment.pmi, "purple"),
        ("HOA Fee", payment.hoa, "rose"),
    ];
    rsx! {
        section { class: "panel payment",
            div { class: "hero",
                div {
                    h2 { "Total Monthly Payment" }
                    strong { {usd(payment.total_monthly)} }
                }
                svg {
                    "aria-hidden": "true", width: "136", view_box: "0 0 136 84", fill: "none",
                    stroke: "currentColor", stroke_width: "1.7", stroke_linejoin: "round", stroke_linecap: "round",
                    path { d: "M4 75h128M26 75V39L55 12l29 27v36M19 41 55 7l36 34M55 7h34l27 34H91M109 41v34M43 75V50h18v25M70 50h6v10h-6zM93 50h8v10h-8z" }
                    circle { cx: "55", cy: "33", r: "6" }
                    path { d: "M14 75V58m0 8c-13 0-5-23 0-23s13 23 0 23Zm106 9V55m0 11c-15 0-5-26 0-26s15 26 0 26Z" }
                }
            }
            div { class: "details",
                h2 { "Monthly Payment Breakdown" }
                div { class: "bar", "aria-hidden": "true",
                    for (label, amount, color) in breakdown {
                        span { key: "{label}", style: "flex-grow: {amount}; background: var(--{color})" }
                    }
                }
                dl {
                    for (label, amount, color) in breakdown {
                        div { key: "{label}",
                            dt { i { style: "background: var(--{color})" } "{label}" }
                            dd { {usd(amount)} }
                        }
                    }
                }
            }
        }
    }
}

#[component]
fn Schedule(loan: MortgageInputs, mut count: Signal<f64>) -> Element {
    let schedule = MortgageCalculator::generate_amortization_schedule(
        loan.loan_amount,
        loan.interest_rate,
        loan.loan_term_years,
    );
    rsx! {
        section { class: "panel details schedule",
            onmounted: move |evt| async move {
                let _ = evt.scroll_to_with_options(ScrollToOptions {
                    behavior: ScrollBehavior::Instant,
                    vertical: ScrollLogicalPosition::End,
                    ..Default::default()
                }).await;
            },
            div { class: "schedule-heading",
                h2 { "Amortization Schedule" }
                InputSlider {
                    label: "Number of payments", min: 1.0, max: 480.0, step: 1.0,
                    value: count(), display: count().to_string(), on_change: move |v| count.set(v)
                }
            }
            div { class: "table-container", tabindex: "0",
                table { aria_label: "Amortization Schedule",
                    thead {
                        tr {
                            th { "Payment #" }
                            th { "Payment" }
                            th { "Principal" }
                            th { "Interest" }
                            th { "Balance" }
                        }
                    }
                    tbody {
                        for entry in schedule.into_iter().take(count() as usize) {
                            tr { key: "{entry.payment_number}",
                                td { "{entry.payment_number}" }
                                td { {usd(entry.payment_amount)} }
                                td { {usd(entry.principal_payment)} }
                                td { {usd(entry.interest_payment)} }
                                td { {usd(entry.remaining_balance)} }
                            }
                        }
                    }
                }
            }
        }
    }
}
