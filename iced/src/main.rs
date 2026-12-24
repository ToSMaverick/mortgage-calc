mod calculator;
mod cli;
mod gui;
mod models;

use clap::Parser;
use cli::Cli;
use gui::MortgageCalculatorApp;
use iced::{Sandbox, Settings};

fn main() -> iced::Result {
    // Parse command line arguments
    let args = Cli::parse();

    // If CLI mode is active and a command was provided, run CLI mode
    if cli::run_cli(&args) {
        return Ok(());
    }

    // Otherwise, launch the GUI
    MortgageCalculatorApp::run(Settings::default())
}
