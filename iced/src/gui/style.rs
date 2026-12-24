use iced::{
    Color, Theme, border, color,
    theme::Palette,
    widget::{button, container, slider, toggler},
};

#[derive(Clone, Copy)]
pub struct Colors {
    pub canvas: Color,
    pub panel: Color,
    pub ink: Color,
    pub muted: Color,
    pub line: Color,
    pub tint: Color,
    pub accent: Color,
    pub hover: Color,
    pub contrast: Color,
    pub track: Color,
    pub hero: Color,
    pub tax: Color,
    pub insurance: Color,
    pub pmi: Color,
    pub hoa: Color,
}

pub const LIGHT: Colors = Colors {
    canvas: color!(0xf2f6f8),
    panel: Color::WHITE,
    ink: color!(0x162c38),
    muted: color!(0x506471),
    line: color!(0xdbe4e9),
    tint: color!(0xe6f4f1),
    accent: color!(0x006d62),
    hover: color!(0x00564f),
    contrast: Color::WHITE,
    track: color!(0x84939f),
    hero: color!(0x074e4b),
    tax: color!(0x396ac5),
    insurance: color!(0xae670c),
    pmi: color!(0x8453b6),
    hoa: color!(0xbc4863),
};

pub const DARK: Colors = Colors {
    canvas: color!(0x0f1821),
    panel: color!(0x192631),
    ink: color!(0xf0f6fa),
    muted: color!(0xb6c7d2),
    line: color!(0x334551),
    tint: color!(0x213e42),
    accent: color!(0x62e0c6),
    hover: color!(0x91efda),
    contrast: color!(0x092e2c),
    track: color!(0x728798),
    hero: color!(0x105955),
    tax: color!(0x86afff),
    insurance: color!(0xf3b85e),
    pmi: color!(0xc89afa),
    hoa: color!(0xfa91aa),
};

impl Colors {
    pub fn theme(self) -> Theme {
        Theme::custom(
            "Mortgage Calculator",
            Palette {
                background: self.canvas,
                text: self.ink,
                primary: self.accent,
                success: self.accent,
                warning: self.insurance,
                danger: self.hoa,
            },
        )
    }

    pub fn panel(self) -> container::Style {
        container::background(self.panel).border(border::rounded(18).width(1).color(self.line))
    }

    pub fn slider(self, status: slider::Status) -> slider::Style {
        slider::Style {
            rail: slider::Rail {
                backgrounds: (self.accent.into(), self.track.into()),
                width: 5.,
                border: border::rounded(3),
            },
            handle: slider::Handle {
                shape: slider::HandleShape::Circle { radius: 8.5 },
                background: self.panel.into(),
                border_width: 4.,
                border_color: if status == slider::Status::Active {
                    self.accent
                } else {
                    self.hover
                },
            },
        }
    }

    pub fn switch(self, theme: &Theme, status: toggler::Status) -> toggler::Style {
        let background = match status {
            toggler::Status::Hovered { is_toggled: true } => self.hover,
            toggler::Status::Active { is_toggled: true } => self.accent,
            _ => self.muted,
        };
        toggler::Style {
            background: background.into(),
            foreground: self.contrast.into(),
            padding_ratio: 0.125,
            ..toggler::default(theme, status)
        }
    }

    pub fn button(self, status: button::Status) -> button::Style {
        let fill = if status == button::Status::Active {
            self.accent
        } else {
            self.hover
        };
        button::Style {
            background: Some(fill.into()),
            text_color: self.contrast,
            border: border::rounded(10),
            ..Default::default()
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn both_palettes_meet_text_and_control_contrast() {
        for c in [LIGHT, DARK] {
            for surface in [c.panel, c.canvas, c.tint] {
                for text in [c.ink, c.muted, c.accent] {
                    assert!(text.relative_contrast(surface) >= 4.5);
                }
            }
            assert!(Color::WHITE.relative_contrast(c.hero) >= 4.5);
            for fill in [c.accent, c.hover] {
                assert!(c.contrast.relative_contrast(fill) >= 4.5);
            }
            for control in [c.track, c.accent, c.hover, c.tax, c.insurance, c.pmi, c.hoa] {
                assert!(control.relative_contrast(c.panel) >= 3.);
            }
        }
    }
}
