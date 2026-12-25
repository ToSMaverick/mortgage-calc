mod display;
mod field;
mod style;

use crate::models::{MortgageInputs, MortgagePayment};
use display::{money, shares, years};
use field::Field;
use gpui::{
    App, Context, Div, FontFeatures, FontWeight, MouseButton, MouseDownEvent, MouseMoveEvent,
    ScrollHandle, Window, div, prelude::*, px, relative, rgb,
};
use gpui_base::{Button, Switch};
use gpui_component::{ActiveTheme, Theme, ThemeMode, h_flex, slider::SliderEvent, v_flex};
use style::{STRONG, Style, heading};

pub struct Calculator {
    property: Field,
    down: Field,
    rate: Field,
    term: Field,
    tax: Field,
    insurance: Field,
    pmi: Field,
    hoa: Field,
    payments: Field,
    show_schedule: bool,
    dragging_header: bool,
    scroll: ScrollHandle,
    schedule_scroll: ScrollHandle,
}

impl Calculator {
    pub fn new(window: &Window, cx: &mut Context<Self>) -> Self {
        let property = Field::new("Property Value", 50000., 2000000., 5000., 300000., cx);
        let term = Field::new("Loan Term", 1., 40., 1., 30., cx);
        cx.subscribe_in(&property.state, window, |this, _, event, window, cx| {
            if let SliderEvent::Change(value) = event {
                this.down.limit(value.start(), window, cx);
            }
        })
        .detach();
        Self {
            property,
            term,
            down: Field::new("Down Payment", 0., 300000., 1000., 60000., cx),
            rate: Field::new("Interest Rate", 0., 15., 0.125, 5.5, cx),
            tax: Field::new("Property Tax", 0., 20000., 100., 3000., cx),
            insurance: Field::new("Home Insurance", 0., 5000., 50., 1200., cx),
            pmi: Field::new("PMI Rate", 0., 2., 0.01, 0.5, cx),
            hoa: Field::new("HOA Fee", 0., 1000., 10., 0., cx),
            payments: Field::new("Number of payments", 1., 480., 1., 12., cx),
            show_schedule: false,
            dragging_header: false,
            scroll: ScrollHandle::new(),
            schedule_scroll: ScrollHandle::new(),
        }
    }

    fn inputs(&self, cx: &App) -> MortgageInputs {
        MortgageInputs {
            property_value: self.property.value(cx),
            down_payment: self.down.value(cx),
            interest_rate: self.rate.value(cx),
            term: self.term.value(cx) as u32,
            property_tax: self.tax.value(cx),
            insurance: self.insurance.value(cx),
            pmi_rate: (self.pmi.value(cx) * 100.).round() / 100.,
            hoa: self.hoa.value(cx),
        }
    }

