package main

import (
	"image/color"
	"math"
	"testing"
)

func TestFormatUSD(t *testing.T) {
	tests := []struct {
		name string
		val  float64
		want string
	}{
		{"zero", 0, "$0.00"},
		{"negative zero", math.Copysign(0, -1), "$0.00"},
		{"near-zero negative dust", -0.004, "$0.00"},
		{"near-zero positive dust", 0.004, "$0.00"},
		{"small positive", 50.5, "$50.50"},
		{"default total monthly", 1712.69, "$1,712.69"},
		{"default property value", 300000, "$300,000.00"},
		{"millions", 2000000, "$2,000,000.00"},
		{"negative real amount", -1234.56, "-$1,234.56"},
		{"rounds to whole dollar", 999.999, "$1,000.00"},
		{"hundreds boundary", 999.99, "$999.99"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatUSD(tc.val); got != tc.want {
				t.Errorf("formatUSD(%v) = %q, want %q", tc.val, got, tc.want)
			}
		})
	}
}

func TestFormatPercent(t *testing.T) {
	tests := []struct {
		name     string
		val      float64
		decimals int
		want     string
	}{
		{"interest rate 3 decimals", 5.5, 3, "5.500%"},
		{"pmi rate 2 decimals", 0.5, 2, "0.50%"},
		{"ltv 1 decimal", 80.0, 1, "80.0%"},
		{"negative zero dust", -0.0001, 2, "0.00%"},
		{"zero", 0, 1, "0.0%"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatPercent(tc.val, tc.decimals); got != tc.want {
				t.Errorf("formatPercent(%v, %d) = %q, want %q", tc.val, tc.decimals, got, tc.want)
			}
		})
	}
}

func TestFormatLoanTerm(t *testing.T) {
	if got := formatLoanTerm(1); got != "1 year" {
		t.Errorf("formatLoanTerm(1) = %q, want %q", got, "1 year")
	}
	if got := formatLoanTerm(30); got != "30 years" {
		t.Errorf("formatLoanTerm(30) = %q, want %q", got, "30 years")
	}
	if got := formatLoanTerm(15); got != "15 years" {
		t.Errorf("formatLoanTerm(15) = %q, want %q", got, "15 years")
	}
}

func TestSnapFloat(t *testing.T) {
	tests := []struct {
		name          string
		val, min, max float64
		step, want    float64
	}{
		{"below min clamps", 10000, 50000, 2000000, 5000, 50000},
		{"above max clamps", 2500000, 50000, 2000000, 5000, 2000000},
		{"snaps to 5000", 302600, 50000, 2000000, 5000, 305000},
		{"snaps to 0.125", 5.56, 0, 15, 0.125, 5.5},
		{"snaps to 0.125 up", 5.57, 0, 15, 0.125, 5.625},
		{"snaps to 0.01", 0.504, 0, 2, 0.01, 0.5},
		{"snaps to integer", 29.6, 1, 40, 1, 30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := snapFloat(tc.val, tc.min, tc.max, tc.step)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("snapFloat(%v, %v, %v, %v) = %v, want %v", tc.val, tc.min, tc.max, tc.step, got, tc.want)
			}
		})
	}
}

func TestClampDownPaymentAndPercent(t *testing.T) {
	if got := clampDownPayment(70000, 60000); got != 60000 {
		t.Errorf("clampDownPayment(70000, 60000) = %v, want 60000", got)
	}
	if got := clampDownPayment(-5000, 300000); got != 0 {
		t.Errorf("clampDownPayment(-5000, 300000) = %v, want 0", got)
	}
	if got := clampDownPayment(60000, 300000); got != 60000 {
		t.Errorf("clampDownPayment(60000, 300000) = %v, want 60000", got)
	}
	if got := downPaymentPercent(60000, 300000); math.Abs(got-20.0) > 1e-9 {
		t.Errorf("downPaymentPercent(60000, 300000) = %v, want 20.0", got)
	}
	if got := downPaymentPercent(1000, 0); got != 0 {
		t.Errorf("downPaymentPercent(1000, 0) = %v, want 0", got)
	}
}

