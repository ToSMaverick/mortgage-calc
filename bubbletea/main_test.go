package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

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
		{"negative loan", 1, "310000", "$0.00"},
		{"empty property value", 0, "", "$0.00"},
		{"empty down payment", 1, "", "$0.00"},
		{"invalid down payment", 1, "abc", "$0.00"},
		{"negative down payment", 1, "-1", "$0.00"},
		{"invalid rate", 2, "NaN", "$0.00"},
		{"negative rate", 2, "-1", "$0.00"},
		{"invalid term", 3, "abc", "$0.00"},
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

func TestViewInvalidInputs(t *testing.T) {
	for _, tt := range []struct {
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
		{"invalid down payment", 1, "abc"},
		{"negative rate", 2, "-1"},
		{"empty rate", 2, ""},
		{"invalid tax", 4, "NaN"},
		{"negative insurance", 5, "-1"},
		{"empty PMI rate", 6, ""},
		{"invalid HOA", 7, "-Inf"},
		{"payment overflow", 2, "1e100"},
		{"cost overflow", 0, "1e308"},
	} {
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
	view = ansi.Strip(view)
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

	m.inputs[2].SetValue("0")
	m.updateCalculations()
	checkMetrics(t, m.View().Content, "$666.67", "$1016.67", "$240000.00", "80.0%", "$0.00")
}
