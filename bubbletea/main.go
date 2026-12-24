package main

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	logoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#01BE94")).
			Bold(true).
			MarginBottom(1)

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#74B9FF")).
			Bold(true).
			MarginTop(1).
			MarginBottom(1)

	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#0984E3"))

	docStyle = lipgloss.NewStyle().Margin(1, 2)

	resultBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#01BE94")).
			Padding(1, 2).
			MarginTop(1)

	helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241")).MarginTop(1)
)

type model struct {
	inputs        []textinput.Model
	focusIndex    int
	calculator    CalculatorService
	payment       MortgagePayment
	ltv           float64
	loanAmount    float64
	totalInterest float64
	totalCost     float64
	showAmort     bool
	table         table.Model
}

func initialModel() model {
	m := model{
		inputs: make([]textinput.Model, 8),
	}

	var t textinput.Model
	for i := range m.inputs {
		t = textinput.New()
		styles := t.Styles()
		styles.Focused.Prompt = focusedStyle
		styles.Focused.Text = focusedStyle
		styles.Blurred.Prompt = lipgloss.NewStyle()
		styles.Blurred.Text = lipgloss.NewStyle()
		styles.Cursor.Color = focusedStyle.GetForeground()
		t.SetStyles(styles)
		t.CharLimit = 20

		switch i {
		case 0:
			t.Placeholder = "Property Value"
			t.SetValue("300000")
			t.Focus()
		case 1:
			t.Placeholder = "Down Payment"
			t.SetValue("60000")
		case 2:
			t.Placeholder = "Interest Rate (%)"
			t.SetValue("5.5")
		case 3:
			t.Placeholder = "Loan Term (Years)"
			t.SetValue("30")
		case 4:
			t.Placeholder = "Property Tax ($/yr)"
			t.SetValue("3000")
		case 5:
			t.Placeholder = "Insurance ($/yr)"
			t.SetValue("1200")
		case 6:
			t.Placeholder = "PMI Rate (%)"
			t.SetValue("0.5")
		case 7:
			t.Placeholder = "HOA Fees ($/mo)"
			t.SetValue("0")
		}

		m.inputs[i] = t
	}

	m.updateCalculations()
	m.initTable()

	return m
}

