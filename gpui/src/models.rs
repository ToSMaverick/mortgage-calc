const MAX_TERM_YEARS: i64 = u32::MAX as i64 / 12;

#[derive(clap::Args)]
pub struct MortgageInputs {
    /// Property Value in dollars
    #[arg(short, long, default_value = "300000")]
    pub property_value: f64,
    /// Down Payment in dollars
    #[arg(short, long, default_value = "60000")]
    pub down_payment: f64,
    /// Annual Interest Rate (%)
    #[arg(short, long, default_value = "5.5")]
    pub interest_rate: f64,
    /// Loan Term in years
    #[arg(short, long, default_value = "30", value_parser = clap::value_parser!(u32).range(1..=MAX_TERM_YEARS))]
    pub term: u32,
    /// Annual Property Tax in dollars
    #[arg(long, default_value = "3000")]
    pub property_tax: f64,
    /// Annual Home Insurance in dollars
    #[arg(long, default_value = "1200")]
    pub insurance: f64,
    /// Annual PMI Rate (%)
    #[arg(long, default_value = "0.5")]
    pub pmi_rate: f64,
    /// Monthly HOA Fee in dollars
    #[arg(long, default_value = "0")]
    pub hoa: f64,
}

pub struct MortgagePayment {
    pub ltv: f64,
    pub principal_interest: f64,
    pub property_tax: f64,
    pub insurance: f64,
    pub pmi: f64,
    pub hoa: f64,
    pub total_monthly: f64,
    pub total_cost: f64,
    pub total_interest: f64,
}

pub struct AmortizationEntry {
    pub number: u32,
    pub payment: f64,
    pub principal: f64,
    pub interest: f64,
    pub balance: f64,
}

impl MortgagePayment {
    pub fn breakdown(&self) -> Vec<(&'static str, f64)> {
        let mut rows = vec![
            ("Principal & Interest", self.principal_interest),
            ("Property Tax", self.property_tax),
            ("Home Insurance", self.insurance),
        ];
        if self.ltv > 80. {
            rows.push(("Private Mortgage Insurance (PMI)", self.pmi));
        }
        if self.hoa > 0. {
            rows.push(("HOA Fee", self.hoa));
        }
        rows
    }
}
