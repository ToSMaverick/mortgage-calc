use super::{Message, MortgageCalculatorApp, View, body, bold, usd};
use crate::calculator::MortgageCalculator;
use iced::keyboard::{self, Key, key::Named};
use iced::widget::{column, container, operation, row, slider, space};
use iced::{Center, Subscription, Task, border};

#[derive(Debug, Clone, Copy, PartialEq)]
pub enum Input {
    Property,
    Down,
    Rate,
    Term,
    Tax,
    Insurance,
    Pmi,
    Hoa,
    Count,
}

#[derive(Debug, Clone, Copy, PartialEq)]
pub(super) enum Control {
    Appearance,
    Slider(Input),
    Schedule,
}

use Control::{Appearance, Schedule, Slider};
use Input::*;

const TAB_ORDER: [Control; 11] = [
    Appearance,
    Slider(Property),
    Slider(Down),
    Slider(Rate),
    Slider(Term),
    Slider(Tax),
    Slider(Insurance),
    Slider(Pmi),
    Slider(Hoa),
    Schedule,
    Slider(Count),
];

struct Field {
    label: &'static str,
    unit: &'static str,
    formatted: String,
    value: f64,
    range: std::ops::RangeInclusive<f64>,
    step: f64,
}

impl MortgageCalculatorApp {
    fn field(&self, control: Input) -> Field {
        let i = &self.inputs;
        let (label, unit, value, range, step) = match control {
            Property => (
                "Property Value",
                "",
                i.property_value,
                50_000.0..=2_000_000.,
                5_000.,
            ),
            Down => (
                "Down Payment",
                "",
                i.down_payment,
                0.0..=i.property_value,
                5_000.,
            ),
            Rate => ("Interest Rate", "", i.interest_rate, 0.0..=15., 0.125),
            Term => ("Loan Term", "", i.loan_term_years as f64, 1.0..=40., 1.),
            Tax => (
                "Property Tax",
                "annual",
                i.property_tax_annual,
                0.0..=20_000.,
                100.,
            ),
            Insurance => (
                "Home Insurance",
                "annual",
                i.home_insurance_annual,
                0.0..=5_000.,
                50.,
            ),
            Pmi => ("PMI Rate", "annual", i.pmi_rate, 0.0..=2., 0.01),
            Hoa => ("HOA Fee", "monthly", i.hoa_monthly, 0.0..=1_000., 10.),
            Count => (
                "Number of payments",
                "",
                self.num_amortization_entries,
                1.0..=480.,
                1.,
            ),
        };
        let formatted = match control {
            Rate => format!("{value:.3}%"),
            Pmi => format!("{value:.2}%"),
            Term => {
                let unit = if value == 1. { "year" } else { "years" };
                format!("{value} {unit}")
            }
            Count => value.to_string(),
            _ => usd(value),
        };
        Field {
            label,
            unit,
            formatted,
            value,
            range,
            step,
        }
    }

    pub fn subscription(&self) -> Subscription<Message> {
        keyboard::listen().filter_map(|event| match event {
            keyboard::Event::KeyPressed {
                key: Key::Named(key),
                modifiers,
                ..
            } if !modifiers.command() && !modifiers.control() && !modifiers.alt() => {
                Some(Message::Key(key, modifiers.shift()))
            }
            _ => None,
        })
    }

    pub fn update(&mut self, message: Message) -> Task<Message> {
        match message {
            Message::Key(key, shift) => return self.key(key, shift),
            Message::ToggleTheme(dark) => self.dark = dark,
            Message::ToggleSchedule => {
                self.show_amortization = !self.show_amortization;
                self.focus = None;
                if self.show_amortization {
                    return operation::snap_to_end("page");
                }
            }
            Message::Change(control, value) => {
                let i = &mut self.inputs;
                match control {
                    Property => i.property_value = value,
                    Down => i.down_payment = value,
                    Rate => i.interest_rate = value,
                    Term => i.loan_term_years = value as u32,
                    Tax => i.property_tax_annual = value,
                    Insurance => i.home_insurance_annual = value,
                    Pmi => i.pmi_rate = value,
                    Hoa => i.hoa_monthly = value,
                    Count => self.num_amortization_entries = value,
                }
                i.down_payment = i.down_payment.min(i.property_value);
                i.loan_amount = i.property_value - i.down_payment;
                self.payment = MortgageCalculator::calculate_payment(i);
            }
        }
        self.focus = None;
        Task::none()
    }

    fn key(&mut self, key: Named, shift: bool) -> Task<Message> {
        if key == Named::Tab {
            // The payment count is last and only reachable when expanded.
            let len = TAB_ORDER.len() - usize::from(!self.show_amortization);
            let current = TAB_ORDER.iter().position(|&id| Some(id) == self.focus);
            let next = if shift {
                (current.unwrap_or(0) + len - 1) % len
            } else {
                current.map_or(0, |i| (i + 1) % len)
            };
            let control = TAB_ORDER[next];
            self.focus = Some(control);
            return match control {
                Slider(Count) => operation::snap_to_end("page"),
                Slider(Insurance | Pmi | Hoa) | Schedule => {
                    // Reveal the bottom of the cards at the minimum window height.
                    operation::scroll_to("page", operation::AbsoluteOffset { x: 0., y: 170. })
                }
                _ => operation::snap_to("page", operation::RelativeOffset::START),
            };
        }
        if key == Named::Escape {
            self.focus = None;
        }
        let Some(control) = self.focus else {
            return Task::none();
        };
        let action = match control {
            Appearance | Schedule => {
                if !matches!(key, Named::Space | Named::Enter) {
                    return Task::none();
                }
                if control == Schedule {
                    Message::ToggleSchedule
                } else {
                    Message::ToggleTheme(!self.dark)
                }
            }
            Slider(input) => {
                let f = self.field(input);
                let min = *f.range.start();
                let max = *f.range.end();
                let value = match key {
                    Named::Home => min,
                    Named::End => max,
                    Named::ArrowLeft | Named::ArrowDown => f.value - f.step,
                    Named::ArrowRight | Named::ArrowUp => f.value + f.step,
                    Named::PageDown | Named::PageUp if input == Count => {
                        return operation::scroll_by(
                            "payments",
                            operation::AbsoluteOffset {
                                x: 0.,
                                y: if key == Named::PageDown { 320. } else { -320. },
                            },
                        );
                    }
                    _ => return Task::none(),
                };
                Message::Change(input, value.clamp(min, max))
            }
        };
        let task = self.update(action);
        self.focus = Some(control);
        task
    }

    pub(super) fn outline(&self, control: Control, widget: impl Into<View>) -> View {
        let focused = self.focus == Some(control);
        let c = self.colors();
        container(widget)
            .padding(6)
            .style(move |_| {
                let style = container::Style::default();
                if focused {
                    style.border(border::rounded(12).color(c.accent).width(3))
                } else {
                    style
                }
            })
            .into()
    }

    pub(super) fn input(&self, control: Input) -> View {
        let c = self.colors();
        let f = self.field(control);
        let labels = row![
            body(f.label),
            body(f.unit).size(13).color(c.muted),
            space::horizontal(),
            bold(f.formatted).color(c.accent)
        ]
        .spacing(4)
        .align_y(Center)
        .height(22);
        let scale = slider(f.range, f.value, move |v| Message::Change(control, v))
            .step(f.step)
            .height(24)
            .style(move |_, status| c.slider(status));
        self.outline(Slider(control), column![labels, scale])
    }
}
