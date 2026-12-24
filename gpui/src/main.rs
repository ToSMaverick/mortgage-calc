mod calculator;
mod cli;
mod gui;
mod models;

use gpui::{App, AppContext, Bounds, TaskExt, WindowBounds, WindowOptions, px, size};
use gpui_component::{Root, Theme};

fn main() {
    if cli::run_cli() {
        return;
    }
    gpui_platform::application().run(|cx: &mut App| {
        gpui_component::init(cx);
        cx.set_quit_mode(gpui::QuitMode::LastWindowClosed);
        let bounds = Bounds::centered(None, size(px(1080.), px(780.)), cx);
        cx.open_window(
            WindowOptions {
                window_bounds: Some(WindowBounds::Windowed(bounds)),
                window_min_size: Some(size(px(820.), px(600.))),
                #[cfg(target_os = "macos")]
                titlebar: Some(gpui::TitlebarOptions {
                    appears_transparent: true,
                    traffic_light_position: Some(gpui::point(px(12.), px(19.))),
                    ..Default::default()
                }),
                #[cfg(target_os = "macos")]
                app_owns_titlebar_drag: true,
                ..Default::default()
            },
            |window, cx| {
                window.set_window_title("Mortgage Calculator");
                Theme::sync_system_appearance(Some(window), cx);
                let view = cx.new(|cx| gui::Calculator::new(window, cx));
                cx.activate(true);
                cx.new(|cx| Root::new(view, window, cx))
            },
        )
        .detach_and_log_err(cx);
    });
}
