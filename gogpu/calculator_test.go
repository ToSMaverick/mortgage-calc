package main

import (
	"fmt"
	"math"
	"testing"
)

func ExampleCalculatorService_CalculatePayment() {
	var calculator CalculatorService
	payment := calculator.CalculatePayment(MortgageInputs{
		PropertyValue: 300000, DownPayment: 60000, LoanAmount: 240000,
		InterestRate: 6, LoanTermYears: 30, PmiRate: 0.5,
	})
	fmt.Printf("Monthly payment: $%.2f\n", payment.TotalMonthly)
	// Output: Monthly payment: $1438.92
}

func checkMoney(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Round(got*100) != math.Round(want*100) {
		t.Errorf("%s = %.6f, want %.2f", label, got, want)
	}
}

func TestCalculatePrincipalAndInterest(t *testing.T) {
	var calculator CalculatorService
	checkMoney(t, "6% interest", calculator.CalculatePrincipalAndInterest(240000, 6, 30), 1438.92)
	checkMoney(t, "5.5% default reference", calculator.CalculatePrincipalAndInterest(240000, 5.5, 30), 1362.69)
	checkMoney(t, "0% interest", calculator.CalculatePrincipalAndInterest(180000, 0, 15), 1000)
	checkMoney(t, "zero loan", calculator.CalculatePrincipalAndInterest(0, 5.5, 30), 0)
	checkMoney(t, "zero term", calculator.CalculatePrincipalAndInterest(240000, 5.5, 0), 0)
}

func TestCalculatePayment(t *testing.T) {
	var calculator CalculatorService
	for _, tc := range []struct {
		name                      string
		propertyValue, pmi, total float64
	}{
		{"75% LTV", 320000, 0, 1838.92},
		{"80% LTV", 300000, 0, 1838.92},
		{"96% LTV", 250000, 100, 1938.92},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := calculator.CalculatePayment(MortgageInputs{
				PropertyValue: tc.propertyValue, DownPayment: tc.propertyValue - 240000,
				LoanAmount: 240000, InterestRate: 6, LoanTermYears: 30,
				PropertyTaxAnnual: 3000, HomeInsuranceAnnual: 1200, HoaMonthly: 50, PmiRate: 0.5,
			})
			checkMoney(t, "P&I", got.PrincipalInterest, 1438.92)
			checkMoney(t, "Property Tax", got.PropertyTax, 250)
			checkMoney(t, "Home Insurance", got.HomeInsurance, 100)
			checkMoney(t, "HOA Fee", got.Hoa, 50)
			checkMoney(t, "PMI", got.Pmi, tc.pmi)
			checkMoney(t, "Total Monthly Payment", got.TotalMonthly, tc.total)
		})
	}

	t.Run("zero property value does not produce NaN or Inf", func(t *testing.T) {
		got := calculator.CalculatePayment(MortgageInputs{
			PropertyValue: 0, DownPayment: 0, LoanAmount: 0, InterestRate: 0, LoanTermYears: 30,
		})
		if math.IsNaN(got.TotalMonthly) || math.IsInf(got.TotalMonthly, 0) {
			t.Fatalf("unexpected non-finite TotalMonthly: %v", got.TotalMonthly)
		}
		if got.Pmi != 0 {
			t.Errorf("PMI = %v, want 0", got.Pmi)
		}
	})

	t.Run("default design reference loan", func(t *testing.T) {
		got := calculator.CalculatePayment(MortgageInputs{
			PropertyValue: 300000, DownPayment: 60000, LoanAmount: 240000,
			InterestRate: 5.5, LoanTermYears: 30,
			PropertyTaxAnnual: 3000, HomeInsuranceAnnual: 1200, PmiRate: 0.5, HoaMonthly: 0,
		})
		checkMoney(t, "Total Monthly Payment", got.TotalMonthly, 1712.69)
		totalCost := calculator.CalculateTotalCost(got.PrincipalInterest, 30)
		checkMoney(t, "Total Loan Cost", totalCost, 490569.70)
		checkMoney(t, "Total Interest", totalCost-240000, 250569.70)
	})
}

