use gpui::{
    BoxShadow, Div, FontWeight, ParentElement, Pixels, Rgba, ScrollHandle, Styled, px, rgb, rgba,
};
use gpui_base::{Scrollbar, ScrollbarMode};
use gpui_component::v_flex;

pub const STRONG: FontWeight = FontWeight(650.);

#[derive(Clone, Copy)]
pub struct Style {
    pub compact: bool,
    pub canvas: Rgba,
    pub panel: Rgba,
    pub ink: Rgba,
    pub muted: Rgba,
    pub border: Rgba,
    pub tint: Rgba,
    pub accent: Rgba,
    pub hover: Rgba,
    pub on_accent: Rgba,
    pub track: Rgba,
    pub hero: Rgba,
    pub segments: [Rgba; 5],
    pub padding: Pixels,
    pub gutter: Pixels,
}

impl Style {
    pub fn new(dark: bool, compact: bool) -> Self {
        let color = |light, dark_color| rgb(if dark { dark_color } else { light });
        let accent = color(0x006D62, 0x62E0C6);
        Self {
            compact,
            canvas: color(0xF2F6F8, 0x0F1821),
            panel: color(0xFFFFFF, 0x192631),
            ink: color(0x162C38, 0xF0F6FA),
            muted: color(0x506471, 0xB6C7D2),
            border: color(0xDBE4E9, 0x334551),
            tint: color(0xE6F4F1, 0x213E42),
            accent,
            hover: color(0x00564F, 0x91EFDA),
            on_accent: color(0xFFFFFF, 0x092E2C),
            track: color(0x84939F, 0x728798),
            hero: color(0x074E4B, 0x105955),
            segments: [
                accent,
                color(0x396AC5, 0x86AFFF),
                color(0xAE670C, 0xF3B85E),
                color(0x8453B6, 0xC89AFA),
                color(0xBC4863, 0xFA91AA),
            ],
            padding: px(if compact { 16. } else { 24. }),
            gutter: px(if compact { 16. } else { 28. }),
        }
    }

    pub fn scrollbar(self, id: &'static str, handle: &ScrollHandle) -> Scrollbar {
        Scrollbar::vertical(handle)
            .id(id)
            .mode(ScrollbarMode::Always)
            .styles(|styles| {
                styles
                    .track(|track| {
                        track
                            .width(px(10.))
                            .bg(self.border.into())
                            .border_color(self.border.into())
                    })
                    .thumb(|thumb| {
                        thumb
                            .width(px(6.))
                            .inset(px(2.))
                            .radius(px(3.))
                            .bg(self.muted)
                    })
                    .thumb_hover(|thumb| thumb.bg(self.hover))
                    .thumb_active(|thumb| thumb.bg(self.accent))
            })
    }

    pub fn card(self) -> Div {
        v_flex()
            .flex_none()
            .rounded(px(18.))
            .border_1()
            .border_color(self.border)
            .bg(self.panel)
            .shadow(vec![
                BoxShadow::new(px(0.), px(3.), rgba(0x081E3208).into()).blur_radius(px(8.)),
            ])
    }

    pub fn panel(self) -> Div {
        self.card().px(self.padding).py(px(20.))
    }

    pub fn focus<T: Styled>(self, style: T, surface: Rgba) -> T {
        style.shadow(vec![
            BoxShadow::new(px(0.), px(0.), self.accent.into()).spread_radius(px(6.)),
            BoxShadow::new(px(0.), px(0.), surface.into()).spread_radius(px(3.)),
        ])
    }
}

pub fn heading(label: &'static str) -> Div {
    gpui::div()
        .text_size(px(18.))
        .line_height(px(24.))
        .font_weight(STRONG)
        .child(label)
}
