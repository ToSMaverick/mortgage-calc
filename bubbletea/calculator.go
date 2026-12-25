package main

import "math"

type CalculatorService struct{}

func (s *CalculatorService) CalculatePayment(inputs MortgageInputs) MortgagePayment {
	principalInterest := s.CalculatePrincipalAndInterest(
		inputs.LoanAmount,
		inputs.InterestRate,
		inputs.LoanTermYears,
	)

	propertyTax := inputs.PropertyTaxAnnual / 12.0
	homeInsurance := inputs.HomeInsuranceAnnual / 12.0

	// Calculate PMI if down payment is less than 20% of property value
	ltvRatio := inputs.LoanAmount / inputs.PropertyValue
	pmi := 0.0
	if ltvRatio > 0.8 {
		pmi = (inputs.LoanAmount * inputs.PmiRate / 100.0) / 12.0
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

func (s *CalculatorService) CalculatePrincipalAndInterest(loanAmount float64, interestRate float64, termYears uint32) float64 {
	n := float64(termYears * 12)
	r := interestRate / 100.0 / 12.0

	if r == 0.0 {
		return loanAmount / n
	}

	numerator := r * math.Pow(1.0+r, n)
	denominator := math.Pow(1.0+r, n) - 1.0

	return loanAmount * (numerator / denominator)
}

func normalizeResidualZero(val float64) float64 {
	if math.Abs(val) < 1e-9 || val == 0 {
		return 0
	}
	return val
}

func (s *CalculatorService) GenerateAmortizationSchedule(loanAmount float64, interestRate float64, termYears uint32) []AmortizationEntry {
	totalPayments := termYears * 12
	schedule := make([]AmortizationEntry, 0, totalPayments)
	monthlyRate := interestRate / 100.0 / 12.0
	monthlyPayment := s.CalculatePrincipalAndInterest(loanAmount, interestRate, termYears)

	remainingBalance := loanAmount

	for i := uint32(1); i <= totalPayments; i++ {
		interestPayment := normalizeResidualZero(remainingBalance * monthlyRate)
		principalPayment := normalizeResidualZero(monthlyPayment - interestPayment)
		remainingBalance -= principalPayment

		entry := AmortizationEntry{
			PaymentNumber:    i,
			PaymentAmount:    normalizeResidualZero(monthlyPayment),
			PrincipalPayment: principalPayment,
			InterestPayment:  interestPayment,
			RemainingBalance: normalizeResidualZero(remainingBalance),
		}
		if remainingBalance < 0.01 {
			entry.RemainingBalance = 0
		}
		schedule = append(schedule, entry)
	}

	return schedule
}

func (s *CalculatorService) CalculateLtv(propertyValue float64, loanAmount float64) float64 {
	return (loanAmount / propertyValue) * 100.0
}

func (s *CalculatorService) CalculateTotalCost(monthlyPayment float64, termYears uint32) float64 {
	return monthlyPayment * float64(termYears*12)
}