    fn controls(&self, inputs: &MortgageInputs, s: Style, window: &Window, cx: &App) -> Div {
        let metric = |label: &'static str, value: String| {
            h_flex()
                .gap(px(if s.compact { 4. } else { 8. }))
                .child(label)
                .child(div().text_color(s.accent).font_weight(STRONG).child(value))
        };
        let strip = h_flex()
            .justify_between()
            .text_size(px(13.))
            .text_color(s.muted)
            .rounded(px(9.))
            .bg(s.tint)
            .py(px(9.))
            .px(px(if s.compact { 8. } else { 12. }))
            .child(metric(
                "Down Payment",
                format!("{:.1}%", 100. * inputs.down_payment / inputs.property_value),
            ))
            .child(metric("Loan Amount", money(inputs.loan_amount())));
        s.panel()
            .flex_1()
            .justify_between()
            .child(heading("Loan Information"))
            .child(
                self.property
                    .control(money(inputs.property_value), "", s, window, cx),
            )
            .child(
                self.down
                    .control(money(inputs.down_payment), "", s, window, cx),
            )
            .child(strip)
            .child(
                self.rate
                    .control(format!("{:.3}%", inputs.interest_rate), "", s, window, cx),
            )
            .child(self.term.control(years(inputs.term), "", s, window, cx))
            .child(
                heading("Additional Costs")
                    .border_t_1()
                    .border_color(s.border)
                    .pt(px(16.)),
            )
            .child(
                self.tax
                    .control(money(inputs.property_tax), "annual", s, window, cx),
            )
            .child(
                self.insurance
                    .control(money(inputs.insurance), "annual", s, window, cx),
            )
            .child(
                self.pmi
                    .control(format!("{:.2}%", inputs.pmi_rate), "annual", s, window, cx),
            )
            .child(
                self.hoa
                    .control(money(inputs.hoa), "monthly", s, window, cx),
            )
    }

    fn statistics(&self, payment: &MortgagePayment, s: Style, cx: &mut Context<Self>) -> Div {
        let label = if self.show_schedule {
            "Hide Amortization Schedule"
        } else {
            "Show Amortization Schedule"
        };
        let button = Button::new("schedule")
            .accessibility_label(label)
            .cursor_pointer()
            .w_full()
            .h(px(44.))
            .mt(px(16.))
            .rounded(px(10.))
            .gap(px(12.))
            .font_weight(STRONG)
            .bg(s.accent)
            .text_color(s.on_accent)
            .hover(move |style| style.bg(s.hover))
            .focus_visible(move |style| s.focus(style, s.panel))
            .child(label)
            .child(
                gpui::svg()
                    .size(px(16.))
                    .text_color(s.on_accent)
                    .data(include_bytes!("gui/chevron.svg"))
                    .when(self.show_schedule, |icon| {
                        icon.with_transformation(gpui::Transformation::rotate(gpui::radians(
                            std::f32::consts::PI,
                        )))
                    }),
            )
            .on_click(cx.listener(|this, _, _, cx| {
                this.show_schedule = !this.show_schedule;
                if this.show_schedule {
                    this.scroll.scroll_to_bottom();
                }
                cx.notify();
            }));
        s.panel()
            .child(heading("Loan Statistics").mb(px(10.)))
            .child(row(
                "Loan-to-Value (LTV)",
                format!("{:.1}%", payment.ltv),
                true,
                None,
                s,
            ))
            .child(row(
                "Total Loan Cost",
                money(payment.total_cost),
                true,
                None,
                s,
            ))
            .child(row(
                "Total Interest",
                money(payment.total_interest),
                false,
                None,
                s,
            ))
            .child(button)
    }

    fn schedule(&self, inputs: &MortgageInputs, s: Style, window: &Window, cx: &App) -> Div {
        let count = self.payments.value(cx) as usize;
        let rows = inputs.schedule().take(count).map(|r| {
            table_row([
                r.number.to_string(),
                money(r.payment),
                money(r.principal),
                money(r.interest),
                money(r.balance),
            ])
            .bg(if r.number % 2 == 0 { s.canvas } else { s.panel })
            .hover(move |style| style.bg(s.tint))
        });
        s.panel()
            .gap(px(16.))
            .child(
                h_flex()
                    .justify_between()
                    .child(heading("Amortization Schedule"))
                    .child(div().w(px(288.)).child(self.payments.control(
                        count.to_string(),
                        "",
                        s,
                        window,
                        cx,
                    ))),
            )
            .child(
                v_flex()
                    .rounded(px(9.))
                    .overflow_hidden()
                    .border_1()
                    .border_color(s.border)
                    .child(
                        table_row(
                            ["Payment #", "Payment", "Principal", "Interest", "Balance"]
                                .map(String::from),
                        )
                        .bg(s.tint)
                        .font_weight(STRONG),
                    )
                    .child(
                        v_flex()
                            .id("payments")
                            .track_scroll(&self.schedule_scroll)
                            .max_h(px(320.))
                            .overflow_y_scroll()
                            .children(rows),
                    )
                    .child(s.scrollbar("schedule-scrollbar", &self.schedule_scroll)),
            )
    }
}

fn table_row(cells: [String; 5]) -> Div {
    h_flex()
        .flex_none()
        .h(px(40.))
        .children(cells.into_iter().enumerate().map(|(index, text)| {
            div()
                .flex_1()
                .px(px(14.))
                .when(index > 0, |cell| cell.text_right())
                .child(text)
        }))
}

fn row(
    label: &'static str,
    value: String,
    divider: bool,
    dot: Option<gpui::Rgba>,
    s: Style,
) -> Div {
    h_flex()
        .h(px(37.))
        .gap(px(10.))
        .when(divider, |row| row.border_b_1().border_color(s.border))
        .when_some(dot, |r, color| {
            r.child(div().size(px(10.)).rounded_full().bg(color))
        })
        .child(div().flex_1().text_color(s.muted).child(label))
        .child(div().font_weight(STRONG).child(value))
}

fn payment(payment: &MortgagePayment, s: Style) -> Div {
    let hero = h_flex()
        .justify_between()
        .bg(s.hero)
        .rounded_t(px(17.))
        .text_color(rgb(0xffffff))
        .px(s.padding)
        .py(px(20.))
        .child(
            v_flex()
                .flex_none()
                .gap(px(6.))
                .child(
                    div()
                        .text_size(px(16.))
                        .line_height(px(24.))
                        .font_weight(FontWeight(550.))
                        .child("Total Monthly Payment"),
                )
                .child(
                    div()
                        .text_size(px(44.))
                        .line_height(px(54.))
                        .font_weight(FontWeight::BOLD)
                        .child(money(payment.total_monthly)),
                ),
        )
        .when(!s.compact, |hero| {
            hero.child(
                gpui::svg()
                    .data(include_bytes!("gui/house.svg"))
                    .w(px(136.))
                    .h(px(84.))
                    .min_w(px(0.))
                    .text_color(rgb(0x90E5D1)),
            )
        });
    let labels = [
        "Principal & Interest",
        "Property Tax",
        "Home Insurance",
        "PMI",
        "HOA Fee",
    ];
    let amounts = [
        payment.principal_interest,
        payment.property_tax,
        payment.insurance,
        payment.pmi,
        payment.hoa,
    ];
    let widths = shares(amounts);
    let bar = h_flex()
        .h(px(10.))
        .mt(px(14.))
        .mb(px(10.))
        .rounded_full()
        .when(payment.total_monthly == 0., |bar| bar.bg(s.track))
        .children(
            widths
                .iter()
                .enumerate()
                .filter(|(_, w)| **w > 0.)
                .map(|(index, width)| {
                    div()
                        .h_full()
                        .w(relative(*width))
                        .bg(s.segments[index])
                        .when(widths[..index].iter().all(|w| *w == 0.), |d| {
                            d.rounded_l(px(5.))
                        })
                        .when(widths[index + 1..].iter().all(|w| *w == 0.), |d| {
                            d.rounded_r(px(5.))
                        })
                }),
        );
    let rows = labels.into_iter().enumerate().map(|(index, label)| {
        row(
            label,
            money(amounts[index]),
            index + 1 < labels.len(),
            Some(s.segments[index]),
            s,
        )
    });
    s.card().child(hero).child(
        v_flex()
            .px(s.padding)
            .py(px(20.))
            .child(heading("Monthly Payment Breakdown"))
            .child(bar)
            .children(rows),
    )
}

