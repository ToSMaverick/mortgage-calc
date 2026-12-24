mod controls;
mod display;
mod style;

use crate::calculator::MortgageCalculator;
use crate::models::{MortgageInputs, MortgagePayment};
use controls::{
    Control,
    Control::{Appearance, Schedule},
    Input,
    Input::*,
};
use display::{portions, usd};
use iced::keyboard::key::Named;
use iced::widget::{button, column, container, responsive, row, scrollable, space, text, toggler};
use iced::{Center, Color, Element, Fill, Font, Length, Theme, border, font};
use style::Colors;

type View = Element<'static, Message>;

pub struct MortgageCalculatorApp {
    inputs: MortgageInputs,
    payment: MortgagePayment,
    show_amortization: bool,
    num_amortization_entries: f64,
    dark: bool,
    focus: Option<Control>,
}

#[derive(Debug, Clone)]
pub enum Message {
    Change(Input, f64),
    ToggleTheme(bool),
    ToggleSchedule,
    Key(Named, bool),
}

impl MortgageCalculatorApp {
    pub fn new() -> Self {
        let inputs = MortgageInputs::default();
        Self {
            payment: MortgageCalculator::calculate_payment(&inputs),
            inputs,
            show_amortization: false,
            num_amortization_entries: 12.,
            dark: matches!(dark_light::detect(), Ok(dark_light::Mode::Dark)),
            focus: None,
        }
    }

    fn colors(&self) -> Colors {
        if self.dark { style::DARK } else { style::LIGHT }
    }

    pub fn theme(&self) -> Theme {
        self.colors().theme()
    }

