use crate::models::MortgageInputs;
use gpui::{App, Context, Div, Entity, Window, div, prelude::*, px};
use gpui_component::{
    ActiveTheme, Theme, ThemeMode,
    button::Button,
    h_flex,
    scroll::ScrollableElement,
    slider::{Slider, SliderEvent, SliderState},
    switch::Switch,
    v_flex,
};

struct Field {
    label: &'static str,
    state: Entity<SliderState>,
}

impl Field {
    fn new(
        label: &'static str,
        min: f32,
        max: f32,
        step: f32,
        value: f32,
        cx: &mut Context<Calculator>,
    ) -> Self {
        let state = cx.new(|_| {
            SliderState::new()
                .min(min)
                .max(max)
                .step(step)
                .default_value(value)
        });
        cx.subscribe(&state, |_, _, _: &SliderEvent, cx| cx.notify())
            .detach();
        Self { label, state }
    }

    fn value(&self, cx: &App) -> f64 {
        f64::from(self.state.read(cx).value().start())
    }

    fn limit(&self, max: f32, window: &mut Window, cx: &mut App) {
        self.state.update(cx, |state, cx| {
            state.set_max(max, window, cx);
            if state.value().start() > max {
                state.set_value(max, window, cx);
            }
        });
    }

    fn control(&self, value: String) -> Div {
        v_flex()
            .gap_2()
            .child(pair(self.label, value))
            .child(Slider::new(&self.state).accessibility_label(self.label))
    }
}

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
}

impl Calculator {
    pub fn new(window: &Window, cx: &mut Context<Self>) -> Self {
        let property = Field::new("Property Value", 10000., 2000000., 5000., 300000., cx);
        let term = Field::new("Loan Term", 1., 40., 1., 30., cx);
        cx.subscribe_in(&property.state, window, |this, _, event, window, cx| {
            if let SliderEvent::Change(value) = event {
                this.down.limit(value.start(), window, cx);
            }
        })
        .detach();
        cx.subscribe_in(&term.state, window, |this, _, event, window, cx| {
            if let SliderEvent::Change(value) = event {
                this.payments.limit(value.start() * 12., window, cx);
            }
        })
        .detach();
        Self {
            property,
            term,
            down: Field::new("Down Payment", 0., 300000., 1000., 60000., cx),
            rate: Field::new("Interest Rate", 0., 20., 0.05, 5.5, cx),
            tax: Field::new("Property Tax (annual)", 0., 30000., 100., 3000., cx),
            insurance: Field::new("Home Insurance (annual)", 0., 12000., 50., 1200., cx),
            pmi: Field::new("PMI Rate", 0., 3., 0.05, 0.5, cx),
            hoa: Field::new("HOA Fee (monthly)", 0., 2000., 5., 0., cx),
            payments: Field::new("Payments shown", 1., 360., 1., 12., cx),
            show_schedule: false,
        }
    }

    fn inputs(&self, cx: &App) -> MortgageInputs {
        MortgageInputs {
            property_value: self.property.value(cx),
            down_payment: self.down.value(cx),
            interest_rate: (self.rate.value(cx) * 100.).round() / 100.,
            term: self.term.value(cx) as u32,
            property_tax: self.tax.value(cx),
            insurance: self.insurance.value(cx),
            pmi_rate: (self.pmi.value(cx) * 100.).round() / 100.,
            hoa: self.hoa.value(cx),
        }
    }

    fn schedule(&self, inputs: &MortgageInputs, cx: &App) -> Div {
        let count = self.payments.value(cx) as usize;
        let rows = inputs.schedule().take(count).map(|row| {
            table_row([
                row.number.to_string(),
                money(row.payment),
                money(row.principal),
                money(row.interest),
                money(row.balance),
            ])
        });
        v_flex()
            .gap_2()
            .child(self.payments.control(count.to_string()))
            .child(
                table_row(["#", "Payment", "Principal", "Interest", "Balance"].map(String::from))
                    .bg(cx.theme().muted),
            )
            .child(v_flex().h(px(230.)).children(rows).overflow_y_scrollbar())
    }
}

