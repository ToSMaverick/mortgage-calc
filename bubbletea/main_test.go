package main

import (
	"math"
	"regexp"
	"strings"
	"testing"
)

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

func TestViewTotalInterest(t *testing.T) {
	for _, tt := range []struct {
		name  string
		field int
		value string
		want  string
	}{
		{"defaults", -1, "", "$250569.70"},
		{"15 years", 3, "15", "$112980.05"},
		{"zero rate", 2, "0", "$0.00"},
		{"zero loan", 1, "300000", "$0.00"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := initialModel()
			if tt.field >= 0 {
				m.inputs[tt.field].SetValue(tt.value)
				m.updateCalculations()
			}
			_, stats, found := strings.Cut(m.View().Content, "Total Interest:")
			if !found {
				t.Fatal("missing Total Interest")
			}
			fields := strings.Fields(stats)
			if len(fields) == 0 || fields[0] != tt.want {
				t.Errorf("Total Interest = %q, want %s", strings.SplitN(stats, "\n", 2)[0], tt.want)
			}
		})
	}
}

var invalidInputCases = []struct {
	name  string
	field int
	value string
}{
	{"empty term", 3, ""},
	{"invalid term", 3, "abc"},
	{"zero term", 3, "0"},
	{"negative term", 3, "-1"},
	{"months overflow", 3, "357913942"},
	{"empty property value", 0, ""},
	{"zero property value", 0, "0"},
	{"negative property value", 0, "-1"},
	{"infinite property value", 0, "+Inf"},
	{"excess down payment", 1, "310000"},
	{"empty down payment", 1, ""},
	{"invalid down payment", 1, "abc"},
	{"negative down payment", 1, "-1"},
	{"invalid rate", 2, "NaN"},
	{"positive infinite rate", 2, "+Inf"},
	{"negative infinite rate", 2, "-Inf"},
	{"negative zero rate", 2, "-0"},
	{"negative rate", 2, "-1"},
	{"negative zero HOA", 7, "-0"},
	{"invalid HOA", 7, "-Inf"},
	{"payment overflow", 2, "1e100"},
	{"cost overflow", 0, "1e308"},
}

func TestViewInvalidInputs(t *testing.T) {
	for _, tt := range invalidInputCases {
		t.Run(tt.name, func(t *testing.T) {
			m := initialModel()
			m.inputs[tt.field].SetValue(tt.value)
			m.updateCalculations()
			checkMetrics(t, m.View().Content, "$0.00", "$0.00", "$0.00", "0.0%", "$0.00")
		})
	}
}

func checkMetrics(t *testing.T, view, principal, monthly, cost, ltv, interest string) {
	t.Helper()
	view = ansiEscape.ReplaceAllString(view, "")
	for label, want := range map[string]string{
		"Principal & Int:": principal,
		"Total Monthly:":   monthly,
		"Total Loan Cost:": cost,
		"LTV Ratio:":       ltv,
		"Total Interest:":  interest,
	} {
		_, rest, found := strings.Cut(view, label)
		line, _, _ := strings.Cut(rest, "\n")
		fields := strings.Fields(line)
		if !found || len(fields) == 0 || fields[0] != want {
			t.Errorf("%s got %q, want %s", label, line, want)
		}
	}
}

func TestViewRecoversAfterInvalidTerm(t *testing.T) {
	m := initialModel()
	m.inputs[3].SetValue("")
	m.updateCalculations()
	m.inputs[3].SetValue("30")
	m.updateCalculations()
	checkMetrics(t, m.View().Content, "$1362.69", "$1712.69", "$490569.70", "80.0%", "$250569.70")
}

