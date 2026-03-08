use serde::{Deserialize, Serialize};

/// Represents all the inputs needed for mortgage calculation
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct MortgageInputs {
    pub property_value: f64,
    pub down_payment: f64,
    pub loan_amount: f64,
    pub interest_rate: f64,
    pub loan_term_years: u32,
    pub property_tax_annual: f64,
    pub home_insurance_annual: f64,
    pub pmi_rate: f64,
    pub hoa_monthly: f64,
}

// Default inputs
impl Default for MortgageInputs {
    fn default() -> Self {
        Self {
            property_value: 300_000.0,
            down_payment: 60_000.0,
            loan_amount: 240_000.0,
            interest_rate: 5.5,
            loan_term_years: 30,
            property_tax_annual: 3_000.0,
            home_insurance_annual: 1_200.0,
            pmi_rate: 0.5,
            hoa_monthly: 0.0,
        }
    }
}

/// Represents the calculated monthly mortgage payment breakdown
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct MortgagePayment {
    pub principal_interest: f64,
    pub property_tax: f64,
    pub home_insurance: f64,
    pub pmi: f64,
    pub hoa: f64,
    pub total_monthly: f64,
}

// defaults set to 0 since will be derived from user input with above defaults
impl Default for MortgagePayment {
    fn default() -> Self {
        Self {
            principal_interest: 0.0,
            property_tax: 0.0,
            home_insurance: 0.0,
            pmi: 0.0,
            hoa: 0.0,
            total_monthly: 0.0,
        }
    }
}

/// Amortization schedule entry for a single payment
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
pub struct AmortizationEntry {
    pub payment_number: u32,
    pub payment_amount: f64,
    pub principal_payment: f64,
    pub interest_payment: f64,
    pub remaining_balance: f64,
}
