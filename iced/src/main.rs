mod calculator;
mod cli;
mod gui;
mod models;

use clap::Parser;
use cli::Cli;
use gui::MortgageCalculatorApp;

fn main() -> iced::Result {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return Ok(());
    }

    // Otherwise, launch the GUI
    iced::application(
        MortgageCalculatorApp::new,
        MortgageCalculatorApp::update,
        MortgageCalculatorApp::view,
    )
    .title("Mortgage Calculator")
    .theme(MortgageCalculatorApp::theme)
    .run()
}
