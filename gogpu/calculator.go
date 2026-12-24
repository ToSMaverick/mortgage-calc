package main

import "math"

// CalculatorService computes mortgage payments, statistics, and amortization schedules.
type CalculatorService struct{}

func normalizeResidualZero(val float64) float64 {
	if math.Abs(val) < 1e-9 || val == 0 {
		return 0
	}
	return val
}

// CalculatePayment returns the monthly payment breakdown for the given inputs.
func (s *CalculatorService) CalculatePayment(inputs MortgageInputs) MortgagePayment {
	principalInterest := s.CalculatePrincipalAndInterest(
		inputs.LoanAmount,
		inputs.InterestRate,
		inputs.LoanTermYears,
	)

	propertyTax := inputs.PropertyTaxAnnual / 12.0
	homeInsurance := inputs.HomeInsuranceAnnual / 12.0

	pmi := 0.0
	if inputs.PropertyValue > 0 {
		ltvRatio := inputs.LoanAmount / inputs.PropertyValue
		if ltvRatio > 0.8 {
			pmi = (inputs.LoanAmount * inputs.PmiRate / 100.0) / 12.0
		}
	}

	totalMonthly := principalInterest + propertyTax + homeInsurance + pmi + inputs.HoaMonthly

	return MortgagePayment{
		PrincipalInterest: principalInterest,
		PropertyTax:       propertyTax,
		HomeInsurance:     homeInsurance,
		Pmi:               pmi,
		Hoa:               inputs.HoaMonthly,
		TotalMonthly:      totalMonthly,
	}
}

// CalculatePrincipalAndInterest returns the fixed monthly P&I payment.
func (s *CalculatorService) CalculatePrincipalAndInterest(loanAmount float64, interestRate float64, termYears uint32) float64 {
	if termYears == 0 || loanAmount <= 0 {
		return 0
	}
	n := float64(termYears * 12)
	r := interestRate / 100.0 / 12.0

	if r == 0.0 {
		return loanAmount / n
	}

	factor := math.Pow(1.0+r, n)
	return loanAmount * ((r * factor) / (factor - 1.0))
}

// GenerateAmortizationSchedule produces the month-by-month repayment table.
func (s *CalculatorService) GenerateAmortizationSchedule(loanAmount float64, interestRate float64, termYears uint32) []AmortizationEntry {
	totalPayments := termYears * 12
	if totalPayments == 0 {
		return nil
	}
	schedule := make([]AmortizationEntry, 0, totalPayments)
	monthlyRate := interestRate / 100.0 / 12.0
	monthlyPayment := s.CalculatePrincipalAndInterest(loanAmount, interestRate, termYears)

	remainingBalance := loanAmount

	for i := uint32(1); i <= totalPayments; i++ {
		interestPayment := normalizeResidualZero(remainingBalance * monthlyRate)
		principalPayment := normalizeResidualZero(monthlyPayment - interestPayment)
		remainingBalance -= principalPayment

		balance := remainingBalance
		if balance < 0.01 {
			balance = 0
		}
		balance = normalizeResidualZero(balance)

		schedule = append(schedule, AmortizationEntry{
			PaymentNumber:    i,
			PaymentAmount:    normalizeResidualZero(monthlyPayment),
			PrincipalPayment: principalPayment,
			InterestPayment:  interestPayment,
			RemainingBalance: balance,
		})
	}

	return schedule
}

// CalculateLtv returns Loan-to-Value as a percentage.
func (s *CalculatorService) CalculateLtv(propertyValue float64, loanAmount float64) float64 {
	if propertyValue <= 0 {
		return 0
	}
	return (loanAmount / propertyValue) * 100.0
}

// CalculateTotalCost returns total P&I paid over the Loan Term.
func (s *CalculatorService) CalculateTotalCost(monthlyPayment float64, termYears uint32) float64 {
	return monthlyPayment * float64(termYears*12)
}
