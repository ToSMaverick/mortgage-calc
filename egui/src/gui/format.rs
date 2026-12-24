pub fn segments(amounts: [f64; 5]) -> Vec<(usize, std::ops::Range<f32>)> {
    let total: f64 = amounts.iter().sum();
    let mut paid = 0.;
    let mut spans = Vec::new();
    for (index, amount) in amounts.into_iter().enumerate() {
        if amount > 0. {
            let start = paid / total;
            paid += amount;
            spans.push((index, start as f32..(paid / total) as f32));
        }
    }
    spans
}

pub fn usd(amount: f64) -> String {
    let amount = if amount.abs() < 0.005 { 0. } else { amount };
    let mut value = format!("${amount:.2}");
    // Insert separators after rounding, so a carry can add a new group.
    let mut end = value.len() - 3;
    while end > 4 {
        end -= 3;
        value.insert(end, ',');
    }
    value
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn usd_rounds_before_grouping_and_keeps_cents() {
        assert_eq!(usd(0.0), "$0.00");
        assert_eq!(usd(1712.694), "$1,712.69");
        assert_eq!(usd(999_999.999), "$1,000,000.00");
    }

    #[test]
    fn zero_interest_does_not_display_negative_roundoff() {
        assert_eq!(usd(-0.0000001), "$0.00");
    }

    #[test]
    fn breakdown_uses_unrounded_shares_and_skips_empty_segments() {
        assert_eq!(
            segments([0., 0.003, 0., 0.009, 0.]),
            vec![(1, 0.0..0.25), (3, 0.25..1.0)]
        );
        assert!(segments([0.; 5]).is_empty());
    }
}
