use egui::{Color32, Context, FontData, FontDefinitions, FontFamily, RichText};

pub struct Palette {
    pub canvas: Color32,
    pub panel: Color32,
    pub ink: Color32,
    pub muted: Color32,
    pub border: Color32,
    pub tint: Color32,
    pub accent: Color32,
    pub hover: Color32,
    pub contrast: Color32,
    pub track: Color32,
    pub hero: Color32,
    pub costs: [Color32; 5],
}

impl Palette {
    pub fn new(dark: bool) -> Self {
        let color = |light: u32, night: u32| {
            let [_, r, g, b] = if dark { night } else { light }.to_be_bytes();
            Color32::from_rgb(r, g, b)
        };
        let accent = color(0x006D62, 0x62E0C6);
        Self {
            canvas: color(0xF2F6F8, 0x0F1821),
            panel: color(0xFFFFFF, 0x192631),
            ink: color(0x162C38, 0xF0F6FA),
            muted: color(0x506471, 0xB6C7D2),
            border: color(0xDBE4E9, 0x334551),
            tint: color(0xE6F4F1, 0x213E42),
            accent,
            hover: color(0x00564F, 0x91EFDA),
            contrast: color(0xFFFFFF, 0x092E2C),
            track: color(0x84939F, 0x728798),
            hero: color(0x074E4B, 0x105955),
            costs: [
                accent,
                color(0x396AC5, 0x86AFFF),
                color(0xAE670C, 0xF3B85E),
                color(0x8453B6, 0xC89AFA),
                color(0xBC4863, 0xFA91AA),
            ],
        }
    }
}

pub fn platform_font(ctx: &Context) {
    let mut fonts = FontDefinitions::default();
    // Arial's default digits are tabular. Keep egui's monospace fallback
    // where the native faces are unavailable.
    let bold = FontFamily::Name("bold figures".into());
    fonts
        .families
        .insert(bold.clone(), fonts.families[&FontFamily::Monospace].clone());
    for (name, family, mac, windows) in [
        (
            "system",
            FontFamily::Proportional,
            "SFNS.ttf",
            "SegUIVar.ttf",
        ),
        (
            "figures",
            FontFamily::Monospace,
            "Supplemental/Arial.ttf",
            "arial.ttf",
        ),
        (
            "bold figures",
            bold,
            "Supplemental/Arial Bold.ttf",
            "arialbd.ttf",
        ),
    ] {
        let path = if cfg!(target_os = "macos") {
            format!("/System/Library/Fonts/{mac}")
        } else if cfg!(windows) {
            format!(r"C:\Windows\Fonts\{windows}")
        } else {
            break;
        };
        if let Ok(bytes) = std::fs::read(path) {
            fonts
                .font_data
                .insert(name.into(), FontData::from_owned(bytes).into());
            fonts
                .families
                .get_mut(&family)
                .unwrap()
                .insert(0, name.into());
        }
    }
    ctx.set_fonts(fonts);
}

pub fn text(label: impl Into<String>, size: f32, weight: f32, color: Color32) -> RichText {
    RichText::new(label)
        .size(size)
        .variation(b"wght", weight)
        .color(color)
}

pub fn figure(value: impl Into<String>, size: f32, weight: f32, color: Color32) -> RichText {
    let family = if weight >= 600. {
        FontFamily::Name("bold figures".into())
    } else {
        FontFamily::Monospace
    };
    text(value, size, weight, color)
        .family(family)
        .extra_letter_spacing(size * 0.018)
}

pub fn house(painter: &egui::Painter, top_right: egui::Pos2) {
    let origin = top_right + egui::vec2(-132., 3.);
    let point = |x, y| origin + egui::vec2(x, y);
    let stroke = egui::Stroke::new(1.6, Color32::from_rgb(0x90, 0xE5, 0xD1));
    let line = |points: &[(f32, f32)]| {
        painter.add(egui::Shape::line(
            points.iter().map(|&(x, y)| point(x, y)).collect(),
            stroke,
        ));
    };
    line(&[(0., 68.), (130., 68.)]);
    line(&[
        (15., 34.),
        (51., 0.),
        (85., 0.),
        (114., 34.),
        (88., 34.),
        (51., 0.),
    ]);
    line(&[(22., 68.), (22., 32.), (51., 5.), (80., 32.), (80., 68.)]);
    line(&[(105., 34.), (105., 68.)]);
    line(&[(39., 68.), (39., 43.), (57., 43.), (57., 68.)]);
    painter.circle_stroke(point(51., 26.), 6., stroke);
    for x in [67., 90.] {
        line(&[(x, 43.), (x + 6., 43.), (x + 6., 53.), (x, 53.), (x, 43.)]);
    }
    for x in [10., 118.] {
        painter.add(egui::epaint::EllipseShape::stroke(
            point(x, 48.),
            egui::vec2(7., 12.),
            stroke,
        ));
        line(&[(x, 49.), (x, 68.)]);
    }
}
