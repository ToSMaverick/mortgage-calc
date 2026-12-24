mod format;
mod style;

use crate::{calculator::MortgageCalculator, models::MortgageInputs};
use egui::{
    Align, Color32, CornerRadius, Frame, Layout, Margin, Rect, Response, ScrollArea, Sense, Slider,
    StrokeKind, Theme, Ui, WidgetInfo, pos2, vec2,
};
use format::{segments, usd};
use style::{Palette, figure, text};

const TABLE_ROW_HEIGHT: f32 = 40.;

pub struct MortgageCalculatorApp {
    inputs: MortgageInputs,
    expanded: bool,
    payments: usize,
}

impl MortgageCalculatorApp {
    pub fn new(ctx: &egui::Context) -> Self {
        style::platform_font(ctx);
        Self {
            inputs: MortgageInputs::default(),
            expanded: false,
            payments: 12,
        }
    }
}

impl eframe::App for MortgageCalculatorApp {
    fn ui(&mut self, ui: &mut Ui, _frame: &mut eframe::Frame) {
        // eframe follows the system theme until the first explicit selection.
        let dark = ui.ctx().theme() == Theme::Dark;
        let p = Palette::new(dark);
        let width = ui.available_width();
        let padding = if width <= 950. { 16 } else { 24 };
        let side = ((width - 1200.) / 2.).max(if width <= 950. { 16. } else { 28. });
        egui::CentralPanel::default()
            .frame(Frame::NONE.fill(p.canvas))
            .show(ui, |ui| {
                ui.spacing_mut().item_spacing = vec2(20., 0.);
                ui.spacing_mut().interact_size.y = 24.;
                ui.spacing_mut().scroll.fade.strength = 0.;
                let mut shell = ui.new_child(
                    egui::UiBuilder::new().max_rect(ui.max_rect().shrink2(vec2(side, 0.))),
                );
                p.header(&mut shell, dark);
                ScrollArea::vertical().show(&mut shell, |ui| {
                    let was_expanded = self.expanded;
                    ui.columns_const(|[left, right]| {
                        p.card(padding)
                            .show(left, |ui| p.inputs(ui, &mut self.inputs));
                        p.results(right, padding, &self.inputs, &mut self.expanded);
                    });
                    if self.expanded {
                        ui.add_space(20.);
                        p.card(padding)
                            .show(ui, |ui| p.schedule(ui, &self.inputs, &mut self.payments));
                    }
                    ui.add_space(24.);
                    if self.expanded && !was_expanded {
                        ui.scroll_to_cursor(Some(Align::BOTTOM));
                    }
                });
            });
    }
}

fn row<R>(ui: &mut Ui, height: f32, contents: impl FnOnce(&mut Ui) -> R) -> R {
    ui.allocate_ui_with_layout(
        vec2(ui.available_width(), height),
        Layout::left_to_right(Align::Center),
        |ui| {
            ui.set_min_size(ui.available_size());
            ui.spacing_mut().item_spacing.x = 0.;
            contents(ui)
        },
    )
    .inner
}

fn right(ui: &mut Ui, contents: impl FnOnce(&mut Ui)) {
    ui.with_layout(Layout::right_to_left(Align::Center), contents);
}

impl Palette {
    fn card(&self, padding: i8) -> Frame {
        Frame::NONE
            .fill(self.panel)
            .stroke((1., self.border))
            .corner_radius(18)
            .shadow(egui::epaint::Shadow {
                offset: [0, 3],
                blur: 8,
                spread: 0,
                color: Color32::from_rgba_unmultiplied(8, 30, 50, 8),
            })
            .inner_margin(Margin::symmetric(padding, 20))
    }

    fn heading(&self, ui: &mut Ui, title: &str) {
        row(ui, 24., |ui| {
            ui.label(text(title, 18., 650., self.ink));
        });
    }

    fn focus(&self, ui: &Ui, response: &Response, radius: u8) {
        if response.has_focus() {
            ui.painter().rect_stroke(
                response.rect.expand(3.),
                radius,
                (3., self.accent),
                StrokeKind::Outside,
            );
        }
    }