fn table_row(cells: [String; 5]) -> Div {
    h_flex()
        .py_1()
        .pr_4()
        .text_sm()
        .child(div().w(px(42.)).pl_2().child(cells[0].clone()))
        .children(
            cells
                .into_iter()
                .skip(1)
                .map(|cell| div().flex_1().text_right().child(cell)),
        )
}

fn pair(label: &'static str, value: String) -> Div {
    h_flex().justify_between().child(label).child(value)
}

fn money(amount: f64) -> String {
    format!("${amount:.2}")
}

impl Render for Calculator {
    fn render(&mut self, _: &mut Window, cx: &mut Context<Self>) -> impl IntoElement {
        let inputs = self.inputs(cx);
        let result = inputs.calculate();
        let theme = cx.theme();
        let header = h_flex()
            .justify_between()
            .child(div().text_xl().child("Mortgage Calculator"))
            .child(
                Switch::new("dark")
                    .label("Dark mode")
                    .checked(theme.is_dark())
                    .on_change(|dark, window, cx| {
                        let mode = if *dark {
                            ThemeMode::Dark
                        } else {
                            ThemeMode::Light
                        };
                        Theme::change(mode, Some(window), cx);
                    }),
            );
        let panel = || {
            v_flex()
                .rounded_lg()
                .border_1()
                .border_color(theme.border)
                .bg(theme.background)
                .p_5()
        };
        let controls = panel()
            .w(px(350.))
            .gap_5()
            .child(
                self.property
                    .control(format!("${:.0}", inputs.property_value)),
            )
            .child(self.down.control(format!(
                "${:.0} ({:.1}%)",
                inputs.down_payment,
                100. - result.ltv
            )))
            .child(self.rate.control(format!("{:.2}%", inputs.interest_rate)))
            .child(self.term.control(format!("{} years", inputs.term)))
            .child(self.tax.control(format!("${:.0}", inputs.property_tax)))
            .child(self.insurance.control(format!("${:.0}", inputs.insurance)))
            .child(self.pmi.control(format!("{:.2}%", inputs.pmi_rate)))
            .child(self.hoa.control(format!("${:.0}", inputs.hoa)))
            .child(pair("Loan Amount", money(inputs.loan_amount())));
        let summary = panel()
            .flex_1()
            .gap_2()
            .child(div().text_lg().child("Monthly Payment Breakdown"))
            .child(
                pair("Total Monthly Payment", money(result.total_monthly))
                    .text_xl()
                    .p_3()
                    .rounded_md()
                    .bg(theme.primary)
                    .text_color(theme.primary_foreground),
            )
            .children(
                result
                    .breakdown()
                    .into_iter()
                    .map(|(label, value)| pair(label, money(value))),
            )
            .child(
                div()
                    .mt_2()
                    .pt_3()
                    .border_t_1()
                    .border_color(theme.border)
                    .text_lg()
                    .child("Loan Statistics"),
            )
            .child(pair("Loan-to-Value (LTV)", format!("{:.1}%", result.ltv)))
            .child(pair("Total Loan Cost", money(result.total_cost)))
            .child(pair("Total Interest", money(result.total_interest)))
            .child(
                h_flex()
                    .mt_2()
                    .justify_between()
                    .child("Amortization Schedule")
                    .child(
                        Button::new("schedule")
                            .label(if self.show_schedule { "Hide" } else { "Show" })
                            .on_click(cx.listener(|this, _, _, cx| {
                                this.show_schedule = !this.show_schedule;
                                cx.notify();
                            })),
                    ),
            )
            .when(self.show_schedule, |panel| {
                panel.child(self.schedule(&inputs, cx))
            });
        v_flex()
            .size_full()
            .p_5()
            .gap_4()
            .bg(theme.muted)
            .text_color(theme.foreground)
            .child(header)
            .child(
                h_flex()
                    .items_start()
                    .gap_4()
                    .child(controls)
                    .child(summary),
            )
            .overflow_y_scrollbar()
    }
}