func (m *model) initTable() {
	columns := []table.Column{
		{Title: "Pmt #", Width: 6},
		{Title: "Payment", Width: 12},
		{Title: "Principal", Width: 12},
		{Title: "Interest", Width: 12},
		{Title: "Balance", Width: 15},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	m.table = t
	m.updateTableData()
}

func (m *model) updateCalculations() {
	propVal, propValErr := strconv.ParseFloat(m.inputs[0].Value(), 64)
	downPay, downPayErr := strconv.ParseFloat(m.inputs[1].Value(), 64)
	rate, rateErr := strconv.ParseFloat(m.inputs[2].Value(), 64)
	term, termErr := strconv.ParseUint(m.inputs[3].Value(), 10, 32)
	tax, _ := strconv.ParseFloat(m.inputs[4].Value(), 64)
	ins, _ := strconv.ParseFloat(m.inputs[5].Value(), 64)
	pmi, _ := strconv.ParseFloat(m.inputs[6].Value(), 64)
	hoa, _ := strconv.ParseFloat(m.inputs[7].Value(), 64)

	inputs := MortgageInputs{
		PropertyValue:       propVal,
		DownPayment:         downPay,
		LoanAmount:          propVal - downPay,
		InterestRate:        rate,
		LoanTermYears:       uint32(term),
		PropertyTaxAnnual:   tax,
		HomeInsuranceAnnual: ins,
		PmiRate:             pmi,
		HoaMonthly:          hoa,
	}

	m.loanAmount = inputs.LoanAmount
	m.payment = m.calculator.CalculatePayment(inputs)
	m.ltv = m.calculator.CalculateLtv(propVal, inputs.LoanAmount)
	m.totalCost = m.calculator.CalculateTotalCost(m.payment.PrincipalInterest, inputs.LoanTermYears)

	m.totalInterest = 0
	if propValErr == nil && downPayErr == nil && rateErr == nil && termErr == nil &&
		downPay >= 0 && m.loanAmount > 0 && rate > 0 && term > 0 &&
		m.totalCost > m.loanAmount && !math.IsInf(m.totalCost, 1) {
		m.totalInterest = m.totalCost - m.loanAmount
	}
}

func (m *model) updateTableData() {
	propVal, _ := strconv.ParseFloat(m.inputs[0].Value(), 64)
	downPay, _ := strconv.ParseFloat(m.inputs[1].Value(), 64)
	rate, _ := strconv.ParseFloat(m.inputs[2].Value(), 64)
	term, _ := strconv.ParseUint(m.inputs[3].Value(), 10, 32)

	schedule := m.calculator.GenerateAmortizationSchedule(
		propVal-downPay,
		rate,
		uint32(term),
	)

	rows := make([]table.Row, len(schedule))
	for i, e := range schedule {
		rows[i] = table.Row{
			fmt.Sprintf("%d", e.PaymentNumber),
			fmt.Sprintf("$%.2f", e.PaymentAmount),
			fmt.Sprintf("$%.2f", e.PrincipalPayment),
			fmt.Sprintf("$%.2f", e.InterestPayment),
			fmt.Sprintf("$%.2f", e.RemainingBalance),
		}
	}
	m.table.SetRows(rows)
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "left", "right":
			if m.focusIndex < len(m.inputs) {
				m.handleIncrement(msg.String())
				return m, nil
			}

		case "tab", "shift+tab", "enter", "up", "down":
			s := msg.String()

			if s == "enter" && m.focusIndex == len(m.inputs) {
				m.showAmort = !m.showAmort
				return m, nil
			}

			if s == "up" || s == "shift+tab" {
				m.focusIndex--
			} else {
				m.focusIndex++
			}

			if m.focusIndex > len(m.inputs) {
				m.focusIndex = 0
			} else if m.focusIndex < 0 {
				m.focusIndex = len(m.inputs)
			}

			cmds := make([]tea.Cmd, len(m.inputs))
			for i := 0; i <= len(m.inputs)-1; i++ {
				if i == m.focusIndex {
					cmds[i] = m.inputs[i].Focus()
					continue
				}
				m.inputs[i].Blur()
			}

			return m, tea.Batch(cmds...)

		case "a":
			m.showAmort = !m.showAmort
			return m, nil
		}
	}

	// Handle character input and blinking
	cmd := m.updateInputs(msg)

	// Update table if it's visible
	if m.showAmort {
		var tableCmd tea.Cmd
		m.table, tableCmd = m.table.Update(msg)
		return m, tea.Batch(cmd, tableCmd)
	}

	return m, cmd
}

func (m *model) updateInputs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(m.inputs))

	for i := range m.inputs {
		m.inputs[i], cmds[i] = m.inputs[i].Update(msg)
	}

	m.updateCalculations()
	if m.showAmort {
		m.updateTableData()
	}

	return tea.Batch(cmds...)
}

func (m *model) handleIncrement(key string) {
	idx := m.focusIndex
	if idx >= len(m.inputs) {
		return
	}

	val, _ := strconv.ParseFloat(m.inputs[idx].Value(), 64)
	var delta float64

	switch idx {
	case 0: // Property Value
		delta = 5000
	case 1: // Down Payment
		delta = 1000
	case 2: // Interest Rate
		delta = 0.5
	case 3: // Loan Term
		delta = 1
	case 4: // Property Tax
		delta = 100
	case 5: // Insurance
		delta = 50
	case 6: // PMI Rate
		delta = 0.1
	case 7: // HOA Fees
		delta = 10
	}

	if key == "left" {
		val -= delta
	} else {
		val += delta
	}

	// Bounds checking & logic constraints
	if val < 0 {
		val = 0
	}

	if idx == 0 && val < 50000 { // Min property value
		val = 50000
	}

	// If we changed Property Value, ensure Down Payment doesn't exceed it
	// If we changed Down Payment, ensure it doesn't exceed Property Value
	if idx == 0 || idx == 1 {
		propVal, _ := strconv.ParseFloat(m.inputs[0].Value(), 64)
		if idx == 0 {
			// New property value, check if current down payment is too high
			dpVal, _ := strconv.ParseFloat(m.inputs[1].Value(), 64)
			if dpVal > val {
				m.inputs[1].SetValue(fmt.Sprintf("%.0f", val))
			}
		} else {
			// New down payment, check against property value
			if val > propVal {
				val = propVal
			}
		}
	}

	// Specific formatting for the text inputs
	var newVal string
	if idx == 2 || idx == 6 { // Rates
		newVal = fmt.Sprintf("%.3f", val)
	} else { // Years or currency
		newVal = fmt.Sprintf("%.0f", val)
	}

	m.inputs[idx].SetValue(newVal)
	m.updateCalculations()
	if m.showAmort {
		m.updateTableData()
	}
}

