use eframe::egui;
use egui::{Color32, Grid, Label, RichText, Slider, Ui};

use crate::calculator::MortgageCalculator;
use crate::models::{MortgageInputs, MortgagePayment};

pub struct MortgageCalculatorApp {
    inputs: MortgageInputs,
    payment: MortgagePayment,
    show_amortization: bool,
    num_amortization_entries: usize,
}

impl Default for MortgageCalculatorApp {
    fn default() -> Self {
        let inputs = MortgageInputs::default();
        let payment = MortgageCalculator::calculate_payment(&inputs);

        Self {
            inputs,
            payment,
            show_amortization: false,
            num_amortization_entries: 12, // Show first year by default
        }
    }
}

impl eframe::App for MortgageCalculatorApp {
    fn update(&mut self, ctx: &egui::Context, _frame: &mut eframe::Frame) {
        egui::CentralPanel::default().show(ctx, |ui| {
            ui.heading("Mortgage Calculator");

            ui.add_space(10.0);

            egui::ScrollArea::vertical().show(ui, |ui| {
                self.render_input_panel(ui);

                ui.add_space(20.0);

                self.render_results_panel(ui);

                ui.add_space(20.0);

                if self.show_amortization {
                    self.render_amortization_panel(ui);
                }
            });
        });
    }
}

impl MortgageCalculatorApp {
    /// Update calculations when inputs change
    fn update_calculations(&mut self) {
        // Ensure loan amount is correctly calculated from property value and down payment
        self.inputs.loan_amount = self.inputs.property_value - self.inputs.down_payment;

        // Recalculate the monthly payment
        self.payment = MortgageCalculator::calculate_payment(&self.inputs);
    }

    /// Render the input form
    fn render_input_panel(&mut self, ui: &mut Ui) {
        ui.heading("Loan Information");

        ui.group(|ui| {
            Grid::new("loan_inputs_grid")
                .num_columns(2)
                .spacing([10.0, 10.0])
                .show(ui, |ui| {
                    // Property Value
                    ui.label("Property Value ($):");
                    let property_value_response = ui.add(
                        Slider::new(&mut self.inputs.property_value, 50_000.0..=2_000_000.0)
                            .step_by(5_000.0)
                            .smart_aim(true),
                    );
                    ui.end_row();

                    // Down Payment
                    ui.label("Down Payment ($):");
                    let down_payment_response = ui.add(
                        Slider::new(
                            &mut self.inputs.down_payment,
                            0.0..=self.inputs.property_value,
                        )
                        .step_by(5_000.0)
                        .smart_aim(true),
                    );
                    ui.end_row();

                    // Down Payment Percentage (calculated)
                    let down_payment_percent = if self.inputs.property_value > 0.0 {
                        self.inputs.down_payment / self.inputs.property_value * 100.0
                    } else {
                        0.0
                    };
                    ui.label("Down Payment (%):");
                    ui.label(format!("{:.1}%", down_payment_percent));
                    ui.end_row();

                    // Loan Amount (calculated)
                    self.inputs.loan_amount = self.inputs.property_value - self.inputs.down_payment;
                    ui.label("Loan Amount ($):");
                    ui.label(format!("${:.2}", self.inputs.loan_amount));
                    ui.end_row();

                    // Interest Rate
                    ui.label("Interest Rate (%):");
                    let interest_rate_response = ui.add(
                        Slider::new(&mut self.inputs.interest_rate, 0.0..=15.0)
                            .step_by(0.125)
                            .smart_aim(true),
                    );
                    ui.end_row();

                    // Loan Term
                    ui.label("Loan Term (years):");
                    let loan_term_response =
                        ui.add(Slider::new(&mut self.inputs.loan_term_years, 1..=40).step_by(1.0));
                    ui.end_row();

                    // Update calculations if any loan-related input has changed
                    if property_value_response.changed()
                        || down_payment_response.changed()
                        || interest_rate_response.changed()
                        || loan_term_response.changed()
                    {
                        self.update_calculations();
                    }
                });
        });

        ui.add_space(10.0);
        ui.heading("Additional Costs");

        ui.group(|ui| {
            Grid::new("additional_costs_grid")
                .num_columns(2)
                .spacing([10.0, 10.0])
                .show(ui, |ui| {
                    // Property Tax
                    ui.label("Property Tax ($/year):");
                    let property_tax_response = ui.add(
                        Slider::new(&mut self.inputs.property_tax_annual, 0.0..=20_000.0)
                            .step_by(100.0),
                    );
                    ui.end_row();

                    // Home Insurance
                    ui.label("Home Insurance ($/year):");
                    let insurance_response = ui.add(
                        Slider::new(&mut self.inputs.home_insurance_annual, 0.0..=5_000.0)
                            .step_by(50.0),
                    );
                    ui.end_row();

                    // PMI Rate
                    ui.label("PMI Rate (%):");
                    let pmi_response =
                        ui.add(Slider::new(&mut self.inputs.pmi_rate, 0.0..=2.0).step_by(0.01));
                    ui.end_row();

                    // HOA Fees
                    ui.label("HOA Fees ($/month):");
                    let hoa_response = ui.add(
                        Slider::new(&mut self.inputs.hoa_monthly, 0.0..=1_000.0).step_by(10.0),
                    );
                    ui.end_row();

                    // Update calculations if any additional cost has changed
                    if property_tax_response.changed()
                        || insurance_response.changed()
                        || pmi_response.changed()
                        || hoa_response.changed()
                    {
                        self.update_calculations();
                    }
                });
        });
    }

