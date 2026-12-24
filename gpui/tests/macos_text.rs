fn main() {
    #[cfg(target_os = "macos")]
    {
        let text = gpui_platform::current_platform(true).text_system();
        let font_id = text.font_id(&gpui::font(".SystemUIFont")).unwrap();
        let params = gpui::RenderGlyphParams {
            font_id,
            glyph_id: text.glyph_for_char(font_id, 'M').unwrap(),
            font_size: gpui::px(16.),
            subpixel_variant: Default::default(),
            scale_factor: 2.,
            is_emoji: false,
            subpixel_rendering: false,
            dilation: 0,
        };
        let bounds = text.glyph_raster_bounds(&params).unwrap();
        let (_, pixels) = text.rasterize_glyph(&params, bounds).unwrap();
        assert!(pixels.iter().any(|&pixel| pixel != 0), "empty glyph mask");
    }
}