    pub fn view(&self) -> Element<'_, Message> {
        responsive(|size| {
            let compact = size.width <= 950.;
            let side = if compact { 16 } else { 28 };
            let pad = if compact { 16 } else { 24 };
            let c = self.colors();
            let switch = toggler(self.dark)
                .size(22)
                .on_toggle(Message::ToggleTheme)
                .style(move |theme, status| c.switch(theme, status));
            let header = row![
                bold("Mortgage Calculator").size(23),
                space::horizontal(),
                body("Dark Mode"),
                space().width(6),
                self.outline(Appearance, switch)
            ]
            .align_y(Center)
            .height(72);
            let mut page = column![
                row![
                    self.inputs_panel(pad),
                    column![self.payment_panel(pad), self.statistics(pad)]
                        .spacing(20)
                        .width(Fill)
                ]
                .spacing(20)
            ]
            .spacing(20);
            if self.show_amortization {
                page = page.push(self.schedule(pad));
            }
            column![
                container(container(header).max_width(1200).padding([0, side])).center_x(Fill),
                scrollable(
                    container(
                        container(page)
                            .max_width(1200)
                            .padding(iced::Padding::new(0.).horizontal(side as f32).bottom(24))
                    )
                    .center_x(Fill)
                )
                .id("page")
            ]
            .into()
        })
        .into()
    }

    fn inputs_panel(&self, pad: u16) -> View {
        let c = self.colors();
        let i = &self.inputs;
        let summary = container(
            row![
                body("Down Payment").size(13).color(c.muted),
                bold(format!("{:.1}%", i.down_payment / i.property_value * 100.))
                    .size(13)
                    .color(c.accent),
                space::horizontal(),
                body("Loan Amount").size(13).color(c.muted),
                bold(usd(i.loan_amount)).size(13).color(c.accent)
            ]
            .spacing(6)
            .align_y(Center)
            .height(22),
        )
        .padding([9, 12])
        .style(move |_| container::background(c.tint).border(border::rounded(9)));
        let content = column![
            container(heading("Loan Information")).padding([0, 6]),
            space().height(9),
            self.input(Property),
            space().height(4),
            self.input(Down),
            container(summary).padding([9, 6]),
            self.input(Rate),
            space().height(4),
            self.input(Term),
            container(divider(c)).padding([10, 6]),
            container(heading("Additional Costs")).padding([6, 6]),
            space().height(4),
            self.input(Tax),
            space().height(4),
            self.input(Insurance),
            space().height(4),
            self.input(Pmi),
            space().height(4),
            self.input(Hoa)
        ];
        container(content)
            .width(Fill)
            .padding(
                iced::Padding::new(20.)
                    .horizontal((pad - 6) as f32)
                    .bottom(14),
            )
            .style(move |_| c.panel())
            .into()
    }

    fn payment_panel(&self, pad: u16) -> View {
        let c = self.colors();
        let p = &self.payment;
        let hero = container(
            column![
                bold("Total Monthly Payment")
                    .size(16)
                    .height(24)
                    .align_y(Center),
                bold(usd(p.total_monthly))
                    .size(44)
                    .height(54)
                    .align_y(Center)
            ]
            .spacing(6),
        )
        .width(Fill)
        .padding([20, pad])
        .style(move |_| {
            container::background(c.hero)
                .color(Color::WHITE)
                .border(border::rounded(border::top(18)))
        });
        let entries = [
            ("Principal & Interest", p.principal_interest, c.accent),
            ("Property Tax", p.property_tax, c.tax),
            ("Home Insurance", p.home_insurance, c.insurance),
            ("PMI", p.pmi, c.pmi),
            ("HOA Fee", p.hoa, c.hoa),
        ];
        let weights = portions(entries.map(|(_, v, _)| v));
        let mut bar = row![];
        let mut rows = column![];
        for (index, (label, value, color)) in entries.into_iter().enumerate() {
            if weights[index] > 0 {
                let first = weights[..index].iter().all(|&w| w == 0);
                let last = weights[index + 1..].iter().all(|&w| w == 0);
                let radius =
                    border::left(if first { 5 } else { 0 }).right(if last { 5 } else { 0 });
                bar = bar.push(
                    container(space())
                        .width(Length::FillPortion(weights[index]))
                        .height(10)
                        .style(move |_| {
                            container::background(color).border(border::rounded(radius))
                        }),
                );
            }
            if index > 0 {
                rows = rows.push(divider(c));
            }
            rows = rows.push(detail(c, label, usd(value), Some(color)));
        }
        let track = container(bar)
            .width(Fill)
            .height(10)
            .style(move |_| container::background(c.line).border(border::rounded(5)));
        let breakdown = column![
            heading("Monthly Payment Breakdown"),
            space().height(14),
            track,
            space().height(10),
            rows
        ]
        .padding([20, pad]);
        container(column![hero, breakdown])
            .width(Fill)
            .style(move |_| c.panel())
            .into()
    }

    fn statistics(&self, pad: u16) -> View {
        let i = &self.inputs;
        let c = self.colors();
        let ltv = MortgageCalculator::calculate_ltv(i.property_value, i.loan_amount);
        let cost = MortgageCalculator::calculate_total_cost(
            i.loan_amount,
            self.payment.principal_interest,
            i.loan_term_years,
        );
        let label = if self.show_amortization {
            "Hide Amortization Schedule  ⌃"
        } else {
            "Show Amortization Schedule  ⌄"
        };
        let toggle = button(bold(label).center().width(Fill).height(Fill))
            .height(44)
            .width(Fill)
            .on_press(Message::ToggleSchedule)
            .style(move |_, status| c.button(status));
        let rows = column![
            heading("Loan Statistics"),
            space().height(10),
            detail(c, "Loan-to-Value (LTV)", format!("{ltv:.1}%"), None),
            divider(c),
            detail(c, "Total Loan Cost", usd(cost), None),
            divider(c),
            detail(c, "Total Interest", usd(cost - i.loan_amount), None),
        ]
        .padding([0, 6]);
        container(column![
            rows,
            space().height(10),
            self.outline(Schedule, toggle)
        ])
        .padding(
            iced::Padding::new(20.)
                .horizontal((pad - 6) as f32)
                .bottom(14),
        )
        .style(move |_| c.panel())
        .width(Fill)
        .into()
    }

    fn schedule(&self, pad: u16) -> View {
        let c = self.colors();
        let i = &self.inputs;
        let controls = row![
            heading("Amortization Schedule"),
            space::horizontal(),
            container(self.input(Count)).width(288)
        ]
        .align_y(Center);
        let header = table_row(
            ["Payment #", "Payment", "Principal", "Interest", "Balance"].map(String::from),
            c.tint,
            true,
        );
        let entries = MortgageCalculator::generate_amortization_schedule(
            i.loan_amount,
            i.interest_rate,
            i.loan_term_years,
        );
        let mut rows = column![];
        for entry in entries.iter().take(self.num_amortization_entries as usize) {
            let cells = [
                entry.payment_number.to_string(),
                usd(entry.payment_amount),
                usd(entry.principal_payment),
                usd(entry.interest_payment),
                usd(entry.remaining_balance),
            ];
            let fill = if entry.payment_number % 2 == 0 {
                c.canvas
            } else {
                c.panel
            };
            rows = rows.push(iced::widget::hover(
                table_row(cells.clone(), fill, false),
                table_row(cells, c.tint, false),
            ));
        }
        let table = container(scrollable(rows).id("payments")).max_height(320);
        container(column![controls, space().height(16), header, table])
            .width(Fill)
            .padding([20, pad])
            .style(move |_| c.panel())
            .into()
    }
}