func TestCalculateLtv(t *testing.T) {
	var calculator CalculatorService
	if got := calculator.CalculateLtv(320000, 240000); got != 75 {
		t.Errorf("LTV = %v%%, want 75%%", got)
	}
	if got := calculator.CalculateLtv(0, 240000); got != 0 {
		t.Errorf("LTV with zero property value = %v%%, want 0%%", got)
	}
}

func TestCalculateTotalCost(t *testing.T) {
	var calculator CalculatorService
	checkMoney(t, "Total Loan Cost", calculator.CalculateTotalCost(1250.50, 15), 225090)
}

func TestGenerateAmortizationSchedule(t *testing.T) {
	var calculator CalculatorService
	rows := calculator.GenerateAmortizationSchedule(240000, 6, 30)
	if len(rows) != 360 {
		t.Fatalf("got %d payments, want 360", len(rows))
	}
	checkMoney(t, "first principal", rows[0].PrincipalPayment, 238.92)
	checkMoney(t, "first interest", rows[0].InterestPayment, 1200)
	checkMoney(t, "first balance", rows[0].RemainingBalance, 239761.08)

	balance := 240000.0
	for i, row := range rows {
		if row.PaymentNumber != uint32(i+1) {
			t.Fatalf("payment number = %d, want %d", row.PaymentNumber, i+1)
		}
		checkMoney(t, "payment", row.PaymentAmount, 1438.92)
		checkMoney(t, "principal plus interest", row.PrincipalPayment+row.InterestPayment, row.PaymentAmount)
		balance -= row.PrincipalPayment
		checkMoney(t, "remaining balance", row.RemainingBalance, balance)
	}
	checkMoney(t, "final balance", rows[359].RemainingBalance, 0)
	if math.Signbit(rows[359].RemainingBalance) {
		t.Errorf("final remaining balance must not be negative zero")
	}

	t.Run("zero percent interest normalizes tiny negative residuals", func(t *testing.T) {
		zeroRows := calculator.GenerateAmortizationSchedule(240000, 0, 30)
		if len(zeroRows) != 360 {
			t.Fatalf("got %d payments, want 360", len(zeroRows))
		}
		// Ensure IEEE-754 residuals (such as -2.91e-11 at 0% interest) are normalized
		// to non-negative zero without Signbit set.
		for _, row := range zeroRows {
			if row.InterestPayment != 0 || math.Signbit(row.InterestPayment) {
				t.Fatalf("payment %d interest = %v (signbit=%v), want +0", row.PaymentNumber, row.InterestPayment, math.Signbit(row.InterestPayment))
			}
			if row.RemainingBalance < 0 || math.Signbit(row.RemainingBalance) {
				t.Fatalf("payment %d balance = %v (signbit=%v), want >= +0", row.PaymentNumber, row.RemainingBalance, math.Signbit(row.RemainingBalance))
			}
		}
		final := zeroRows[len(zeroRows)-1]
		if final.RemainingBalance != 0 {
			t.Errorf("final 0%% balance = %v, want 0", final.RemainingBalance)
		}
	})

	t.Run("zero percent non-divisible loan normalizes negative dust", func(t *testing.T) {
		// 100000 / 360 produces repeating binary fractions and a tiny negative
		// residual around -2.91e-11 on the final payment in IEEE-754 float64.
		zeroRows := calculator.GenerateAmortizationSchedule(100000, 0, 30)
		final := zeroRows[len(zeroRows)-1]
		if final.RemainingBalance != 0 || math.Signbit(final.RemainingBalance) {
			t.Errorf("final residual balance = %v (signbit=%v), want +0", final.RemainingBalance, math.Signbit(final.RemainingBalance))
		}
	})

	t.Run("zero term returns empty schedule", func(t *testing.T) {
		if empty := calculator.GenerateAmortizationSchedule(240000, 5.5, 0); len(empty) != 0 {
			t.Errorf("got %d rows, want 0", len(empty))
		}
	})
}