func (m model) View() tea.View {
	var b strings.Builder

	b.WriteString(logoStyle.Render("MORTGAGE CALCULATOR TUI"))
	b.WriteString("\n")

	// Inputs
	inputs := []string{
		"Property Value", "Down Payment", "Interest Rate (%)", "Loan Term (Years)",
		"Property Tax", "Insurance", "PMI Rate (%)", "HOA Fees",
	}

	var inputSection strings.Builder
	inputSection.WriteString(headerStyle.Render("LOAN INFORMATION"))
	inputSection.WriteString("\n")

	for i := 0; i < 4; i++ {
		fmt.Fprintf(&inputSection, "%-20s %s\n", inputs[i], m.inputs[i].View())
	}

	inputSection.WriteString(headerStyle.Render("ADDITIONAL COSTS"))
	inputSection.WriteString("\n")
	for i := 4; i < 8; i++ {
		fmt.Fprintf(&inputSection, "%-20s %s\n", inputs[i], m.inputs[i].View())
	}

	// Results
	var resultSection strings.Builder
	resultSection.WriteString(headerStyle.Render("MONTHLY BREAKDOWN"))
	resultSection.WriteString("\n")

	paymentInfo := fmt.Sprintf(
		"Total Monthly:      %s\n\nPrincipal & Int:    $%.2f\nProperty Tax:       $%.2f\nHome Insurance:     $%.2f\nPMI:                $%.2f\nHOA Fees:           $%.2f",
		lipgloss.NewStyle().Foreground(lipgloss.Color("#01BE94")).Bold(true).Render(fmt.Sprintf("$%.2f", m.payment.TotalMonthly)),
		m.payment.PrincipalInterest,
		m.payment.PropertyTax,
		m.payment.HomeInsurance,
		m.payment.Pmi,
		m.payment.Hoa,
	)
	resultSection.WriteString(resultBoxStyle.Render(paymentInfo))

	resultSection.WriteString("\n")
	resultSection.WriteString(headerStyle.Render("LOAN STATISTICS"))
	resultSection.WriteString("\n")
	fmt.Fprintf(&resultSection, "LTV Ratio:          %.1f%%\n", m.ltv)
	fmt.Fprintf(&resultSection, "Total Loan Cost:    $%.2f\n", m.totalCost)
	fmt.Fprintf(&resultSection, "Total Interest:     $%.2f\n", m.totalInterest)

	// Layout side-by-side or stacked
	ui := lipgloss.JoinHorizontal(lipgloss.Top, inputSection.String(), "    ", resultSection.String())
	b.WriteString(ui)

	if m.showAmort {
		b.WriteString("\n\n")
		b.WriteString(headerStyle.Render("AMORTIZATION SCHEDULE (Scroll with arrows)"))
		b.WriteString("\n")
		b.WriteString(m.table.View())
	}

	b.WriteString(helpStyle.Render("\ntab: next • shift+tab: prev • ←/→: adjust value • a: toggle amortization • q: quit"))

	view := tea.NewView(docStyle.Render(b.String()))
	view.AltScreen = true
	return view
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
