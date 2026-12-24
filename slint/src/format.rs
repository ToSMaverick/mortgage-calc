pub fn percent(value: f64, precision: usize) -> String {
    format!("{value:.precision$}%")
}

pub fn currency(value: f64) -> String {
    grouped(format!("{value:.2}"))
}

pub fn whole_dollars(value: f64) -> String {
    grouped(format!("{value:.0}"))
}

fn grouped(mut amount: String) -> String {
    let digits = amount.find('.').unwrap_or(amount.len());
    for offset in (3..digits).step_by(3) {
        amount.insert(digits - offset, ',');
    }
    format!("${amount}")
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
    fn whole_dollar_inputs_omit_cents() {
        assert_eq!(whole_dollars(300_000.0), "$300,000");
        assert_eq!(whole_dollars(2_000_000.0), "$2,000,000");
    }

    #[test]
    fn percentages_keep_fixed_precision() {
        assert_eq!(percent(5.5, 3), "5.500%");
        assert_eq!(percent(0.5, 2), "0.50%");
        assert_eq!(percent(80.0, 1), "80.0%");
    }
}