    fn header(&self, ui: &mut Ui, dark: bool) {
        row(ui, 72., |ui| {
            if cfg!(target_os = "macos") {
                ui.add_space(78.);
            }
            ui.label(text("Mortgage Calculator", 23., 700., self.ink));
            let mut controls_left = ui.max_rect().left();
            right(ui, |ui| {
                let (rect, response) = ui.allocate_exact_size(vec2(42., 24.), Sense::click());
                response.widget_info(|| {
                    WidgetInfo::selected(egui::Role::CheckBox, true, dark, "Dark Mode")
                });
                ui.painter()
                    .rect_filled(rect, 12, if dark { self.accent } else { self.muted });
                ui.painter().circle_filled(
                    rect.center() + vec2(if dark { 9. } else { -9. }, 0.),
                    9.,
                    self.contrast,
                );
                self.focus(ui, &response, 15);
                ui.add_space(12.);
                let label = ui.add(
                    egui::Label::new(text("Dark Mode", 15., 500., self.ink))
                        .selectable(false)
                        .sense(Sense::CLICK),
                );
                if response.clicked() || label.clicked() {
                    ui.ctx()
                        .set_theme(if dark { Theme::Light } else { Theme::Dark });
                }
                controls_left = label.rect.left();
            });
            if cfg!(target_os = "macos") {
                let drag_rect = ui.max_rect().with_max_x(controls_left);
                let drag = ui.interact(drag_rect, ui.scope_id().with("header-drag"), Sense::DRAG);
                if drag.drag_started_by(egui::PointerButton::Primary) {
                    ui.ctx().send_viewport_cmd(egui::ViewportCommand::StartDrag);
                }
            }
        });
    }

    fn slider<T: egui::emath::Numeric>(
        &self,
        ui: &mut Ui,
        (name, hint): (&str, &str),
        value: &mut T,
        range: std::ops::RangeInclusive<T>,
        step: f64,
        display: impl Fn(T) -> String,
    ) {
        let min = range.start().to_f64();
        let max = range.end().to_f64();
        let label_id = row(ui, 22., |ui| {
            let id = ui.label(text(name, 15., 500., self.ink)).id;
            if !hint.is_empty() {
                ui.add_space(4.);
                ui.label(text(hint, 13., 500., self.muted));
            }
            right(ui, |ui| {
                ui.label(figure(display(*value), 15., 650., self.accent));
            });
            id
        });
        let response = ui
            .scope(|ui| {
                ui.spacing_mut().slider_width = ui.available_width();
                ui.set_opacity(0.);
                ui.add(
                    Slider::new(value, range)
                        .step_by(step)
                        .show_value(false)
                        .smart_aim(false),
                )
            })
            .inner
            .labelled_by(label_id);
        // The inline label precedes the slider, so refresh it in this frame.
        if response.changed() {
            ui.ctx().request_discard("slider value changed");
        }
        let rect = response.rect;
        let fraction = ((value.to_f64() - min) / (max - min)) as f32;
        let x = egui::lerp(rect.x_range().shrink(8.5), fraction);
        let center = pos2(x, rect.center().y);
        let track = Rect::from_center_size(rect.center(), vec2(rect.width(), 5.));
        ui.painter().rect_filled(track, 3, self.track);
        ui.painter()
            .rect_filled(track.with_max_x(x), 3, self.accent);
        let ring = if response.hovered() || response.dragged() {
            self.hover
        } else {
            self.accent
        };
        let shadow = egui::epaint::Shadow {
            offset: [0, 1],
            blur: 3,
            spread: 0,
            color: Color32::from_rgba_unmultiplied(8, 30, 50, 51),
        };
        ui.painter()
            .add(shadow.as_shape(Rect::from_center_size(center, vec2(17., 17.)), 9));
        ui.painter().circle_filled(center, 8.5, ring);
        ui.painter().circle_filled(center, 4.5, self.panel);
        if response.has_focus() {
            ui.painter().circle_stroke(center, 13., (3., self.accent));
        }
    }

