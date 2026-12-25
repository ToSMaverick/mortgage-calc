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
		t.Errorf("%s = %.2f, want %.2f", label, got, want)
	}
}

func TestCalculatePrincipalAndInterest(t *testing.T) {
	var calculator CalculatorService
	checkMoney(t, "6% interest", calculator.CalculatePrincipalAndInterest(240000, 6, 30), 1438.92)
	checkMoney(t, "0% interest", calculator.CalculatePrincipalAndInterest(180000, 0, 15), 1000)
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
}

func TestCalculateLtv(t *testing.T) {
	var calculator CalculatorService
	if got := calculator.CalculateLtv(320000, 240000); got != 75 {
		t.Errorf("LTV = %v%%, want 75%%", got)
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
}

func TestScheduleZeroAmounts(t *testing.T) {
	var calculator CalculatorService
	for _, rate := range []float64{0, 500, 1000} {
		t.Run(fmt.Sprintf("%g%%", rate), func(t *testing.T) {
			rows := calculator.GenerateAmortizationSchedule(240000, rate, 30)
			if len(rows) != 360 {
				t.Fatalf("got %d payments, want 360", len(rows))
			}
			for _, row := range rows {
				if math.Signbit(row.PrincipalPayment) || math.Signbit(row.RemainingBalance) {
					t.Fatalf("negative principal or balance at %d: %+v", row.PaymentNumber, row)
				}
				if rate > 0 && row.PrincipalPayment != 0 {
					t.Fatalf("principal at %d = %g, want zero", row.PaymentNumber, row.PrincipalPayment)
				}
			}
			if rate == 0 && rows[359].RemainingBalance != 0 {
				t.Errorf("final balance = %g, want zero", rows[359].RemainingBalance)
			}
		})
	}
}

func TestNormalizeResidualZero(t *testing.T) {
	for _, val := range []float64{-4.44e-12, math.Copysign(0, -1), 4.44e-12} {
		if got := normalizeResidualZero(val); got != 0 || math.Signbit(got) {
			t.Errorf("normalizeResidualZero(%g) = %g, want positive zero", val, got)
		}
	}
	for _, val := range []float64{-0.004, -1e-9, 1e-9} {
		if got := normalizeResidualZero(val); got != val {
			t.Errorf("normalizeResidualZero(%g) = %g, want unchanged", val, got)
		}
	}
}
