pub fn loan_term(years: i32) -> String {
    let unit = if years == 1 { "year" } else { "years" };
    format!("{years} {unit}")
}

pub fn percent(value: f64, precision: usize) -> String {
    format!("{value:.precision$}%")
}

pub fn currency(value: f64) -> String {
    let mut amount = format!("{:.2}", value.abs());
    let sign = if value < 0.0 && amount != "0.00" {
        "-"
    } else {
        ""
    };
    let digits = amount.find('.').unwrap_or(amount.len());
    for offset in (3..digits).step_by(3) {
        amount.insert(digits - offset, ',');
    }
    format!("{sign}${amount}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn currency_groups_dollars_and_preserves_cents() {
        assert_eq!(currency(490_569.7), "$490,569.70");
        assert_eq!(currency(250.0), "$250.00");
        assert_eq!(currency(999.999), "$1,000.00");
        assert_eq!(currency(0.0), "$0.00");
    }

    #[test]
    fn zero_interest_roundoff_does_not_display_negative_zero() {
        let total_interest = (50_000.0 / 84.0) * 84.0 - 50_000.0;
        assert_eq!(currency(total_interest), "$0.00");
    }

    #[test]
    fn loan_term_uses_singular_only_for_one_year() {
        assert_eq!(loan_term(1), "1 year");
        assert_eq!(loan_term(30), "30 years");
    }

    #[test]
    fn input_dollars_include_cents() {
        assert_eq!(currency(300_000.0), "$300,000.00");
        assert_eq!(currency(2_000_000.0), "$2,000,000.00");
    }

    #[test]
    fn percentages_keep_fixed_precision() {
        assert_eq!(percent(5.5, 3), "5.500%");
        assert_eq!(percent(0.5, 2), "0.50%");
        assert_eq!(percent(80.0, 1), "80.0%");
    }
}
