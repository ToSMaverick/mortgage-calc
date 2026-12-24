pub fn money(amount: f64) -> String {
    let mut digits = format!("{:.2}", amount.abs());
    let mut index = digits.len() - 3;
    while index > 3 {
        index -= 3;
        digits.insert(index, ',');
    }
    let sign = if amount < 0. && digits != "0.00" {
        "-"
    } else {
        ""
    };
    format!("{sign}${digits}")
}

pub fn years(term: u32) -> String {
    if term == 1 {
        "1 year".into()
    } else {
        format!("{term} years")
    }
}

pub fn shares(amounts: [f64; 5]) -> [f32; 5] {
    let total: f64 = amounts.iter().sum();
    if total == 0. {
        [0.; 5]
    } else {
        amounts.map(|v| (v / total) as f32)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn breakdown_uses_unrounded_amounts_and_handles_an_empty_payment() {
        assert_eq!(shares([0.001, 0.003, 0., 0., 0.]), [0.25, 0.75, 0., 0., 0.]);
        assert_eq!(shares([0.; 5]), [0.; 5]);
    }

    #[test]
    fn loan_term_uses_singular_for_one_year() {
        assert_eq!(years(1), "1 year");
        assert_eq!(years(30), "30 years");
    }

    #[test]
    fn usd_rounds_before_grouping_and_suppresses_negative_zero() {
        assert_eq!(money(999_999.999), "$1,000,000.00");
        assert_eq!(money(1712.694), "$1,712.69");
        assert_eq!(money(-0.00001), "$0.00");
    }
}
