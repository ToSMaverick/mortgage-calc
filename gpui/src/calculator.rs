use crate::models::{AmortizationEntry, MortgageInputs, MortgagePayment};

impl MortgageInputs {
    pub fn loan_amount(&self) -> f64 {
        self.property_value - self.down_payment
    }

    pub fn schedule(&self) -> impl Iterator<Item = AmortizationEntry> {
        let payment = self.calculate().principal_interest;
        let mut balance = self.loan_amount();
        let months = self.term * 12;
        (1..=months).map(move |number| {
            let interest = balance * self.interest_rate / 1200.;
            let principal = if number == months {
                balance
            } else {
                payment - interest
            };
            balance -= principal;
            AmortizationEntry {
                number,
                payment: principal + interest,
                principal,
                interest,
                balance,
            }
        })
    }

    pub fn calculate(&self) -> MortgagePayment {
        let amount = self.loan_amount();
        let ltv = amount / self.property_value * 100.;
        let rate = self.interest_rate / 1200.;
        let months = f64::from(self.term) * 12.;
        let principal_interest = if rate == 0. {
            amount / months
        } else {
            // Stable form of P*r / (1 - (1+r)^(-n)) for small rates.
            amount * rate / -(-months * rate.ln_1p()).exp_m1()
        };
        let property_tax = self.property_tax / 12.;
        let insurance = self.insurance / 12.;
        let pmi = if ltv > 80. {
            amount * self.pmi_rate / 1200.
        } else {
            0.
        };
        let total_cost = if rate == 0. {
            amount
        } else {
            principal_interest * months
        };
        MortgagePayment {
            ltv,
            principal_interest,
            property_tax,
            insurance,
            pmi,
            hoa: self.hoa,
            total_monthly: principal_interest + property_tax + insurance + pmi + self.hoa,
            total_cost,
            total_interest: total_cost - amount,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn example() -> MortgageInputs {
        MortgageInputs {
            property_value: 300_000.,
            down_payment: 60_000.,
            interest_rate: 5.5,
            term: 30,
            property_tax: 3000.,
            insurance: 1200.,
            pmi_rate: 0.5,
            hoa: 0.,
        }
    }

    #[test]
    fn twenty_percent_down_excludes_pmi_and_escrow_from_loan_cost() {
        let payment = example().calculate();
        assert_eq!(payment.ltv, 80.);
        assert_eq!(payment.pmi, 0.);
        assert!((payment.principal_interest - 1362.69).abs() < 0.005);
        assert!((payment.total_monthly - 1712.69).abs() < 0.005);
        assert!((payment.total_cost - 490569.70).abs() < 0.01);
    }

    #[test]
    fn zero_interest_with_high_ltv_includes_pmi_and_hoa() {
        let payment = MortgageInputs {
            interest_rate: 0.,
            down_payment: 30000.,
            hoa: 80.,
            ..example()
        }
        .calculate();
        assert_eq!(payment.pmi, 112.5);
        assert_eq!(payment.total_monthly, 1292.5);
        assert_eq!(payment.total_interest, 0.);
    }

    #[test]
    fn zero_interest_stays_exact_when_monthly_principal_repeats() {
        let payment = MortgageInputs {
            property_value: 40000.,
            down_payment: 9000.,
            interest_rate: 0.,
            term: 5,
            ..example()
        }
        .calculate();
        assert_eq!(payment.total_interest, 0.);
        assert_eq!(payment.total_cost, 31000.);
    }

    #[test]
    fn schedule_splits_first_payment_and_pays_off_at_term() {
        let inputs = example();
        let rows: Vec<_> = inputs.schedule().collect();
        assert_eq!(rows.len(), 360);
        assert_eq!(rows[0].number, 1);
        assert_eq!(rows[0].interest, 1100.);
        assert!((rows[0].principal - 262.69).abs() < 0.005);
        assert_eq!(rows[359].balance, 0.);
    }
}
