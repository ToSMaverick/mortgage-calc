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
        ..Default::default()
    };

    run_native(
        "Mortgage Calculator",
        native_options,
        Box::new(|_cc| Ok(Box::new(MortgageCalculatorApp::default()))),
    )
}