    fn inputs(&self, ui: &mut Ui, i: &mut MortgageInputs) {
        self.heading(ui, "Loan Information");
        ui.add_space(18.);
        self.slider(
            ui,
            ("Property Value", ""),
            &mut i.property_value,
            50_000.0..=2_000_000.,
            5000.,
            usd,
        );
        ui.add_space(15.);
        self.slider(
            ui,
            ("Down Payment", ""),
            &mut i.down_payment,
            0.0..=i.property_value,
            5000.,
            usd,
        );
        i.loan_amount = i.property_value - i.down_payment;
        ui.add_space(15.);
        Frame::NONE
            .fill(self.tint)
            .corner_radius(9)
            .inner_margin(Margin::symmetric(12, 9))
            .show(ui, |ui| {
                row(ui, 22., |ui| {
                    ui.label(text("Down Payment", 13., 500., self.muted));
                    ui.add_space(8.);
                    ui.label(figure(
                        format!("{:.1}%", 100. * i.down_payment / i.property_value),
                        13.,
                        650.,
                        self.accent,
                    ));
                    right(ui, |ui| {
                        ui.label(figure(usd(i.loan_amount), 13., 650., self.accent));
                        ui.add_space(8.);
                        ui.label(text("Loan Amount", 13., 500., self.muted));
                    });
                });
            });
        ui.add_space(15.);
        self.slider(
            ui,
            ("Interest Rate", ""),
            &mut i.interest_rate,
            0.0..=15.,
            0.125,
            |v| format!("{v:.3}%"),
        );
        ui.add_space(15.);
        self.slider(
            ui,
            ("Loan Term", ""),
            &mut i.loan_term_years,
            1..=40,
            1.,
            |v| {
                if v == 1 {
                    "1 year".into()
                } else {
                    format!("{v} years")
                }
            },
        );
        ui.add_space(15.);
        let (rule, _) = ui.allocate_exact_size(vec2(ui.available_width(), 1.), Sense::hover());
        ui.painter().rect_filled(rule, 0, self.border);
        ui.add_space(16.);
        self.heading(ui, "Additional Costs");
        ui.add_space(19.);
        self.slider(
            ui,
            ("Property Tax", "annual"),
            &mut i.property_tax_annual,
            0.0..=20000.,
            100.,
            usd,
        );
        ui.add_space(16.);
        self.slider(
            ui,
            ("Home Insurance", "annual"),
            &mut i.home_insurance_annual,
            0.0..=5000.,
            50.,
            usd,
        );
        ui.add_space(16.);
        self.slider(
            ui,
            ("PMI Rate", "annual"),
            &mut i.pmi_rate,
            0.0..=2.,
            0.01,
            |v| format!("{v:.2}%"),
        );
        ui.add_space(16.);
        self.slider(
            ui,
            ("HOA Fee", "monthly"),
            &mut i.hoa_monthly,
            0.0..=1000.,
            10.,
            usd,
        );
    }

    fn result_row(
        &self,
        ui: &mut Ui,
        label: &str,
        value: String,
        dot: Option<Color32>,
        last: bool,
    ) {
        row(ui, 37., |ui| {
            if let Some(color) = dot {
                let (rect, _) = ui.allocate_exact_size(vec2(10., 10.), Sense::hover());
                ui.painter().circle_filled(rect.center(), 5., color);
                ui.add_space(10.);
            }
            ui.label(text(label, 15., 500., self.muted));
            right(ui, |ui| {
                ui.label(figure(value, 15., 650., self.ink));
            });
            if !last {
                ui.painter().hline(
                    ui.max_rect().x_range(),
                    ui.max_rect().bottom(),
                    (1., self.border),
                );
            }
        });
    }

