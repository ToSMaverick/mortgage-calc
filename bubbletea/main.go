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
			Bold(true)

	headerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#74B9FF")).
			Bold(true)

	focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#0984E3"))

	panelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#01BE94")).Padding(0, 1)
	helpStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

type model struct {
	width, height int
	inputs        []textinput.Model
	focusIndex    int
	calculator    CalculatorService
	payment       MortgagePayment
	ltv           float64
	totalInterest float64
	totalCost     float64
	showAmort     bool
	compact       bool
	table         table.Model
}

func initialModel() model {
	m := model{
		width: 80, height: 24,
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
	t := table.New()
	s := table.DefaultStyles()
	s.Cell = s.Cell.Padding(0, 0, 0, 1)
	s.Header = s.Header.Padding(0, 0, 0, 1).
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
	m.resizeTable()
}

// Below 50 columns, show the currency once in the schedule heading.
func (m model) narrowSchedule() bool { return m.width < 50 }

func (m *model) resizeTable() {
	const headerLines = 2 // column titles and underline
	width := max(10, m.width-2)
	available := width - 5 // one space before each cell
	columns := []table.Column{{Title: "Pmt #"}, {Title: "Payment"}, {Title: "Principal"}, {Title: "Interest"}, {Title: "Balance"}}
	// Allocate 10%, 21%, 21%, 21%, 27% without losing rounding remainders.
	start := 0
	for i, percent := range []int{10, 31, 52, 73, 100} {
		end := available * percent / 100
		columns[i].Width = end - start
		start = end
	}
	if m.narrowSchedule() {
		columns[0].Title = "#"
		columns[2].Title = "Princ."
		columns[3].Title = "Int."
	}
	m.table.SetColumns(columns)
	m.table.SetWidth(width)
	height := m.height - 2 // schedule title and help
	remaining := height - lipgloss.Height(m.calculatorView())
	m.compact = remaining-headerLines < 6
	if !m.compact {
		height = remaining
	}
	m.table.SetHeight(max(headerLines+1, height))
	if len(m.table.Rows()) > 0 {
		m.table.SetCursor(m.table.Cursor())
	}
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func (m *model) parseValidatedCalculation() (MortgageInputs, MortgagePayment, float64, bool) {
	term, err := strconv.ParseUint(m.inputs[3].Value(), 10, 32)
	if err != nil || term == 0 || term > math.MaxUint32/12 {
		return MortgageInputs{}, MortgagePayment{}, 0, false
	}
	inputs := MortgageInputs{LoanTermYears: uint32(term)}
	for i, field := range []*float64{
		&inputs.PropertyValue, &inputs.DownPayment, &inputs.InterestRate, nil,
		&inputs.PropertyTaxAnnual, &inputs.HomeInsuranceAnnual, &inputs.PmiRate, &inputs.HoaMonthly,
	} {
		if field == nil {
			continue // Loan Term is parsed as whole years above.
		}
		value, err := strconv.ParseFloat(m.inputs[i].Value(), 64)
		if err != nil || math.Signbit(value) || !finite(value) {
			return MortgageInputs{}, MortgagePayment{}, 0, false
		}
		*field = value
	}
	if inputs.PropertyValue == 0 || inputs.DownPayment > inputs.PropertyValue {
		return MortgageInputs{}, MortgagePayment{}, 0, false
	}
	inputs.LoanAmount = inputs.PropertyValue - inputs.DownPayment
	payment := m.calculator.CalculatePayment(inputs)
	cost := m.calculator.CalculateTotalCost(payment.PrincipalInterest, inputs.LoanTermYears)
	if !finite(payment.TotalMonthly) || !finite(cost) {
		return MortgageInputs{}, MortgagePayment{}, 0, false
	}
	return inputs, payment, cost, true
}

func (m *model) updateCalculations() {
	m.payment = MortgagePayment{}
	m.ltv, m.totalCost, m.totalInterest = 0, 0, 0

	inputs, payment, cost, ok := m.parseValidatedCalculation()
	if !ok {
		return
	}
	m.payment = payment
	m.ltv = m.calculator.CalculateLtv(inputs.PropertyValue, inputs.LoanAmount)
	m.totalCost = cost
	if inputs.InterestRate > 0 && m.totalCost > inputs.LoanAmount {
		m.totalInterest = m.totalCost - inputs.LoanAmount
	}
}

func formatUSD(val float64, narrow bool) string {
	if math.Abs(val) < 0.005 || (math.Signbit(val) && val == 0) {
		val = 0
	}
	if narrow {
		return fmt.Sprintf("%.2f", val)
	}
	return fmt.Sprintf("$%.2f", val)
}

func (m *model) updateTableData() {
	inputs, _, _, ok := m.parseValidatedCalculation()
	if !ok {
		m.table.SetRows(nil)
		return
	}

	schedule := m.calculator.GenerateAmortizationSchedule(
		inputs.LoanAmount,
		inputs.InterestRate,
		inputs.LoanTermYears,
	)

	narrow := m.narrowSchedule()
	rows := make([]table.Row, len(schedule))
	for i, e := range schedule {
		if !finite(e.PaymentAmount) || !finite(e.PrincipalPayment) || !finite(e.InterestPayment) || !finite(e.RemainingBalance) {
			m.table.SetRows(nil)
			return
		}
		rows[i] = table.Row{
			fmt.Sprintf("%d", e.PaymentNumber),
			formatUSD(e.PaymentAmount, narrow),
			formatUSD(e.PrincipalPayment, narrow),
			formatUSD(e.InterestPayment, narrow),
			formatUSD(e.RemainingBalance, narrow),
		}
	}
	m.table.SetRows(rows)
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m *model) focusInput(index int) tea.Cmd {
	m.table.Blur()
	m.inputs[m.focusIndex].Blur()
	m.focusIndex = index
	return m.inputs[index].Focus()
}

func (m *model) focusTable() {
	m.inputs[m.focusIndex].Blur()
	m.table.Focus()
}

func (m *model) cycleFocus(backward, includeTable bool) tea.Cmd {
	if includeTable && m.compact {
		return nil
	}
	count := len(m.inputs)
	step := 1
	if backward {
		step = -1
	}
	if m.table.Focused() {
		if backward {
			return m.focusInput(count - 1)
		}
		return m.focusInput(0)
	}
	next := m.focusIndex + step
	if includeTable && (next < 0 || next >= count) {
		m.focusTable()
		return nil
	}
	return m.focusInput((next + count) % count)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		wasNarrow := m.narrowSchedule()
		m.width, m.height = max(1, msg.Width), max(1, msg.Height)
		m.resizeTable()
		if m.showAmort && wasNarrow != m.narrowSchedule() {
			m.updateTableData()
		}
		if m.showAmort && m.compact {
			m.focusTable()
		}
		return m, nil
	case tea.KeyPressMsg:
		key := msg.String()
		switch key {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "a", "esc":
			if key == "esc" && !m.showAmort {
				return m, nil
			}
			m.showAmort = !m.showAmort
			if !m.showAmort {
				cmd := m.focusInput(m.focusIndex)
				return m, cmd
			}
			m.updateTableData()
			if m.compact {
				m.focusTable()
			}
			return m, nil
		case "tab", "shift+tab":
			cmd := m.cycleFocus(key == "shift+tab", m.showAmort)
			return m, cmd
		}
		if !m.table.Focused() {
			switch key {
			case "left", "right":
				m.handleIncrement(key)
				return m, nil
			case "enter", "up", "down":
				cmd := m.cycleFocus(key == "up", false)
				return m, cmd
			}
		}
	}
	if m.table.Focused() {
		if len(m.table.Rows()) == 0 {
			return m, nil
		}
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}
	cmd := m.updateInputs(msg)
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

func (m model) panels() string {
	stacked := m.width < 80
	left, right := m.width-2, m.width-2
	if !stacked {
		left = (m.width - 4) / 2
		right = m.width - 4 - left
	}
	labels := []string{"Property Value", "Down Payment", "Interest Rate (%)", "Loan Term (Years)", "Property Tax", "Insurance", "PMI Rate (%)", "HOA Fees"}
	var inputs []string
	for i, input := range m.inputs {
		switch i {
		case 0:
			inputs = append(inputs, headerStyle.Render("LOAN INFORMATION"))
		case 4:
			inputs = append(inputs, headerStyle.Render("ADDITIONAL COSTS"))
		}
		// Reserve the panel frame, label, prompt and cursor.
		input.SetWidth(max(1, left-26))
		inputs = append(inputs, fmt.Sprintf("%-18s %s", labels[i], input.View()))
	}
	amount := func(label, value string) string {
		return label + strings.Repeat(" ", max(1, right-4-lipgloss.Width(label)-lipgloss.Width(value))) + value
	}
	money := func(label string, value float64) string { return amount(label, formatUSD(value, false)) }
	results := []string{
		headerStyle.Render("MONTHLY BREAKDOWN"),
		logoStyle.Render(money("Total Monthly:", m.payment.TotalMonthly)),
		money("Principal & Int:", m.payment.PrincipalInterest),
		money("Property Tax:", m.payment.PropertyTax),
		money("Home Insurance:", m.payment.HomeInsurance),
		money("PMI:", m.payment.Pmi),
		money("HOA Fees:", m.payment.Hoa),
		headerStyle.Render("LOAN STATISTICS"),
		amount("LTV Ratio:", fmt.Sprintf("%.1f%%", m.ltv)),
		money("Total Loan Cost:", m.totalCost),
		money("Total Interest:", m.totalInterest),
	}
	if stacked {
		return strings.Join(inputs, "\n") + "\n" + strings.Join(results, "\n")
	}
	panel := func(width int, lines []string) string {
		return panelStyle.Width(width).Height(len(results) + 2).Render(lipgloss.NewStyle().MaxWidth(width - 4).Render(strings.Join(lines, "\n")))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, panel(left, inputs), "  ", panel(right, results))
}

func (m model) calculatorView() string {
	title := logoStyle.Render("MORTGAGE CALCULATOR TUI")
	if m.width >= 80 {
		title += "\n"
	}
	return title + "\n" + m.panels()
}

func (m model) View() tea.View {
	body := m.calculatorView()
	if m.showAmort {
		if m.compact {
			body = ""
		} else {
			body += "\n"
		}
		title := "AMORTIZATION SCHEDULE"
		if m.narrowSchedule() {
			title += " ($)"
		}
		header := headerStyle.Render(title)
		if m.table.Focused() {
			header = focusedStyle.Bold(true).Reverse(true).Render("▶ " + title)
		}
		body += header + "\n" + m.table.View()
	}
	help := m.help()
	content := lipgloss.NewStyle().Height(max(1, m.height-1)).MaxHeight(max(1, m.height-1)).Render(body)
	frame := lipgloss.NewStyle().Width(m.width).Padding(0, 1).MaxWidth(m.width).MaxHeight(m.height)
	view := tea.NewView(frame.Render(content + "\n" + helpStyle.Render(help)))
	view.AltScreen = true
	return view
}

func (m model) help() string {
	help := "a schedule • tab/↑/↓ fields • ←/→ adjust • q quit"
	switch {
	case m.showAmort && m.compact:
		help = "a/esc back • ↑/↓ j/k scroll • pgup/pgdn • home/end • q quit"
	case m.table.Focused():
		help = "tab inputs • a hide • ↑/↓ j/k scroll • pgup/pgdn • home/end • q quit"
	case m.showAmort:
		help = "a hide • tab/shift+tab fields & schedule • ↑/↓ fields • ←/→ adjust • q quit"
	}
	if lipgloss.Width(help) > m.width-2 {
		switch {
		case m.showAmort && m.compact:
			help = "a/esc back • ↑/↓ j/k scroll • q quit"
		case m.table.Focused():
			help = "tab inputs • a hide • ↑/↓ scroll • q"
		case m.showAmort:
			help = "a hide • tab focus • ←/→ adjust • q"
		default:
			help = "a schedule • tab fields • ←/→ • q"
		}
	}
	return help
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		log.Fatal(err)
	}
}