func TestViewAmortizationScheduleInvalidInputs(t *testing.T) {
	t.Run("open schedule after positive infinite rate", func(t *testing.T) {
		m := initialModel()
		m.inputs[2].SetValue("+Inf")
		m = press(m, 'a')
		view := ansiEscape.ReplaceAllString(m.View().Content, "")
		if !strings.Contains(view, "AMORTIZATION SCHEDULE") {
			t.Fatalf("expected Amortization Schedule header, got:\n%s", view)
		}
		for _, forbidden := range []string{"NaN", "Inf", "$-0.00", "-0.00"} {
			if strings.Contains(view, forbidden) {
				t.Errorf("schedule view contains %q:\n%s", forbidden, view)
			}
		}
		if got := len(m.table.Rows()); got != 0 {
			t.Errorf("table rows = %d, want 0", got)
		}

		// Recover by returning to inputs, restoring the valid rate, and reopening the schedule.
		m = press(m, 'a')
		m.inputs[2].SetValue("5.5")
		m.updateCalculations()
		m = press(m, 'a')
		recovered := ansiEscape.ReplaceAllString(m.View().Content, "")
		for _, want := range []string{"$1362.69", "$262.69", "$1100.00", "$239737.31"} {
			if !strings.Contains(recovered, want) {
				t.Errorf("recovered schedule view missing %q:\n%s", want, recovered)
			}
		}
		if got := len(m.table.Rows()); got != 360 {
			t.Errorf("recovered table rows = %d, want 360", got)
		}
	})

	for _, tt := range invalidInputCases {
		t.Run(tt.name, func(t *testing.T) {
			m := press(initialModel(), 'a')
			if got := len(m.table.Rows()); got != 360 {
				t.Fatalf("initial table rows = %d, want 360", got)
			}
			original := m.inputs[tt.field].Value()
			m.inputs[tt.field].SetValue(tt.value)
			m.updateCalculations()
			m.updateTableData()
			view := ansiEscape.ReplaceAllString(m.View().Content, "")
			for _, forbidden := range []string{"NaN", "Inf", "$-0.00", "-0.00", "$1362.69"} {
				if strings.Contains(view, forbidden) {
					t.Errorf("schedule view contains %q:\n%s", forbidden, view)
				}
			}
			if got := len(m.table.Rows()); got != 0 {
				t.Errorf("table rows = %d, want 0", got)
			}

			// Recover once the valid input returns.
			m.inputs[tt.field].SetValue(original)
			m.updateCalculations()
			m.updateTableData()
			recovered := ansiEscape.ReplaceAllString(m.View().Content, "")
			for _, want := range []string{"$1362.69", "$262.69", "$1100.00", "$239737.31"} {
				if !strings.Contains(recovered, want) {
					t.Errorf("recovered schedule view missing %q:\n%s", want, recovered)
				}
			}
			if got := len(m.table.Rows()); got != 360 {
				t.Errorf("recovered table rows = %d, want 360", got)
			}
		})
	}
}

func TestScheduleNegativeZero(t *testing.T) {
	for _, rate := range []string{"0", "500", "1000"} {
		for _, width := range []int{80, 49} {
			m := initialModel()
			m.width = width
			m.inputs[2].SetValue(rate)
			m.updateCalculations()
			if strings.Contains(m.panels(), "-0.00") {
				t.Errorf("%s%% at width %d: negative zero in panels", rate, width)
			}
			m = press(m, 'a')
			rows := m.table.Rows()
			if len(rows) != 360 {
				t.Fatalf("%s%% at width %d: got %d rows", rate, width, len(rows))
			}
			for _, row := range rows {
				if strings.Contains(strings.Join(row, " "), "-0.00") {
					t.Errorf("%s%% at width %d: %v", rate, width, row)
					break
				}
			}
			want := "$0.00"
			if width == 49 {
				want = "0.00"
			}
			if got := rows[359][4]; rate == "0" && got != want {
				t.Errorf("final balance = %q, want %q", got, want)
			}
		}
	}
}

func TestPanelsNormalizeSubCentAmounts(t *testing.T) {
	m := initialModel()
	m.payment.PrincipalInterest = -4.44e-12
	m.payment.TotalMonthly = -0.004
	m.totalCost = math.Copysign(0, -1)
	m.totalInterest = -0.005
	checkMetrics(t, m.panels(), "$0.00", "$0.00", "$0.00", "80.0%", "$-0.01")
}

func TestFormatUSDNegativeZero(t *testing.T) {
	for _, val := range []float64{-4.44e-12, -0.004, math.Copysign(0, -1)} {
		if got := formatUSD(val, true); got != "0.00" {
			t.Errorf("narrow amount for %g = %q, want 0.00", val, got)
		}
		if got := formatUSD(val, false); got != "$0.00" {
			t.Errorf("standard amount for %g = %q, want $0.00", val, got)
		}
	}
}
