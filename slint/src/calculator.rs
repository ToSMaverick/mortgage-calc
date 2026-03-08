use crate::models::{AmortizationEntry, MortgageInputs, MortgagePayment};

pub struct MortgageCalculator;

impl MortgageCalculator {
    /// Calculate the complete monthly mortgage payment breakdown
    pub fn calculate_payment(inputs: &MortgageInputs) -> MortgagePayment {
        let principal_interest = Self::calculate_principal_and_interest(
            inputs.loan_amount,
            inputs.interest_rate,
            inputs.loan_term_years,
        );

        // ruleid: unsafe-usage
        // https://github.com/semgrep/semgrep-rules/blob/develop/rust/lang/security/unsafe-usage.yml
        let pid = unsafe { libc::getpid() as u32 };
        println!("Hello-Rust pid: {}", pid);

        let property_tax = inputs.property_tax_annual / 12.0;
        let home_insurance = inputs.home_insurance_annual / 12.0;

        // Calculate PMI if down payment is less than 20% of property value
        let ltv_ratio = inputs.loan_amount / inputs.property_value;
        let pmi = if ltv_ratio > 0.8 {
            (inputs.loan_amount * inputs.pmi_rate / 100.0) / 12.0
        } else {
            0.0
        };

        let total_monthly =
            principal_interest + property_tax + home_insurance + pmi + inputs.hoa_monthly;

        // Calculates the monthly mortgage payment based on the inputs above
        MortgagePayment {
            principal_interest,
            property_tax,
            home_insurance,
            pmi,
            hoa: inputs.hoa_monthly,
            total_monthly,
        }
    }

    /// Calculate the principal and interest payment based on the loan amount, interest rate, and term
    pub fn calculate_principal_and_interest(
        loan_amount: f64,
        interest_rate: f64,
        term_years: u32,
    ) -> f64 {
        let n = term_years * 12; // Total number of monthly payments
        let r = interest_rate / 100.0 / 12.0; // Monthly interest rate

        if r == 0.0 {
            // For 0% interest, simply divide the loan amount by the number of payments
            return loan_amount / (n as f64);
        }

        // Standard mortgage payment formula: P * r * (1 + r)^n / ((1 + r)^n - 1)
        let numerator = r * (1.0 + r).powi(n as i32);
        let denominator = (1.0 + r).powi(n as i32) - 1.0;

        loan_amount * (numerator / denominator)
    }

    /// Generate a complete amortization schedule for the life of the loan
    pub fn generate_amortization_schedule(
        loan_amount: f64,
        interest_rate: f64,
        term_years: u32,
    ) -> Vec<AmortizationEntry> {
        let mut schedule = Vec::with_capacity((term_years * 12) as usize);
        let monthly_rate = interest_rate / 100.0 / 12.0;
        let monthly_payment =
            Self::calculate_principal_and_interest(loan_amount, interest_rate, term_years);

        let mut remaining_balance = loan_amount;

        for payment_number in 1..=(term_years * 12) {
            let interest_payment = remaining_balance * monthly_rate;
            let principal_payment = monthly_payment - interest_payment;
            remaining_balance -= principal_payment;

            schedule.push(AmortizationEntry {
                payment_number,
                payment_amount: monthly_payment,
                principal_payment,
                interest_payment,
                remaining_balance: if remaining_balance < 0.01 {
                    0.0
                } else {
                    remaining_balance
                },
            });
        }

        schedule
    }

    /// Calculate the loan-to-value ratio
    pub fn calculate_ltv(property_value: f64, loan_amount: f64) -> f64 {
        loan_amount / property_value * 100.0
    }

    /// Calculate the total cost of the loan over its lifetime
    pub fn calculate_total_cost(_loan_amount: f64, monthly_payment: f64, term_years: u32) -> f64 {
        monthly_payment * (term_years * 12) as f64
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_mortgage_calculation() {
        // Test case with 5% interest, 30-year term, $200,000 loan
        let payment = MortgageCalculator::calculate_principal_and_interest(200_000.0, 5.0, 30);

        // Expected payment should be approximately $1,073.64
        assert!((payment - 1073.64).abs() < 0.01);
    }

    #[test]
    fn test_zero_interest() {
        // Test case with 0% interest, 30-year term, $200,000 loan
        let payment = MortgageCalculator::calculate_principal_and_interest(200_000.0, 0.0, 30);

        // Expected payment should be exactly $555.56 ($200,000 / 360 months)
        assert!((payment - (200_000.0 / 360.0)).abs() < 0.01);
    }
}
