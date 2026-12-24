use iced::widget::{
    Rule, Space, button, column, container, row, scrollable, slider, text, toggler,
};
use iced::{Alignment, Color, Element, Length, Sandbox, Theme};

use crate::calculator::MortgageCalculator;
use crate::models::{MortgageInputs, MortgagePayment};

pub struct MortgageCalculatorApp {
    inputs: MortgageInputs,
    payment: MortgagePayment,
    show_amortization: bool,
    num_amortization_entries: f64, // Changed to f64 for Slider compatibility
    theme: Theme,
}

#[derive(Debug, Clone)]
pub enum Message {
    PropertyValueChanged(f64),
    DownPaymentChanged(f64),
    InterestRateChanged(f64),
    LoanTermChanged(f64),
    PropertyTaxChanged(f64),
    HomeInsuranceChanged(f64),
    PmiRateChanged(f64),
    HoaMonthlyChanged(f64),
    ToggleAmortization(bool),
    AmortizationEntriesChanged(f64),
    ToggleTheme(bool),
}

impl Sandbox for MortgageCalculatorApp {
    type Message = Message;

    fn new() -> Self {
        let inputs = MortgageInputs::default();
        let payment = MortgageCalculator::calculate_payment(&inputs);

        // Detect system theme
        let theme = match dark_light::detect() {
            Ok(dark_light::Mode::Dark) => Theme::Dark,
            _ => Theme::Light,
        };

        Self {
            inputs,
            payment,
            show_amortization: false,
            num_amortization_entries: 12.0,
            theme,
        }
    }

    fn title(&self) -> String {
        String::from("Mortgage Calculator")
    }

    fn theme(&self) -> Theme {
        self.theme.clone()
    }

    fn update(&mut self, message: Message) {
        match message {
            Message::PropertyValueChanged(value) => self.inputs.property_value = value,
            Message::DownPaymentChanged(value) => self.inputs.down_payment = value,
            Message::InterestRateChanged(value) => self.inputs.interest_rate = value,
            Message::LoanTermChanged(value) => self.inputs.loan_term_years = value as u32,
            Message::PropertyTaxChanged(value) => self.inputs.property_tax_annual = value,
            Message::HomeInsuranceChanged(value) => self.inputs.home_insurance_annual = value,
            Message::PmiRateChanged(value) => self.inputs.pmi_rate = value,
            Message::HoaMonthlyChanged(value) => self.inputs.hoa_monthly = value,
            Message::ToggleAmortization(value) => self.show_amortization = value,
            Message::AmortizationEntriesChanged(value) => self.num_amortization_entries = value,
            Message::ToggleTheme(is_dark) => {
                self.theme = if is_dark { Theme::Dark } else { Theme::Light };
            }
        }

        // Helper logic from original:
        // Ensure loan amount is correctly calculated from property value and down payment
        // Note: In the original, down payment slider max was property value.
        // We should ensure down payment doesn't exceed property value if property value drops.
        if self.inputs.down_payment > self.inputs.property_value {
            self.inputs.down_payment = self.inputs.property_value;
        }

        self.inputs.loan_amount = self.inputs.property_value - self.inputs.down_payment;

        // Recalculate the monthly payment
        self.payment = MortgageCalculator::calculate_payment(&self.inputs);
    }

    fn view(&self) -> Element<'_, Message> {
        let title = text("Mortgage Calculator").size(30);

        let theme_toggler = toggler(
            Some("Dark Mode".to_string()),
            self.theme == Theme::Dark,
            Message::ToggleTheme,
        )
        .width(Length::Shrink);

        let header = row![title, Space::with_width(Length::Fill), theme_toggler]
            .align_items(Alignment::Center);

        // Input Panel
        let loan_info_title = text("Loan Information").size(24);

        // Helper to create labeled sliders
        let slider_row = |label: String, value, range, step, message_fn: fn(f64) -> Message| {
            column![text(label), slider(range, value, message_fn).step(step)].spacing(5)
        };