    fn results(&self, ui: &mut Ui, padding: i8, i: &MortgageInputs, expanded: &mut bool) {
        let payment = MortgageCalculator::calculate_payment(i);
        let amounts = [
            payment.principal_interest,
            payment.property_tax,
            payment.home_insurance,
            payment.pmi,
            payment.hoa,
        ];
        let labels = [
            "Principal & Interest",
            "Property Tax",
            "Home Insurance",
            "PMI",
            "HOA Fee",
        ];
        self.card(padding).inner_margin(0).show(ui, |ui| {
            Frame::NONE
                .fill(self.hero)
                .corner_radius(CornerRadius {
                    nw: 17,
                    ne: 17,
                    sw: 0,
                    se: 0,
                })
                .inner_margin(Margin::symmetric(padding, 23))
                .show(ui, |ui| {
                    if padding == 24 && ui.available_width() >= 430. {
                        style::house(ui.painter(), ui.max_rect().right_top());
                    }
                    row(ui, 24., |ui| {
                        ui.label(text("Total Monthly Payment", 16., 550., Color32::WHITE));
                    });
                    row(ui, 54., |ui| {
                        ui.label(figure(
                            usd(payment.total_monthly),
                            44.,
                            700.,
                            Color32::WHITE,
                        ));
                    });
                });
            Frame::NONE
                .inner_margin(Margin::symmetric(padding, 20))
                .show(ui, |ui| {
                    self.heading(ui, "Monthly Payment Breakdown");
                    ui.add_space(14.);
                    let (bar, _) =
                        ui.allocate_exact_size(vec2(ui.available_width(), 10.), Sense::hover());
                    let spans = segments(amounts);
                    if spans.is_empty() {
                        ui.painter().rect_filled(bar, 5, self.track);
                    }
                    for (idx, span) in spans {
                        let left = if span.start == 0. { 5 } else { 0 };
                        let right = if span.end == 1. { 5 } else { 0 };
                        let rect = bar
                            .with_min_x(bar.left() + span.start * bar.width())
                            .with_max_x(bar.left() + span.end * bar.width());
                        ui.painter().rect_filled(
                            rect,
                            CornerRadius {
                                nw: left,
                                sw: left,
                                ne: right,
                                se: right,
                            },
                            self.costs[idx],
                        );
                    }
                    ui.add_space(10.);
                    for (idx, label) in labels.iter().enumerate() {
                        self.result_row(
                            ui,
                            label,
                            usd(amounts[idx]),
                            Some(self.costs[idx]),
                            idx == 4,
                        );
                    }
                });
        });
        ui.add_space(20.);
        self.card(padding).show(ui, |ui| {
            self.heading(ui, "Loan Statistics");
            ui.add_space(9.);
            let ltv = MortgageCalculator::calculate_ltv(i.property_value, i.loan_amount);
            let cost = MortgageCalculator::calculate_total_cost(
                i.loan_amount,
                payment.principal_interest,
                i.loan_term_years,
            );
            self.result_row(ui, "Loan-to-Value (LTV)", format!("{ltv:.1}%"), None, false);
            self.result_row(ui, "Total Loan Cost", usd(cost), None, false);
            self.result_row(ui, "Total Interest", usd(cost - i.loan_amount), None, true);
            ui.add_space(16.);
            let label = if *expanded {
                "Hide Amortization Schedule"
            } else {
                "Show Amortization Schedule"
            };
            let (rect, response) =
                ui.allocate_exact_size(vec2(ui.available_width(), 44.), Sense::click());
            response.widget_info(|| WidgetInfo::labeled(egui::Role::Button, true, label));
            let fill = if response.hovered() || response.is_pointer_button_down_on() {
                self.hover
            } else {
                self.accent
            };
            ui.painter().rect_filled(rect, 10, fill);
            let galley = egui::WidgetText::from(text(label, 16., 650., self.contrast)).into_galley(
                ui,
                Some(egui::TextWrapMode::Extend),
                f32::INFINITY,
                egui::TextStyle::Button,
            );
            let chevron_gap = 10.;
            let chevron_w = 10.;
            let total_w = galley.size().x + chevron_gap + chevron_w;
            let start_x = rect.center().x - total_w / 2.;
            let text_pos = pos2(start_x, rect.center().y - galley.size().y / 2.);
            let cx = start_x + galley.size().x + chevron_gap + chevron_w / 2.;
            let cy = rect.center().y;
            let dy = if *expanded { -2.5 } else { 2.5 };
            ui.painter().galley(text_pos, galley, self.contrast);
            ui.painter().add(egui::Shape::line(
                vec![
                    pos2(cx - 5., cy - dy),
                    pos2(cx, cy + dy),
                    pos2(cx + 5., cy - dy),
                ],
                egui::Stroke::new(2., self.contrast),
            ));
            self.focus(ui, &response, 13);
            if response.clicked() {
                *expanded = !*expanded;
            }
        });
    }