fn table_row(cells: [String; 5], fill: Color, header: bool) -> View {
    let mut line = row![];
    for (index, value) in cells.into_iter().enumerate() {
        let label = if header { bold(value) } else { body(value) };
        line =
            line.push(
                label
                    .width(Fill)
                    .align_x(if index == 0 { iced::Left } else { iced::Right }),
            );
    }
    container(line.height(22).align_y(Center))
        .padding([9, 14])
        .style(move |_| container::background(fill))
        .into()
}

fn divider(c: Colors) -> View {
    container(space())
        .width(Fill)
        .height(1)
        .style(move |_| container::background(c.line))
        .into()
}

fn detail(c: Colors, label: &'static str, value: String, dot: Option<Color>) -> View {
    let mut line = row![];
    if let Some(color) = dot {
        line = line.push(
            container(space())
                .width(10)
                .height(10)
                .style(move |_| container::background(color).border(border::rounded(5))),
        );
    }
    line.push(body(label).color(c.muted))
        .push(space::horizontal())
        .push(bold(value))
        .spacing(10)
        .height(36)
        .align_y(Center)
        .into()
}

const UI_FONT: Font = if cfg!(target_os = "macos") {
    Font::with_name("Helvetica Neue")
} else if cfg!(target_os = "windows") {
    Font::with_name("Segoe UI")
} else {
    Font::DEFAULT
};

fn body(value: impl Into<String>) -> text::Text<'static> {
    text(value.into()).size(15).font(Font {
        weight: font::Weight::Medium,
        ..UI_FONT
    })
}

fn bold(value: impl Into<String>) -> text::Text<'static> {
    body(value).font(Font {
        weight: font::Weight::Bold,
        ..UI_FONT
    })
}

fn heading(label: &'static str) -> text::Text<'static> {
    bold(label).size(18).height(24).align_y(Center)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn keyboard_reaches_schedule_and_respects_payment_limits() {
        let mut app = MortgageCalculatorApp::new();
        let _ = app.update(Message::Key(Named::Tab, true));
        let _ = app.update(Message::Key(Named::Enter, false));
        assert!(app.show_amortization);
        let _ = app.update(Message::Key(Named::Tab, false));
        assert_eq!(app.num_amortization_entries, 12.);
        let _ = app.update(Message::Key(Named::End, false));
        let _ = app.update(Message::Key(Named::ArrowRight, false));
        assert_eq!(app.num_amortization_entries, 480.);
        let _ = app.update(Message::Key(Named::Home, false));
        assert_eq!(app.num_amortization_entries, 1.);
    }
}