        let down_payment_percent = if self.inputs.property_value > 0.0 {
            self.inputs.down_payment / self.inputs.property_value * 100.0
        } else {
            0.0
        };

        let loan_inputs = column![
            slider_row(
                format!("Property Value: ${:.2}", self.inputs.property_value),
                self.inputs.property_value,
                50_000.0..=2_000_000.0,
                5_000.0,
                Message::PropertyValueChanged
            ),
            slider_row(
                format!("Down Payment: ${:.2}", self.inputs.down_payment),
                self.inputs.down_payment,
                0.0..=self.inputs.property_value,
                5_000.0,
                Message::DownPaymentChanged
            ),
            text(format!("Down Payment (%): {:.1}%", down_payment_percent)),
            text(format!("Loan Amount: ${:.2}", self.inputs.loan_amount)),
            slider_row(
                format!("Interest Rate: {:.3}%", self.inputs.interest_rate),
                self.inputs.interest_rate,
                0.0..=15.0,
                0.125,
                Message::InterestRateChanged
            ),
            slider_row(
                format!("Loan Term: {} years", self.inputs.loan_term_years),
                self.inputs.loan_term_years as f64,
                1.0..=40.0,
                1.0,
                Message::LoanTermChanged
            ),
        ]
        .spacing(10)
        .padding(10);

        let additional_costs_title = text("Additional Costs").size(24);
        let additional_costs = column![
            slider_row(
                format!(
                    "Property Tax ($/year): ${:.2}",
                    self.inputs.property_tax_annual
                ),
                self.inputs.property_tax_annual,
                0.0..=20_000.0,
                100.0,
                Message::PropertyTaxChanged
            ),
            slider_row(
                format!(
                    "Home Insurance ($/year): ${:.2}",
                    self.inputs.home_insurance_annual
                ),
                self.inputs.home_insurance_annual,
                0.0..=5_000.0,
                50.0,
                Message::HomeInsuranceChanged
            ),
            slider_row(
                format!("PMI Rate: {:.2}%", self.inputs.pmi_rate),
                self.inputs.pmi_rate,
                0.0..=2.0,
                0.01,
                Message::PmiRateChanged
            ),
            slider_row(
                format!("HOA Fees ($/month): ${:.2}", self.inputs.hoa_monthly),
                self.inputs.hoa_monthly,
                0.0..=1_000.0,
                10.0,
                Message::HoaMonthlyChanged
            ),
        ]
        .spacing(10)
        .padding(10);

        // Results Panel
        let results_title = text("Monthly Payment Breakdown").size(24);

        let total_payment_text = text(format!("${:.2}", self.payment.total_monthly))
            .size(40)
            .style(Color::from_rgb(0.0, 0.5, 0.0)); // Green-ish

        let payment_breakdown = column![
            row![
                text("Principal & Interest:"),
                Space::with_width(Length::Fill),
                text(format!("${:.2}", self.payment.principal_interest))
            ],
            row![
                text("Property Tax:"),
                Space::with_width(Length::Fill),
                text(format!("${:.2}", self.payment.property_tax))
            ],
            row![
                text("Home Insurance:"),
                Space::with_width(Length::Fill),
                text(format!("${:.2}", self.payment.home_insurance))
            ],
            if self.payment.pmi > 0.0 {
                row![
                    text("Private Mortgage Insurance:"),
                    Space::with_width(Length::Fill),
                    text(format!("${:.2}", self.payment.pmi))
                ]
            } else {
                row![Space::with_height(0.0)]
            },
            if self.payment.hoa > 0.0 {
                row![
                    text("HOA Fees:"),
                    Space::with_width(Length::Fill),
                    text(format!("${:.2}", self.payment.hoa))
                ]
            } else {
                row![Space::with_height(0.0)]
            }
        ]
        .spacing(5);

