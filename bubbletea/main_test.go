package main

import (
	"strings"
	"testing"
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
