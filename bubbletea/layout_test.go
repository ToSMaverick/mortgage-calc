package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func send(m model, msg tea.Msg) model {
	next, _ := m.Update(msg)
	return next.(model)
}

func TestCalculatorResize(t *testing.T) {
	m := initialModel()
	fallback := m.View().Content
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 170, Height: 90}, {Width: 79, Height: 24}, {Width: 60, Height: 24}} {
		m = send(m, size)
		view := m.View().Content
		if size.Width == 80 && view != fallback {
			t.Error("startup differs from 80×24")
		}
		if lipgloss.Width(view) != size.Width || lipgloss.Height(view) != size.Height || !strings.Contains(view, "$250569.70") {
			t.Fatalf("%v: got %d×%d or missing Total Interest", size, lipgloss.Width(view), lipgloss.Height(view))
		}
		before, _, _ := strings.Cut(view, "MONTHLY BREAKDOWN")
		line := strings.Split(before, "\n")
		if size.Width < 80 {
			if !strings.Contains(before, "HOA Fees") {
				t.Error("results should follow inputs")
			}
		} else if !strings.Contains(line[len(line)-1], "LOAN INFORMATION") || lipgloss.Width(line[len(line)-1]) < size.Width/2 {
			t.Error("expected side-by-side panels across viewport")
		}
	}
}

func press(m model, code rune) model {
	key := tea.KeyPressMsg{Code: code}
	if code >= 32 && code < 127 {
		key.Text = string(code)
	}
	return send(m, key)
}

func TestScheduleResize(t *testing.T) {
	m := press(initialModel(), 'a')
resize:
	for _, size := range []tea.WindowSizeMsg{{Width: 80, Height: 24}, {Width: 80, Height: 25}, {Width: 170, Height: 90}, {Width: 60, Height: 24}} {
		m = send(m, size)
		view := m.View().Content
		if strings.Contains(view, "LOAN INFORMATION") != (size.Height >= 25) {
			t.Fatalf("wrong schedule mode at %v", size)
		}
		lines := strings.Split(view, "\n")
		if len(lines) != size.Height || lipgloss.Width(view) != size.Width || !strings.Contains(lines[len(lines)-2], "$") {
			t.Fatalf("schedule doesn't fill %v", size)
		}
		if size.Width == 170 {
			for _, line := range lines {
				if strings.Contains(line, "Pmt #") {
					for _, label := range []string{"Payment", "Principal", "Interest", "Balance"} {
						before, _, ok := strings.Cut(line, label)
						if !ok || lipgloss.Width(before) < 16 {
							t.Errorf("columns too narrow: %s", line)
						}
						line = strings.TrimPrefix(line, before+label)
					}
					continue resize
				}
			}
			t.Fatal("missing table header")
		}
	}
}

func TestInputCycleAndCompactReturn(t *testing.T) {
	m := initialModel()
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyTab, Mod: tea.ModShift}, {Code: tea.KeyUp}} {
		m = send(m, key)
		if !m.inputs[7].Focused() {
			t.Error("backward wrap missed HOA Fees")
		}
		m = press(m, tea.KeyDown)
		if !m.inputs[0].Focused() {
			t.Error("forward wrap missed Property Value")
		}
	}
	m = press(m, tea.KeyTab)
	for _, back := range []rune{'a', tea.KeyEsc} {
		m = press(m, 'a')
		m = press(m, 'j')
		if !m.table.Focused() || m.inputs[1].Focused() || !strings.Contains(m.View().Content, "a/esc") {
			t.Fatal("compact schedule should take focus and explain return")
		}
		m = press(m, back)
		if !m.inputs[1].Focused() || m.inputs[1].Value() != "60000" || strings.Contains(m.View().Content, "AMORTIZATION SCHEDULE") {
			t.Error("failed to restore Down Payment")
		}
	}
}

func TestSplitNavigation(t *testing.T) {
	m := send(initialModel(), tea.WindowSizeMsg{Width: 170, Height: 90})
	m = press(m, 'a')
	back := tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	if !m.inputs[0].Focused() || !strings.Contains(m.View().Content, "hide") {
		t.Error("expected split input help")
	}
	m = send(m, back)
	if !m.table.Focused() || !strings.Contains(m.View().Content, "▶ AMORTIZATION SCHEDULE") {
		t.Fatal("missing table focus")
	}
	for _, step := range []struct {
		key  rune
		want int
	}{
		{tea.KeyDown, 1}, {'j', 2}, {tea.KeyUp, 1}, {'k', 0}, {tea.KeyPgDown, 71}, {tea.KeyPgUp, 0}, {tea.KeyEnd, 359}, {tea.KeyHome, 0},
	} {
		m = press(m, step.key)
		if m.table.Cursor() != step.want || m.inputs[0].Value() != "300000" {
			t.Errorf("key %d: row %d, want %d", step.key, m.table.Cursor(), step.want)
		}
	}
	m = send(m, back)
	if !m.inputs[7].Focused() {
		t.Error("shift+tab should select HOA Fees")
	}
	m = press(m, tea.KeyTab)
	if !m.table.Focused() {
		t.Error("tab should select table")
	}
	m = press(m, tea.KeyTab)
	if !m.inputs[0].Focused() {
		t.Error("tab should select Property Value")
	}
}

func TestNarrowScheduleKeepsCents(t *testing.T) {
	m := press(initialModel(), 'a')
	m = send(m, tea.WindowSizeMsg{Width: 40, Height: 24})
	view := m.View().Content
	for _, part := range []string{"1362.69", "262.69", "1100.00", "239737.31", "a/esc back", "q quit"} {
		if !strings.Contains(view, part) {
			t.Errorf("missing %q", part)
		}
	}
	m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if !strings.Contains(m.View().Content, "$239737.31") {
		t.Error("expected currency after growing")
	}
}

func TestResizeIntoCompactSchedule(t *testing.T) {
	m := send(initialModel(), tea.WindowSizeMsg{Width: 170, Height: 90})
	m = press(press(m, tea.KeyTab), 'a')
	m = send(m, tea.WindowSizeMsg{Width: 79, Height: 24})
	m = press(press(m, tea.KeyTab), tea.KeyEnd)
	if !m.table.Focused() || !strings.Contains(m.View().Content, "360 ") {
		t.Fatal("compact resize should keep navigation in the schedule")
	}
	m = press(m, tea.KeyEsc)
	if !m.inputs[1].Focused() {
		t.Error("resize lost prior focus")
	}
}

func TestEmptyScheduleNavigation(t *testing.T) {
	m := initialModel()
	for range 3 {
		m = press(m, tea.KeyTab)
	}
	m = press(press(m, tea.KeyBackspace), tea.KeyBackspace)
	m = press(press(m, 'a'), tea.KeyEnd)
	m = press(press(m, tea.KeyEsc), '1')
	m = press(m, 'a')
	if m.table.SelectedRow() == nil {
		t.Error("first payment should be selected after entering a valid term")
	}
}