func TestBreakdownSegments(t *testing.T) {
	pal := lightPalette()
	payment := MortgagePayment{
		PrincipalInterest: 1362.69,
		PropertyTax:       250,
		HomeInsurance:     100,
		Pmi:               0,
		Hoa:               0,
		TotalMonthly:      1712.69,
	}
	segs := breakdownSegments(payment, pal)
	if len(segs) != 5 {
		t.Fatalf("len(segs) = %d, want 5", len(segs))
	}
	wantLabels := []string{"Principal & Interest", "Property Tax", "Home Insurance", "PMI", "HOA Fee"}
	wantColors := []color.NRGBA{pal.Accent, pal.Blue, pal.Gold, pal.Purple, pal.Rose}
	var fracSum float64
	for i, seg := range segs {
		if seg.Label != wantLabels[i] {
			t.Errorf("seg[%d].Label = %q, want %q", i, seg.Label, wantLabels[i])
		}
		if seg.Color != wantColors[i] {
			t.Errorf("seg[%d].Color = %+v, want %+v", i, seg.Color, wantColors[i])
		}
		fracSum += seg.Fraction
	}
	if math.Abs(fracSum-1.0) > 1e-9 {
		t.Errorf("sum of fractions = %v, want 1.0", fracSum)
	}
	if segs[3].Fraction != 0 || segs[4].Fraction != 0 {
		t.Errorf("zero amounts should have 0 fraction, got PMI=%v HOA=%v", segs[3].Fraction, segs[4].Fraction)
	}

	// All-zero payment
	zeroSegs := breakdownSegments(MortgagePayment{}, pal)
	for i, seg := range zeroSegs {
		if seg.Fraction != 0 {
			t.Errorf("zeroSegs[%d].Fraction = %v, want 0", i, seg.Fraction)
		}
	}
}

func TestVisibleScheduleCount(t *testing.T) {
	if got := visibleScheduleCount(12, 360); got != 12 {
		t.Errorf("got %d, want 12", got)
	}
	if got := visibleScheduleCount(480, 360); got != 360 {
		t.Errorf("got %d, want 360", got)
	}
	if got := visibleScheduleCount(0, 360); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
	if got := visibleScheduleCount(-5, 360); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func relativeLuminance(c color.NRGBA) float64 {
	linearize := func(v uint8) float64 {
		s := float64(v) / 255.0
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(c.R) + 0.7152*linearize(c.G) + 0.0722*linearize(c.B)
}

func contrastRatio(fg, bg color.NRGBA) float64 {
	l1 := relativeLuminance(fg)
	l2 := relativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestPaletteWCAGContrast(t *testing.T) {
	for _, tc := range []struct {
		name string
		pal  Palette
	}{
		{"light", lightPalette()},
		{"dark", darkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			textPairs := []struct {
				label  string
				fg, bg color.NRGBA
			}{
				{"ink on panel", tc.pal.Ink, tc.pal.Panel},
				{"ink on canvas", tc.pal.Ink, tc.pal.Canvas},
				{"muted on panel", tc.pal.Muted, tc.pal.Panel},
				{"muted on canvas", tc.pal.Muted, tc.pal.Canvas},
				{"muted on tint", tc.pal.Muted, tc.pal.Tint},
				{"accent on panel", tc.pal.Accent, tc.pal.Panel},
				{"accent on tint", tc.pal.Accent, tc.pal.Tint},
				{"onAccent on accent", tc.pal.OnAccent, tc.pal.Accent},
				{"onAccent on hover", tc.pal.OnAccent, tc.pal.Hover},
				{"heroText on hero", tc.pal.HeroText, tc.pal.Hero},
			}
			for _, p := range textPairs {
				ratio := contrastRatio(p.fg, p.bg)
				if ratio < 4.5 {
					t.Errorf("%s contrast = %.2f, want >= 4.50", p.label, ratio)
				}
			}
			controlPairs := []struct {
				label  string
				fg, bg color.NRGBA
			}{
				{"accent on panel", tc.pal.Accent, tc.pal.Panel},
				{"track on panel", tc.pal.Track, tc.pal.Panel},
				{"blue on panel", tc.pal.Blue, tc.pal.Panel},
				{"gold on panel", tc.pal.Gold, tc.pal.Panel},
				{"purple on panel", tc.pal.Purple, tc.pal.Panel},
				{"rose on panel", tc.pal.Rose, tc.pal.Panel},
			}
			for _, p := range controlPairs {
				ratio := contrastRatio(p.fg, p.bg)
				if ratio < 3.0 {
					t.Errorf("%s control contrast = %.2f, want >= 3.00", p.label, ratio)
				}
			}
		})
	}
}
