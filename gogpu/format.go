package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/gogpu/ui/widget"
)

const (
	defaultPropertyValue = 300000.0
	defaultDownPayment   = 60000.0
	defaultInterestRate  = 5.5
	defaultLoanTermYears = uint32(30)
	defaultPropertyTax   = 3000.0
	defaultHomeInsurance = 1200.0
	defaultPmiRate       = 0.5
	defaultHoaMonthly    = 0.0
	defaultNumPayments   = 12

	minPropertyValue = 50000.0
	maxPropertyValue = 2000000.0
	stepPropertyVal  = 5000.0

	stepDownPayment = 1000.0

	maxInterestRate  = 15.0
	stepInterestRate = 0.125

	minLoanTerm = 1.0
	maxLoanTerm = 40.0

	maxPropertyTax  = 20000.0
	stepPropertyTax = 100.0

	maxHomeInsurance  = 5000.0
	stepHomeInsurance = 50.0

	maxPmiRate  = 2.0
	stepPmiRate = 0.01

	maxHoaMonthly  = 1000.0
	stepHoaMonthly = 10.0

	minNumPayments = 1
	maxNumPayments = 480
)

type breakdownItem struct {
	Label    string
	Amount   float64
	Color    widget.Color
	Fraction float64
}

type mortgageState struct {
	propertyValue float64
	downPayment   float64
	loanAmount    float64
	interestRate  float64
	loanTermYears uint32
	propertyTax   float64
	homeInsurance float64
	pmiRate       float64
	hoaMonthly    float64

	showAmortization bool
	numPayments      int

	payment       MortgagePayment
	ltv           float64
	totalCost     float64
	totalInterest float64
	schedule      []AmortizationEntry

	calculator CalculatorService
}

func newMortgageState() *mortgageState {
	st := &mortgageState{
		propertyValue: defaultPropertyValue,
		downPayment:   defaultDownPayment,
		interestRate:  defaultInterestRate,
		loanTermYears: defaultLoanTermYears,
		propertyTax:   defaultPropertyTax,
		homeInsurance: defaultHomeInsurance,
		pmiRate:       defaultPmiRate,
		hoaMonthly:    defaultHoaMonthly,
		numPayments:   defaultNumPayments,
	}
	st.recalculate()
	return st
}

func (st *mortgageState) recalculate() {
	st.downPayment = clampDownPayment(st.downPayment, st.propertyValue)
	st.loanAmount = normalizeCurrencyZero(st.propertyValue - st.downPayment)

	inputs := MortgageInputs{
		PropertyValue:       st.propertyValue,
		DownPayment:         st.downPayment,
		LoanAmount:          st.loanAmount,
		InterestRate:        st.interestRate,
		LoanTermYears:       st.loanTermYears,
		PropertyTaxAnnual:   st.propertyTax,
		HomeInsuranceAnnual: st.homeInsurance,
		PmiRate:             st.pmiRate,
		HoaMonthly:          st.hoaMonthly,
	}
	st.payment = st.calculator.CalculatePayment(inputs)
	st.ltv = st.calculator.CalculateLtv(st.propertyValue, st.loanAmount)
	st.totalCost = st.calculator.CalculateTotalCost(st.payment.PrincipalInterest, st.loanTermYears)
	st.totalInterest = normalizeCurrencyZero(st.totalCost - st.loanAmount)
	st.schedule = st.calculator.GenerateAmortizationSchedule(st.loanAmount, st.interestRate, st.loanTermYears)
}

func normalizeCurrencyZero(val float64) float64 {
	if math.IsNaN(val) || math.IsInf(val, 0) || math.Abs(val) < 0.005 || math.Signbit(val) && val == 0 {
		return 0
	}
	return val
}

// formatUSD formats a monetary value as USD with comma grouping and two decimal
// places, normalizing near-zero negative dust and -0.0 to "$0.00".
func formatUSD(val float64) string {
	val = normalizeCurrencyZero(val)
	cents := int64(math.Round(val * 100))
	if cents == 0 {
		return "$0.00"
	}
	negative := cents < 0
	if negative {
		cents = -cents
	}
	dollars := cents / 100
	frac := cents % 100
	intStr := formatWithCommas(dollars)
	if negative {
		return fmt.Sprintf("-$%s.%02d", intStr, frac)
	}
	return fmt.Sprintf("$%s.%02d", intStr, frac)
}

func formatWithCommas(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) + (len(s)-1)/3)
	lead := len(s) % 3
	if lead > 0 {
		b.WriteString(s[:lead])
		if len(s) > lead {
			b.WriteByte(',')
		}
	}
	for i := lead; i < len(s); i += 3 {
		if i > lead {
			b.WriteByte(',')
		}
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

// formatPercent formats a percentage with the specified decimal precision,
// normalizing near-zero negative values and -0.0 to positive zero.
func formatPercent(val float64, decimals int) string {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		val = 0
	}
	scale := math.Pow(10, float64(decimals))
	rounded := math.Round(val*scale) / scale
	if rounded == 0 || (math.Signbit(rounded) && math.Abs(rounded) == 0) {
		rounded = 0
	}
	return fmt.Sprintf("%.*f%%", decimals, rounded)
}

func formatLoanTerm(years uint32) string {
	if years == 1 {
		return "1 year"
	}
	return fmt.Sprintf("%d years", years)
}

func clampDownPayment(downPayment, propertyValue float64) float64 {
	if downPayment < 0 {
		return 0
	}
	if downPayment > propertyValue {
		return propertyValue
	}
	return downPayment
}

func downPaymentPercent(downPayment, propertyValue float64) float64 {
	if propertyValue <= 0 {
		return 0
	}
	return (downPayment / propertyValue) * 100.0
}

func breakdownSegments(payment MortgagePayment, pal Palette) []breakdownItem {
	items := []breakdownItem{
		{Label: "Principal & Interest", Amount: payment.PrincipalInterest, Color: pal.Accent},
		{Label: "Property Tax", Amount: payment.PropertyTax, Color: pal.Blue},
		{Label: "Home Insurance", Amount: payment.HomeInsurance, Color: pal.Gold},
		{Label: "PMI", Amount: payment.Pmi, Color: pal.Purple},
		{Label: "HOA Fee", Amount: payment.Hoa, Color: pal.Rose},
	}
	var sum float64
	for _, it := range items {
		if it.Amount > 0 {
			sum += it.Amount
		}
	}
	if sum <= 0 {
		return items
	}
	for i := range items {
		if items[i].Amount > 0 {
			items[i].Fraction = items[i].Amount / sum
		}
	}
	return items
}

func visibleScheduleCount(requested, total int) int {
	if requested <= 0 || total <= 0 {
		return 0
	}
	if requested > total {
		return total
	}
	return requested
}
