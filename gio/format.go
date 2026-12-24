package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

type breakdownItem struct {
	Label    string
	Amount   float64
	Color    color.NRGBA
	Fraction float64
}

// formatUSD formats a monetary value as USD with comma grouping and two decimal
// places, normalizing near-zero negative dust to "$0.00".
func formatUSD(val float64) string {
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
// normalizing near-zero negative values to positive zero.
func formatPercent(val float64, decimals int) string {
	scale := math.Pow(10, float64(decimals))
	rounded := math.Round(val*scale) / scale
	if rounded == 0 {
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

func snapFloat(val, minVal, maxVal, step float64) float64 {
	if val <= minVal {
		return minVal
	}
	if val >= maxVal {
		return maxVal
	}
	if step <= 0 {
		return val
	}
	snapped := minVal + math.Round((val-minVal)/step)*step
	if snapped < minVal {
		return minVal
	}
	if snapped > maxVal {
		return maxVal
	}
	return snapped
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
