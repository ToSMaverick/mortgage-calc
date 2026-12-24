#[test]
fn usd_groups_dollars_and_rounds_to_cents() {
    assert_eq!(usd(1712.686), "$1,712.69");
    assert_eq!(usd(999_999.999), "$1,000,000.00");
    assert_eq!(usd(0.0), "$0.00");
}

pub fn usd(amount: f64) -> String {
    let mut value = format!("${amount:.2}");
    let mut end = value.len() - 3;
    while end > 4 {
        end -= 3;
        value.insert(end, ',');
    }
    value
}
