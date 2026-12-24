use super::{
    Calculator,
    style::{STRONG, Style},
};
use gpui::{
    App, BoxShadow, Context, Div, Entity, FocusHandle, Window, div, prelude::*, px, relative, rgba,
};
use gpui_base::{Slider, SliderIndicator, SliderThumb, SliderTrack};
use gpui_component::{
    h_flex,
    slider::{SliderEvent, SliderState},
    v_flex,
};

pub(super) struct Field {
    focus: FocusHandle,
    label: &'static str,
    pub(super) state: Entity<SliderState>,
}

impl Field {
    pub(super) fn new(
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
        Self {
            label,
            state,
            focus: cx.focus_handle().tab_stop(true),
        }
    }

    pub(super) fn value(&self, cx: &App) -> f64 {
        f64::from(self.state.read(cx).value().start())
    }

    pub(super) fn limit(&self, max: f32, window: &mut Window, cx: &mut App) {
        self.state.update(cx, |state, cx| {
            state.set_max(max, window, cx);
            if state.value().start() > max {
                state.set_value(max, window, cx);
            }
        });
    }

    pub(super) fn control(
        &self,
        value: String,
        unit: &'static str,
        s: Style,
        window: &Window,
        cx: &App,
    ) -> Div {
        let fraction = self.state.read(cx).percentage().end;
        let thumb = SliderThumb::new(&self.state)
            .absolute()
            .left(relative(fraction))
            .ml(px(-8.5))
            .top(px(-6.))
            .size(px(17.))
            .rounded_full()
            .bg(s.panel)
            .border_4()
            .border_color(s.accent)
            .hover(move |style| style.border_color(s.hover))
            .shadow(vec![
                BoxShadow::new(px(0.), px(1.), rgba(0x081E3233).into()).blur_radius(px(3.)),
            ])
            .when(
                self.focus.is_focused(window) && window.last_input_was_keyboard(),
                |thumb| s.focus(thumb, s.panel),
            );
        let track = SliderIndicator::new(&self.state)
            .relative()
            .w_full()
            .h(px(5.))
            .child(
                div()
                    .absolute()
                    .left(px(-8.5))
                    .right(relative(1. - fraction))
                    .h_full()
                    .rounded_l(px(3.))
                    .bg(s.accent),
            )
            .child(thumb);
        let slider = Slider::new(&self.state)
            .track_focus(&self.focus)
            .accessibility_label(self.label)
            .w_full()
            .h(px(24.))
            .cursor_pointer()
            .child(
                SliderTrack::new(&self.state)
                    .flex()
                    .items_center()
                    .size_full()
                    .child(
                        div()
                            .w_full()
                            .h(px(5.))
                            .rounded_full()
                            .bg(s.track)
                            .px(px(8.5))
                            .child(track),
                    ),
            );
        v_flex()
            .flex_none()
            .child(
                h_flex()
                    .h(px(22.))
                    .justify_between()
                    .child(
                        h_flex()
                            .gap(px(4.))
                            .child(self.label)
                            .child(div().text_size(px(13.)).text_color(s.muted).child(unit)),
                    )
                    .child(div().font_weight(STRONG).text_color(s.accent).child(value)),
            )
            .child(slider)
    }
}
