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
    .window(iced::window::Settings {
        size: iced::Size::new(1080., 780.),
        min_size: Some(iced::Size::new(820., 600.)),
        ..Default::default()
    })
    .subscription(MortgageCalculatorApp::subscription)
    .run()
}