    /// Render the results panel with payment breakdown
    fn render_results_panel(&mut self, ui: &mut Ui) {
        ui.heading("Monthly Payment Breakdown");

        ui.group(|ui| {
            // Format the total monthly payment with a larger, bold font
            let total_text = RichText::new(format!("${:.2}", self.payment.total_monthly))
                .size(24.0)
                .color(Color32::from_rgb(0, 128, 0))
                .strong();

            ui.vertical_centered(|ui| {
                ui.add_space(5.0);
                ui.label("Total Monthly Payment");
                ui.label(total_text);
                ui.add_space(5.0);
            });

            ui.separator();

            Grid::new("payment_breakdown_grid")
                .num_columns(2)
                .spacing([10.0, 10.0])
                .show(ui, |ui| {
                    // Principal and Interest
                    ui.label("Principal & Interest:");
                    ui.label(format!("${:.2}", self.payment.principal_interest));
                    ui.end_row();

                    // Property Tax
                    ui.label("Property Tax:");
                    ui.label(format!("${:.2}", self.payment.property_tax));
                    ui.end_row();

                    // Home Insurance
                    ui.label("Home Insurance:");
                    ui.label(format!("${:.2}", self.payment.home_insurance));
                    ui.end_row();

                    // PMI (only show if applicable)
                    if self.payment.pmi > 0.0 {
                        ui.label("Private Mortgage Insurance:");
                        ui.label(format!("${:.2}", self.payment.pmi));
                        ui.end_row();
                    }

                    // HOA (only show if applicable)
                    if self.payment.hoa > 0.0 {
                        ui.label("HOA Fees:");
                        ui.label(format!("${:.2}", self.payment.hoa));
                        ui.end_row();
                    }
                });

            ui.add_space(10.0);

            // Loan Statistics
            ui.separator();
            ui.label(RichText::new("Loan Statistics").strong());

            Grid::new("loan_stats_grid")
                .num_columns(2)
                .spacing([10.0, 10.0])
                .show(ui, |ui| {
                    // Loan-to-Value Ratio
                    let ltv = MortgageCalculator::calculate_ltv(
                        self.inputs.property_value,
                        self.inputs.loan_amount,
                    );
                    ui.label("Loan-to-Value Ratio:");
                    ui.label(format!("{:.1}%", ltv));
                    ui.end_row();

                    // Total Cost of Loan
                    let total_cost = MortgageCalculator::calculate_total_cost(
                        self.inputs.loan_amount,
                        self.payment.principal_interest,
                        self.inputs.loan_term_years,
                    );
                    ui.label("Total Loan Cost:");
                    ui.label(format!("${:.2}", total_cost));
                    ui.end_row();

                    // Total Interest Paid
                    let total_interest = total_cost - self.inputs.loan_amount;
                    ui.label("Total Interest Paid:");
                    ui.label(format!("${:.2}", total_interest));
                    ui.end_row();
                });

            ui.add_space(10.0);

            // Amortization Schedule Button
            if ui
                .button(if self.show_amortization {
                    "Hide Amortization Schedule"
                } else {
                    "Show Amortization Schedule"
                })
                .clicked()
            {
                self.show_amortization = !self.show_amortization;
            }
        });
    }

    /// Render the amortization schedule panel
    fn render_amortization_panel(&mut self, ui: &mut Ui) {
        ui.heading("Amortization Schedule");

        // Slider to select how many payments to show
        ui.add(Label::new("Number of payments to show:"));
        ui.add(Slider::new(&mut self.num_amortization_entries, 1..=360).step_by(12.0));

        // Generate the amortization schedule
        let schedule = MortgageCalculator::generate_amortization_schedule(
            self.inputs.loan_amount,
            self.inputs.interest_rate,
            self.inputs.loan_term_years,
        );

        // Show the schedule in a scrollable table
        egui::ScrollArea::horizontal().show(ui, |ui| {
            egui::Grid::new("amortization_grid")
                .striped(true)
                .spacing([10.0, 5.0])
                .min_col_width(100.0)
                .show(ui, |ui| {
                    // Header row
                    ui.strong("Payment #");
                    ui.strong("Payment Amount");
                    ui.strong("Principal");
                    ui.strong("Interest");
                    ui.strong("Remaining Balance");
                    ui.end_row();

                    // Data rows
                    let entries_to_show = self.num_amortization_entries.min(schedule.len());

                    for entry in schedule.iter().take(entries_to_show) {
                        ui.label(entry.payment_number.to_string());
                        ui.label(format!("${:.2}", entry.payment_amount));
                        ui.label(format!("${:.2}", entry.principal_payment));
                        ui.label(format!("${:.2}", entry.interest_payment));
                        ui.label(format!("${:.2}", entry.remaining_balance));
                        ui.end_row();
                    }
                });
        });
    }
}
