use std::process::Command;

#[test]
fn calculate_prints_only_requested_payments_and_applicable_fees() {
    let output = Command::new(env!("CARGO_BIN_EXE_mortgage-calculator-gpui"))
        .args(["--cli", "calculate", "--amortization", "--payments", "2"])
        .output()
        .unwrap();
    assert!(output.status.success());
    let text = String::from_utf8(output.stdout).unwrap();
    assert!(text.contains("Total Monthly Payment: $1712.69"));
    assert!(!text.contains("PMI"));
    assert!(!text.contains("HOA"));
    let (_, rows) = text.split_once("Balance\n").unwrap();
    assert_eq!(rows.lines().count(), 2);
    assert!(rows.contains("$239737.31"));
}