impl Calculator {
    fn header(&self, dark: bool, s: Style, cx: &mut Context<Self>) -> Div {
        let toggle = Switch::new("dark")
            .checked(dark)
            .accessibility_label("Dark Mode")
            .flex()
            .items_center()
            .gap(px(12.))
            .rounded(px(6.))
            .cursor_pointer()
            .focus_visible(move |style| s.focus(style, s.canvas))
            .child("Dark Mode")
            .child(
                h_flex()
                    .w(px(42.))
                    .h(px(24.))
                    .rounded_full()
                    .p(px(3.))
                    .bg(if dark { s.accent } else { s.muted })
                    .when(dark, |pill| pill.justify_end())
                    .child(div().size(px(18.)).rounded_full().bg(s.on_accent)),
            )
            .on_change(|dark, _, window, cx| {
                Theme::change(
                    if dark {
                        ThemeMode::Dark
                    } else {
                        ThemeMode::Light
                    },
                    Some(window),
                    cx,
                );
            });
        let title = h_flex()
            .id("header-drag")
            .flex_1()
            .h_full()
            .when(cfg!(target_os = "macos"), |title| {
                title
                    .pl(px(78.))
                    .on_mouse_down(
                        MouseButton::Left,
                        cx.listener(|this, event: &MouseDownEvent, window, _| {
                            if event.click_count >= 2 {
                                this.dragging_header = false;
                                window.titlebar_double_click();
                            } else {
                                this.dragging_header = !window.default_prevented();
                            }
                        }),
                    )
                    .on_mouse_down_out(cx.listener(|this, _, _, _| {
                        this.dragging_header = false;
                    }))
                    .on_mouse_up(
                        MouseButton::Left,
                        cx.listener(|this, _, _, _| {
                            this.dragging_header = false;
                        }),
                    )
                    .on_mouse_move(cx.listener(|this, event: &MouseMoveEvent, window, cx| {
                        if event.pressed_button != Some(MouseButton::Left) {
                            this.dragging_header = false;
                            return;
                        }
                        if this.dragging_header {
                            this.dragging_header = false;
                            cx.stop_active_drag(window);
                            window.start_window_move();
                        }
                    }))
            })
            .text_size(px(23.))
            .font_weight(FontWeight::BOLD)
            .child("Mortgage Calculator");
        h_flex()
            .w_full()
            .max_w(px(1200.))
            .px(s.gutter)
            .h(px(72.))
            .flex_none()
            .child(title)
            .child(toggle)
    }
}

impl Render for Calculator {
    fn render(&mut self, window: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let dark = cx.theme().is_dark();
        let s = Style::new(dark, window.viewport_size().width <= px(950.));
        let inputs = self.inputs(cx);
        let result = inputs.calculate();
        let columns = h_flex()
            .items_stretch()
            .gap(px(20.))
            .flex_none()
            .child(
                v_flex()
                    .flex_1()
                    .child(self.controls(&inputs, s, window, cx)),
            )
            .child(
                v_flex()
                    .flex_1()
                    .gap(px(20.))
                    .child(payment(&result, s))
                    .child(self.statistics(&result, s, cx)),
            );
        let body = v_flex()
            .w_full()
            .max_w(px(1200.))
            .flex_none()
            .px(s.gutter)
            .pb(px(24.))
            .gap(px(20.))
            .child(columns)
            .when(self.show_schedule, |body| {
                body.child(self.schedule(&inputs, s, window, cx))
            });
        v_flex()
            .size_full()
            .items_center()
            .bg(s.canvas)
            .text_color(s.ink)
            .font_family(cx.theme().font_family.clone())
            .font_features(FontFeatures(vec![("tnum".into(), 1)].into()))
            .text_size(px(15.))
            .line_height(px(22.))
            .font_weight(FontWeight::MEDIUM)
            .child(self.header(dark, s, cx))
            .child(
                v_flex()
                    .id("body")
                    .track_scroll(&self.scroll)
                    .overflow_y_scroll()
                    .w_full()
                    .flex_1()
                    .items_center()
                    .child(body),
            )
            .child(s.scrollbar("page-scrollbar", &self.scroll))
    }
}
