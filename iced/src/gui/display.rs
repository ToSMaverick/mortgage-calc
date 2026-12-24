// Iced distributes FillPortion widths using integer weights.
pub fn portions(amounts: [f64; 5]) -> [u16; 5] {
    let total: f64 = amounts.iter().sum();
    amounts.map(|amount| {
        if amount > 0. {
            (amount / total * 10_000.).round().max(1.) as u16
        } else {
            0
        }
    })
}

pub fn usd(amount: f64) -> String {
    let amount = if amount.abs() < 0.005 { 0.0 } else { amount };
    let mut value = format!("${amount:.2}");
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
    fn breakdown_uses_unrounded_amounts_and_skips_zero_segments() {
        assert_eq!(portions([0., 0.001, 0.003, 0., 0.]), [0, 2500, 7500, 0, 0]);
        assert_eq!(portions([0.; 5]), [0; 5]);
    }

    #[test]
    fn usd_groups_after_rounding_to_cents() {
        assert_eq!(usd(1712.69), "$1,712.69");
        assert_eq!(usd(999_999.999), "$1,000,000.00");
        assert_eq!(usd(0.), "$0.00");
        assert_eq!(usd(-1e-11), "$0.00");
    }
}