        // Stats
        let ltv =
            MortgageCalculator::calculate_ltv(self.inputs.property_value, self.inputs.loan_amount);
        let total_cost = MortgageCalculator::calculate_total_cost(
            self.inputs.loan_amount,
            self.payment.principal_interest,
            self.inputs.loan_term_years,
        );
        let total_interest = total_cost - self.inputs.loan_amount;

        let loan_stats = column![
            text("Loan Statistics").size(20).width(Length::Fill),
            row![
                text("Loan-to-Value Ratio:"),
                Space::with_width(Length::Fill),
                text(format!("{:.1}%", ltv))
            ],
            row![
                text("Total Loan Cost:"),
                Space::with_width(Length::Fill),
                text(format!("${:.2}", total_cost))
            ],
            row![
                text("Total Interest Paid:"),
                Space::with_width(Length::Fill),
                text(format!("${:.2}", total_interest))
            ],
        ]
        .spacing(5);

        let mut content = column![
            header,
            Space::with_height(20),
            row![
                column![
                    loan_info_title,
                    loan_inputs,
                    Space::with_height(20),
                    additional_costs_title,
                    additional_costs
                ]
                .width(Length::FillPortion(1)),
                Space::with_width(40),
                column![
                    results_title,
                    container(
                        column![text("Total Monthly Payment"), total_payment_text]
                            .align_items(Alignment::Center)
                    )
                    .width(Length::Fill)
                    .center_x(),
                    Rule::horizontal(10),
                    payment_breakdown,
                    Rule::horizontal(10),
                    loan_stats,
                    Space::with_height(20),
                    button(if self.show_amortization {
                        "Hide Amortization Schedule"
                    } else {
                        "Show Amortization Schedule"
                    })
                    .on_press(Message::ToggleAmortization(!self.show_amortization))
                ]
                .width(Length::FillPortion(1))
            ]
        ]
        .spacing(10)
        .padding(20)
        .max_width(1000);

        if self.show_amortization {
            let schedule = MortgageCalculator::generate_amortization_schedule(
                self.inputs.loan_amount,
                self.inputs.interest_rate,
                self.inputs.loan_term_years,
            );

            let schedule_controls = row![
                text("Number of payments to show:"),
                slider(
                    1.0..=360.0,
                    self.num_amortization_entries,
                    Message::AmortizationEntriesChanged
                )
                .step(12.0)
                .width(Length::Fixed(200.0)),
                text(format!("{}", self.num_amortization_entries))
            ]
            .spacing(10)
            .align_items(Alignment::Center);

            // Create a simple table-like structure using rows
            let header_row = row![
                text("Pmt #").width(Length::FillPortion(1)),
                text("Payment").width(Length::FillPortion(2)),
                text("Principal").width(Length::FillPortion(2)),
                text("Interest").width(Length::FillPortion(2)),
                text("Balance").width(Length::FillPortion(2)),
            ];

            let entries_to_show = self.num_amortization_entries as usize;
            let mut rows = column![header_row].spacing(5);

            for entry in schedule.iter().take(entries_to_show) {
                rows = rows.push(
                    row![
                        text(entry.payment_number.to_string()).width(Length::FillPortion(1)),
                        text(format!("${:.2}", entry.payment_amount)).width(Length::FillPortion(2)),
                        text(format!("${:.2}", entry.principal_payment))
                            .width(Length::FillPortion(2)),
                        text(format!("${:.2}", entry.interest_payment))
                            .width(Length::FillPortion(2)),
                        text(format!("${:.2}", entry.remaining_balance))
                            .width(Length::FillPortion(2)),
                    ]
                    .spacing(5),
                );
            }

            content = content.push(
                column![
                    text("Amortization Schedule").size(24),
                    schedule_controls,
                    scrollable(rows).height(Length::Fixed(300.0))
                ]
                .spacing(10),
            );
        }

        scrollable(container(content).width(Length::Fill).center_x()).into()
    }
}