    fn schedule(&self, ui: &mut Ui, i: &MortgageInputs, payments: &mut usize) {
        row(ui, 46., |ui| {
            ui.label(text("Amortization Schedule", 18., 650., self.ink));
            ui.add_space(ui.available_width() - 288.);
            ui.vertical(|ui| {
                self.slider(ui, ("Number of payments", ""), payments, 1..=480, 1., |v| {
                    v.to_string()
                })
            });
        });
        ui.add_space(16.);
        self.table_row(
            ui,
            ["Payment #", "Payment", "Principal", "Interest", "Balance"],
            None,
        );
        let entries = MortgageCalculator::generate_amortization_schedule(
            i.loan_amount,
            i.interest_rate,
            i.loan_term_years,
        );
        let count = (*payments).min(entries.len());
        // The fixed header and eight body rows share the 360-point viewport.
        let height = count.min(8) as f32 * TABLE_ROW_HEIGHT;
        let viewport = Rect::from_min_size(
            ui.next_widget_position(),
            vec2(ui.available_width(), height),
        );
        let table = ui.interact(
            viewport,
            ui.scope_id().with("schedule"),
            Sense::focusable_noninteractive(),
        );
        table.widget_info(|| WidgetInfo::labeled(egui::Role::Table, true, "Amortization Schedule"));
        ScrollArea::vertical()
            .id_salt("payments")
            .min_scrolled_height(height)
            .max_height(height)
            .show_rows(ui, TABLE_ROW_HEIGHT, count, |ui, range| {
                if table.has_focus() {
                    ui.memory_mut(|m| {
                        m.set_focus_lock_filter(
                            table.id,
                            egui::EventFilter {
                                vertical_arrows: true,
                                ..Default::default()
                            },
                        );
                    });
                    let delta = ui.input(|input| {
                        let pages = input.num_presses(egui::Key::PageUp) as f32
                            - input.num_presses(egui::Key::PageDown) as f32;
                        let rows = input.num_presses(egui::Key::ArrowUp) as f32
                            - input.num_presses(egui::Key::ArrowDown) as f32;
                        pages * height + rows * TABLE_ROW_HEIGHT
                    });
                    if delta != 0. {
                        ui.scroll_with_delta(vec2(0., delta));
                    }
                }
                for index in range {
                    let e = &entries[index];
                    self.table_row(
                        ui,
                        [
                            e.payment_number.to_string(),
                            usd(e.payment_amount),
                            usd(e.principal_payment),
                            usd(e.interest_payment),
                            usd(e.remaining_balance),
                        ],
                        Some(index),
                    );
                }
            });
        self.focus(ui, &table, 3);
    }

    fn table_row(&self, ui: &mut Ui, values: [impl Into<String>; 5], index: Option<usize>) {
        let rect = Rect::from_min_size(
            ui.next_widget_position(),
            vec2(ui.available_width(), TABLE_ROW_HEIGHT),
        );
        let fill = match index {
            None => self.tint,
            Some(_) if ui.rect_contains_pointer(rect) => self.tint,
            Some(i) if i % 2 == 1 => self.canvas,
            _ => self.panel,
        };
        ui.painter().rect_filled(rect, 0, fill);
        ui.scope(|ui| {
            ui.spacing_mut().item_spacing.x = 0.;
            ui.columns_const(|cols: &mut [Ui; 5]| {
                for (n, (col, value)) in cols.iter_mut().zip(values).enumerate() {
                    row(col, TABLE_ROW_HEIGHT, |ui| {
                        let cell = if index.is_none() {
                            text(value, 15., 650., self.ink)
                        } else {
                            figure(value, 15., 500., self.ink)
                        };
                        if n == 0 {
                            ui.add_space(14.);
                            ui.label(cell);
                        } else {
                            right(ui, |ui| {
                                ui.add_space(14.);
                                ui.label(cell);
                            });
                        }
                    });
                }
            });
        });
    }
}
