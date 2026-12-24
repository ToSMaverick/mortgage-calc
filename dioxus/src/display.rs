pub fn usd(amount: f64) -> String {
    if amount.abs() < 0.005 {
        return "$0.00".into();
    }

    let mut value = format!("{:.2}", amount.abs());
    let mut end = value.len() - 3; // Exclude the decimal point and cents.
    while end > 3 {
        end -= 3;
        value.insert(end, ',');
    }
    let sign = if amount < 0.0 { "-" } else { "" };
    format!("{sign}${value}")
}

#[test]
fn usd_groups_dollars_and_rounds_to_cents() {
    assert_eq!(usd(1712.686), "$1,712.69");
    assert_eq!(usd(999_999.999), "$1,000,000.00");
    assert_eq!(usd(0.0), "$0.00");
}

#[test]
fn zero_interest_does_not_display_negative_zero() {
    // A $31,000 loan over five years leaves a tiny floating-point residual.
    assert_eq!(usd(31_000.0 / 60.0 * 60.0 - 31_000.0), "$0.00");
}
