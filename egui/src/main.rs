mod calculator;
mod cli;
mod gui;
mod models;

use clap::Parser;
use cli::Cli;
use eframe::{NativeOptions, run_native};
use gui::MortgageCalculatorApp;

fn main() -> eframe::Result<()> {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return Ok(());
    }

    // Otherwise, launch the GUI
    let native_options = NativeOptions {
        viewport: egui::ViewportBuilder::default()
            .with_fullsize_content_view(true)
            .with_title_shown(false)
            .with_titlebar_shown(false)
            .with_inner_size([1080., 780.])
            .with_min_inner_size([820., 600.]),
        ..Default::default()
    };

    run_native(
        "Mortgage Calculator",
        native_options,
        Box::new(|cc| Ok(Box::new(MortgageCalculatorApp::new(&cc.egui_ctx)))),
    )
}
