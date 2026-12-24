package main

import (
	"fmt"
	"math"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/widget"
)

const (
	windowWidth  = 1080
	windowHeight = 780
	minWinWidth  = 820
	minWinHeight = 600

	shellMaxWidth     float32 = 1200
	headerHeight      float32 = 72
	wideSidePad       float32 = 28
	compactSidePad    float32 = 16
	compactBreakpoint float32 = 950
	bottomPad         float32 = 24
	columnGap         float32 = 20
	scheduleMaxHeight float32 = 360
	scheduleRowHeight float32 = 34
)

type mortgageUI struct {
	state    *mortgageState
	dark     bool
	gogpuApp *gogpu.App
	uiApp    *app.App

	shellWidth        float32
	root              *rootShellWidget
	body              *dashboardBodyWidget
	themeSwitch       *themeSwitchWidget
	scrollView        *scrollview.Widget
	scheduleCard      *panelCardWidget
	scheduleTable     *datatable.Widget
	scheduleBtn       *button.Widget
	propSlider        *capturedSlider
	numPaymentsSlider *capturedSlider

	scrollYSig      state.Signal[float32]
	tableScrollYSig state.Signal[float32]
	rowCountSig     state.Signal[int]
	btnLabelSig     state.Signal[string]
	revealSchedule  bool
}

func newMortgageUI(initialDark bool, gogpuApp *gogpu.App, uiApp *app.App) *mortgageUI {
	ui := &mortgageUI{
		state:           newMortgageState(),
		dark:            initialDark,
		gogpuApp:        gogpuApp,
		uiApp:           uiApp,
		shellWidth:      windowWidth,
		scrollYSig:      state.NewSignal[float32](0),
		tableScrollYSig: state.NewSignal[float32](0),
		rowCountSig:     state.NewSignal(defaultNumPayments),
		btnLabelSig:     state.NewSignal("Show Amortization Schedule"),
	}
	ui.syncRowCount()
	ui.root = ui.buildTree()
	return ui
}

func (ui *mortgageUI) palette() Palette {
	return paletteForMode(ui.dark)
}

func (ui *mortgageUI) isDark() bool {
	return ui.dark
}

func (ui *mortgageUI) showHouse() bool {
	return ui.shellWidth > compactBreakpoint
}

func (ui *mortgageUI) toggleDarkMode() {
	ui.dark = !ui.dark
	if ui.uiApp != nil {
		ui.uiApp.SetTheme(uiThemeForMode(ui.dark))
	}
	ui.invalidate()
}

func scheduleTableHeight(rowCount int) float32 {
	h := scheduleHeader + float32(rowCount)*scheduleRowHeight
	if h > scheduleMaxHeight {
		h = scheduleMaxHeight
	}
	if h < scheduleHeader+scheduleRowHeight {
		h = scheduleHeader + scheduleRowHeight
	}
	return h
}

func clampScrollY(offset, contentH, viewportH float32) float32 {
	maxY := contentH - viewportH
	if maxY < 0 {
		maxY = 0
	}
	if offset < 0 {
		return 0
	}
	if offset > maxY {
		return maxY
	}
	return offset
}

func (ui *mortgageUI) syncRowCount() {
	count := visibleScheduleCount(ui.state.numPayments, len(ui.state.schedule))
	ui.rowCountSig.Set(count)
	tableH := scheduleTableHeight(count)
	clamped := clampScrollY(ui.tableScrollYSig.Get(), float32(count)*scheduleRowHeight, tableH-scheduleHeader)
	if clamped != ui.tableScrollYSig.Get() {
		ui.tableScrollYSig.Set(clamped)
	}
}

func (ui *mortgageUI) onInputsChanged() {
	ui.state.recalculate()
	ui.syncRowCount()
	if ui.scheduleTable != nil {
		ui.scheduleTable.InvalidateData()
	}
	if ui.state.showAmortization && ui.body != nil {
		ui.body.MarkNeedsLayout()
	}
	ui.invalidate()
}

func (ui *mortgageUI) toggleSchedule() {
	ui.state.showAmortization = !ui.state.showAmortization
	if ui.state.showAmortization {
		ui.btnLabelSig.Set("Hide Amortization Schedule")
		ui.syncRowCount()
		if ui.scheduleTable != nil {
			ui.scheduleTable.InvalidateData()
		}
		// Reveal the schedule against the computed maxScrollY after layout.
		ui.revealSchedule = true
	} else {
		ui.btnLabelSig.Set("Show Amortization Schedule")
		ui.revealSchedule = false
		ui.scrollYSig.Set(0)
	}
	if ui.body != nil {
		ui.body.MarkNeedsLayout()
	} else if ui.root != nil {
		ui.root.MarkNeedsLayout()
	}
	ui.invalidate()
}

func (ui *mortgageUI) invalidate() {
	if ui.root != nil {
		ui.root.SetNeedsRedraw(true)
	}
	if ui.gogpuApp != nil {
		ui.gogpuApp.RequestRedraw()
	}
}

func (ui *mortgageUI) buildTree() *rootShellWidget {
	palFn := ui.palette
	sPainter := appSliderPainter{palette: palFn}

	// --- Header (pinned 72px) ---
	title := newTextLabel(
		func() string { return "Mortgage Calculator" },
		23, 30, true,
		func() widget.Color { return ui.palette().Ink },
		widget.TextAlignLeft,
	)
	ui.themeSwitch = newThemeSwitchWidget(palFn, ui.isDark, ui.toggleDarkMode)

	// --- Left panel: Loan Information + Additional Costs ---
	makeSliderBlock := func(label, unit string, valueText func() string, s widget.Widget) widget.Widget {
		return primitives.VBox(
			newSliderHeader(palFn, label, unit, valueText),
			s,
		).Gap(2)
	}

	ui.propSlider = newCapturedSlider(
		slider.Min(minPropertyValue),
		slider.Max(maxPropertyValue),
		slider.Step(stepPropertyVal),
		slider.ValueFn(func() float32 { return float32(ui.state.propertyValue) }),
		slider.OnChange(func(v float32) {
			ui.state.propertyValue = float64(v)
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("Property Value"),
	)

	dpSlider := newDynamicMaxSlider(
		sPainter,
		func() float64 { return ui.state.propertyValue },
		func() float64 { return ui.state.downPayment },
		func(v float64) {
			ui.state.downPayment = v
			ui.onInputsChanged()
		},
		stepDownPayment,
	)

	rateSlider := newCapturedSlider(
		slider.Min(0),
		slider.Max(maxInterestRate),
		slider.Step(stepInterestRate),
		slider.ValueFn(func() float32 { return float32(ui.state.interestRate) }),
		slider.OnChange(func(v float32) {
			ui.state.interestRate = float64(v)
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("Interest Rate"),
	)

	termSlider := newCapturedSlider(
		slider.Min(minLoanTerm),
		slider.Max(maxLoanTerm),
		slider.Step(1),
		slider.ValueFn(func() float32 { return float32(ui.state.loanTermYears) }),
		slider.OnChange(func(v float32) {
			years := uint32(math.Round(float64(v)))
			if years < 1 {
				years = 1
			}
			ui.state.loanTermYears = years
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("Loan Term"),
	)

	taxSlider := newCapturedSlider(
		slider.Min(0),
		slider.Max(maxPropertyTax),
		slider.Step(stepPropertyTax),
		slider.ValueFn(func() float32 { return float32(ui.state.propertyTax) }),
		slider.OnChange(func(v float32) {
			ui.state.propertyTax = float64(v)
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("Property Tax"),
	)

	insSlider := newCapturedSlider(
		slider.Min(0),
		slider.Max(maxHomeInsurance),
		slider.Step(stepHomeInsurance),
		slider.ValueFn(func() float32 { return float32(ui.state.homeInsurance) }),
		slider.OnChange(func(v float32) {
			ui.state.homeInsurance = float64(v)
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("Home Insurance"),
	)

	pmiSlider := newCapturedSlider(
		slider.Min(0),
		slider.Max(maxPmiRate),
		slider.Step(stepPmiRate),
		slider.ValueFn(func() float32 { return float32(ui.state.pmiRate) }),
		slider.OnChange(func(v float32) {
			ui.state.pmiRate = float64(v)
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("PMI Rate"),
	)

	hoaSlider := newCapturedSlider(
		slider.Min(0),
		slider.Max(maxHoaMonthly),
		slider.Step(stepHoaMonthly),
		slider.ValueFn(func() float32 { return float32(ui.state.hoaMonthly) }),
		slider.OnChange(func(v float32) {
			ui.state.hoaMonthly = float64(v)
			ui.onInputsChanged()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("HOA Fee"),
	)

	leftContent := primitives.VBox(
		newTextLabel(func() string { return "Loan Information" }, 18, 24, true, func() widget.Color { return ui.palette().Ink }, widget.TextAlignLeft),
		makeSliderBlock("Property Value", "", func() string { return formatUSD(ui.state.propertyValue) }, ui.propSlider),
		makeSliderBlock("Down Payment", "", func() string { return formatUSD(ui.state.downPayment) }, dpSlider),
		newSummaryStrip(palFn, func() *mortgageState { return ui.state }),
		makeSliderBlock("Interest Rate", "", func() string { return formatPercent(ui.state.interestRate, 3) }, rateSlider),
		makeSliderBlock("Loan Term", "", func() string { return formatLoanTerm(ui.state.loanTermYears) }, termSlider),
		primitives.VBox(
			newRule(palFn),
		).PaddingTop(4).PaddingBottom(2),
		newTextLabel(func() string { return "Additional Costs" }, 18, 24, true, func() widget.Color { return ui.palette().Ink }, widget.TextAlignLeft),
		makeSliderBlock("Property Tax", "annual", func() string { return formatUSD(ui.state.propertyTax) }, taxSlider),
		makeSliderBlock("Home Insurance", "annual", func() string { return formatUSD(ui.state.homeInsurance) }, insSlider),
		makeSliderBlock("PMI Rate", "annual", func() string { return formatPercent(ui.state.pmiRate, 2) }, pmiSlider),
		makeSliderBlock("HOA Fee", "monthly", func() string { return formatUSD(ui.state.hoaMonthly) }, hoaSlider),
	).PaddingXY(panelPadX, 18).Gap(9)
	leftCard := newPanelCard(palFn, leftContent)

	// --- Right top panel: Total Monthly Payment hero + Breakdown ---
	hero := newHeroBanner(palFn, func() string { return formatUSD(ui.state.payment.TotalMonthly) }, ui.showHouse)
	breakdownRows := primitives.VBox(
		newSummaryRow(palFn, func() (widget.Color, bool) { return ui.palette().Accent, true }, "Principal & Interest", func() string { return formatUSD(ui.state.payment.PrincipalInterest) }, true),
		newSummaryRow(palFn, func() (widget.Color, bool) { return ui.palette().Blue, true }, "Property Tax", func() string { return formatUSD(ui.state.payment.PropertyTax) }, true),
		newSummaryRow(palFn, func() (widget.Color, bool) { return ui.palette().Gold, true }, "Home Insurance", func() string { return formatUSD(ui.state.payment.HomeInsurance) }, true),
		newSummaryRow(palFn, func() (widget.Color, bool) { return ui.palette().Purple, true }, "PMI", func() string { return formatUSD(ui.state.payment.Pmi) }, true),
		newSummaryRow(palFn, func() (widget.Color, bool) { return ui.palette().Rose, true }, "HOA Fee", func() string { return formatUSD(ui.state.payment.Hoa) }, false),
	)
	breakdownDetails := primitives.VBox(
		newTextLabel(func() string { return "Monthly Payment Breakdown" }, 18, 24, true, func() widget.Color { return ui.palette().Ink }, widget.TextAlignLeft),
		primitives.VBox(newProportionalBar(palFn, func() MortgagePayment { return ui.state.payment })).PaddingTop(14).PaddingBottom(10),
		breakdownRows,
	).PaddingXY(panelPadX, panelPadY)
	paymentCard := newPanelCard(palFn, primitives.VBox(hero, breakdownDetails))

	// --- Right bottom panel: Loan Statistics + Amortization toggle button ---
	ui.scheduleBtn = button.New(
		button.TextSignal(ui.btnLabelSig),
		button.OnClick(ui.toggleSchedule),
		button.PainterOpt(accentButtonPainter{
			palette:  palFn,
			expanded: func() bool { return ui.state.showAmortization },
		}),
		button.A11yHint("Show or hide amortization schedule"),
	)
	statsCardInner := &statsCardContentWidget{
		header: newTextLabel(func() string { return "Loan Statistics" }, 18, 24, true, func() widget.Color { return ui.palette().Ink }, widget.TextAlignLeft),
		rows: primitives.VBox(
			newSummaryRow(palFn, nil, "Loan-to-Value (LTV)", func() string { return formatPercent(ui.state.ltv, 1) }, true),
			newSummaryRow(palFn, nil, "Total Loan Cost", func() string { return formatUSD(ui.state.totalCost) }, true),
			newSummaryRow(palFn, nil, "Total Interest", func() string { return formatUSD(ui.state.totalInterest) }, false),
		),
		button: ui.scheduleBtn,
	}
	statsCardInner.SetVisible(true)
	statsCardInner.SetEnabled(true)
	statsCardInner.header.SetParent(statsCardInner)
	statsCardInner.rows.SetParent(statsCardInner)
	statsCardInner.button.SetParent(statsCardInner)
	statsCard := newPanelCard(palFn, statsCardInner)

	// --- Amortization Schedule panel (toggleable) ---
	ui.numPaymentsSlider = newCapturedSlider(
		slider.Min(minNumPayments),
		slider.Max(maxNumPayments),
		slider.Step(1),
		slider.ValueFn(func() float32 { return float32(ui.state.numPayments) }),
		slider.OnChange(func(v float32) {
			n := int(math.Round(float64(v)))
			if n < minNumPayments {
				n = minNumPayments
			}
			if n > maxNumPayments {
				n = maxNumPayments
			}
			ui.state.numPayments = n
			ui.syncRowCount()
			if ui.scheduleTable != nil {
				ui.scheduleTable.InvalidateData()
			}
			if ui.body != nil {
				ui.body.MarkNeedsLayout()
			}
			ui.invalidate()
		}),
		slider.PainterOpt(sPainter),
		slider.A11yHint("Number of payments"),
	)
	ui.scheduleTable = datatable.New(
		datatable.Columns([]datatable.Column{
			{Key: "num", Title: "Payment #", Align: widget.TextAlignLeft, MinWidth: 90},
			{Key: "payment", Title: "Payment", Align: widget.TextAlignRight, MinWidth: 110},
			{Key: "principal", Title: "Principal", Align: widget.TextAlignRight, MinWidth: 110},
			{Key: "interest", Title: "Interest", Align: widget.TextAlignRight, MinWidth: 110},
			{Key: "balance", Title: "Balance", Align: widget.TextAlignRight, MinWidth: 120},
		}),
		datatable.RowCountSignal(ui.rowCountSig),
		datatable.ScrollYSignal(ui.tableScrollYSig),
		datatable.RowHeight(scheduleRowHeight),
		datatable.CellValue(func(row int, col string) string {
			if row < 0 || row >= len(ui.state.schedule) {
				return ""
			}
			e := ui.state.schedule[row]
			switch col {
			case "num":
				return fmt.Sprintf("%d", e.PaymentNumber)
			case "payment":
				return formatUSD(e.PaymentAmount)
			case "principal":
				return formatUSD(e.PrincipalPayment)
			case "interest":
				return formatUSD(e.InterestPayment)
			case "balance":
				return formatUSD(e.RemainingBalance)
			default:
				return ""
			}
		}),
		datatable.PainterOpt(scheduleTablePainter{palette: palFn}),
		datatable.A11yLabel("Amortization Schedule"),
	)
	schedCardInner := &scheduleCardContentWidget{
		ui:      ui,
		heading: newTextLabel(func() string { return "Amortization Schedule" }, 18, 24, true, func() widget.Color { return ui.palette().Ink }, widget.TextAlignLeft),
		control: makeSliderBlock("Number of payments", "", func() string { return fmt.Sprintf("%d", ui.state.numPayments) }, ui.numPaymentsSlider),
		table:   ui.scheduleTable,
	}
	schedCardInner.SetVisible(true)
	schedCardInner.SetEnabled(true)
	schedCardInner.heading.SetParent(schedCardInner)
	if ps, ok := schedCardInner.control.(interface{ SetParent(widget.Widget) }); ok {
		ps.SetParent(schedCardInner)
	}
	schedCardInner.table.SetParent(schedCardInner)
	ui.scheduleCard = newPanelCard(palFn, schedCardInner)

	ui.body = &dashboardBodyWidget{
		ui:           ui,
		leftCard:     leftCard,
		paymentCard:  paymentCard,
		statsCard:    statsCard,
		scheduleCard: ui.scheduleCard,
	}
	ui.body.SetVisible(true)
	ui.body.SetEnabled(true)
	leftCard.SetParent(ui.body)
	paymentCard.SetParent(ui.body)
	statsCard.SetParent(ui.body)
	ui.scheduleCard.SetParent(ui.body)

	ui.scrollView = scrollview.New(
		ui.body,
		scrollview.DirectionOpt(scrollview.Vertical),
		scrollview.ScrollbarOpt(scrollview.ScrollbarAuto),
		scrollview.ScrollYSignal(ui.scrollYSig),
		scrollview.PainterOpt(appScrollbarPainter{palette: palFn}),
	)

	root := &rootShellWidget{
		ui:          ui,
		title:       title,
		themeSwitch: ui.themeSwitch,
		scrollView:  ui.scrollView,
	}
	root.SetVisible(true)
	root.SetEnabled(true)
	title.SetParent(root)
	ui.themeSwitch.SetParent(root)
	ui.scrollView.SetParent(root)
	return root
}

// --- Custom layout containers ---

// rootShellWidget pins the 72px header above the scrollable dashboard body
// and paints the full-window Canvas background.
type rootShellWidget struct {
	widget.WidgetBase
	ui          *mortgageUI
	title       *textLabelWidget
	themeSwitch *themeSwitchWidget
	scrollView  *scrollview.Widget
}

func (r *rootShellWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := c.Biggest()
	if size.Width >= geometry.Infinity {
		size.Width = windowWidth
	}
	if size.Height >= geometry.Infinity {
		size.Height = windowHeight
	}
	r.ui.shellWidth = size.Width

	sidePad := wideSidePad
	if size.Width <= compactBreakpoint {
		sidePad = compactSidePad
	}
	innerW := size.Width - sidePad*2
	if innerW > shellMaxWidth-sidePad*2 {
		innerW = shellMaxWidth - sidePad*2
	}
	shellLeft := (size.Width - innerW) / 2

	swSize := widget.LayoutChild(r.themeSwitch, ctx, geometry.Loose(geometry.Sz(180, headerHeight)))
	swY := (headerHeight - swSize.Height) / 2
	r.themeSwitch.SetBounds(geometry.FromPointSize(geometry.Pt(shellLeft+innerW-swSize.Width, swY), swSize))

	titleW := innerW - swSize.Width - 16
	if titleW < 120 {
		titleW = 120
	}
	titleSize := widget.LayoutChild(r.title, ctx, geometry.Tight(geometry.Sz(titleW, 30)))
	r.title.SetBounds(geometry.FromPointSize(geometry.Pt(shellLeft, (headerHeight-titleSize.Height)/2), titleSize))

	scrollH := size.Height - headerHeight
	if scrollH < 0 {
		scrollH = 0
	}
	svSize := widget.LayoutChild(r.scrollView, ctx, geometry.Tight(geometry.Sz(size.Width, scrollH)))
	r.scrollView.SetBounds(geometry.FromPointSize(geometry.Pt(0, headerHeight), svSize))

	// Clamp outer scrollY to actual content bounds and apply pending schedule reveal.
	if r.ui.body != nil {
		contentH := r.ui.body.Bounds().Height()
		maxScroll := contentH - svSize.Height
		if maxScroll < 0 {
			maxScroll = 0
		}
		if r.ui.revealSchedule {
			r.ui.revealSchedule = false
			if r.ui.scrollYSig.Get() != maxScroll {
				r.ui.scrollYSig.Set(maxScroll)
			}
		} else {
			clamped := clampScrollY(r.ui.scrollYSig.Get(), contentH, svSize.Height)
			if clamped != r.ui.scrollYSig.Get() {
				r.ui.scrollYSig.Set(clamped)
			}
		}
	}

	r.SetBounds(geometry.FromPointSize(r.Position(), size))
	return size
}

func (r *rootShellWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !r.IsVisible() {
		return
	}
	b := r.Bounds()
	canvas.DrawRect(b, r.ui.palette().Canvas)

	// Scroll view first so pinned header cleanly stays on top.
	widget.StampScreenOrigin(r.scrollView, canvas)
	widget.DrawChild(r.scrollView, ctx, canvas)

	headerRect := geometry.NewRect(b.Min.X, b.Min.Y, b.Width(), headerHeight)
	canvas.DrawRect(headerRect, r.ui.palette().Canvas)
	widget.StampScreenOrigin(r.title, canvas)
	widget.DrawChild(r.title, ctx, canvas)
	widget.StampScreenOrigin(r.themeSwitch, canvas)
	widget.DrawChild(r.themeSwitch, ctx, canvas)
}

func (r *rootShellWidget) Event(ctx widget.Context, e event.Event) bool {
	if !r.IsVisible() || !r.IsEnabled() {
		return false
	}
	if me, ok := e.(*event.MouseEvent); ok {
		if r.themeSwitch.Bounds().Contains(me.Position) {
			if r.themeSwitch.Event(ctx, me) {
				return true
			}
		} else if r.themeSwitch.hovered {
			leave := *me
			leave.MouseType = event.MouseLeave
			r.themeSwitch.Event(ctx, &leave)
		}
		if r.scrollView.Bounds().Contains(me.Position) {
			return r.scrollView.Event(ctx, me)
		}
		return false
	}
	if we, ok := e.(*event.WheelEvent); ok {
		return r.scrollView.Event(ctx, we)
	}
	if r.themeSwitch.Event(ctx, e) {
		return true
	}
	return r.scrollView.Event(ctx, e)
}

func (r *rootShellWidget) Children() []widget.Widget {
	return []widget.Widget{r.title, r.themeSwitch, r.scrollView}
}

// dashboardBodyWidget lays out the centered two-column grid (bottom-aligned)
// and optional full-width Amortization Schedule panel below.
type dashboardBodyWidget struct {
	widget.WidgetBase
	ui           *mortgageUI
	leftCard     *panelCardWidget
	paymentCard  *panelCardWidget
	statsCard    *panelCardWidget
	scheduleCard *panelCardWidget
}

func (d *dashboardBodyWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	viewportW := c.MaxWidth
	if viewportW >= geometry.Infinity {
		viewportW = windowWidth
	}
	sidePad := wideSidePad
	if viewportW <= compactBreakpoint {
		sidePad = compactSidePad
	}
	innerW := viewportW - sidePad*2
	if innerW > shellMaxWidth-sidePad*2 {
		innerW = shellMaxWidth - sidePad*2
	}
	shellLeft := (viewportW - innerW) / 2
	colW := (innerW - columnGap) / 2
	if colW < 240 {
		colW = 240
	}

	leftSize := widget.LayoutChild(d.leftCard, ctx, geometry.Constraints{MinWidth: colW, MaxWidth: colW, MaxHeight: geometry.Infinity})
	paySize := widget.LayoutChild(d.paymentCard, ctx, geometry.Constraints{MinWidth: colW, MaxWidth: colW, MaxHeight: geometry.Infinity})
	statsNat := widget.LayoutChild(d.statsCard, ctx, geometry.Constraints{MinWidth: colW, MaxWidth: colW, MaxHeight: geometry.Infinity})

	rightMinH := paySize.Height + columnGap + statsNat.Height
	rowH := leftSize.Height
	if rightMinH > rowH {
		rowH = rightMinH
		leftSize = widget.LayoutChild(d.leftCard, ctx, geometry.Tight(geometry.Sz(colW, rowH)))
	}
	statsH := rowH - paySize.Height - columnGap
	if statsH < statsNat.Height {
		statsH = statsNat.Height
	}
	statsSize := widget.LayoutChild(d.statsCard, ctx, geometry.Tight(geometry.Sz(colW, statsH)))

	d.leftCard.SetBounds(geometry.FromPointSize(geometry.Pt(shellLeft, 0), leftSize))
	rightX := shellLeft + colW + columnGap
	d.paymentCard.SetBounds(geometry.FromPointSize(geometry.Pt(rightX, 0), paySize))
	d.statsCard.SetBounds(geometry.FromPointSize(geometry.Pt(rightX, paySize.Height+columnGap), statsSize))

	totalH := rowH
	if d.ui.state.showAmortization {
		schedSize := widget.LayoutChild(d.scheduleCard, ctx, geometry.Constraints{MinWidth: innerW, MaxWidth: innerW, MaxHeight: geometry.Infinity})
		d.scheduleCard.SetBounds(geometry.FromPointSize(geometry.Pt(shellLeft, rowH+columnGap), schedSize))
		d.scheduleCard.SetVisible(true)
		totalH = rowH + columnGap + schedSize.Height
	} else {
		d.scheduleCard.SetVisible(false)
	}

	totalH += bottomPad
	size := geometry.Sz(viewportW, totalH)
	d.SetBounds(geometry.FromPointSize(d.Position(), size))
	return size
}

func (d *dashboardBodyWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !d.IsVisible() {
		return
	}
	for _, ch := range []*panelCardWidget{d.leftCard, d.paymentCard, d.statsCard, d.scheduleCard} {
		if !ch.IsVisible() {
			continue
		}
		widget.StampScreenOrigin(ch, canvas)
		widget.DrawChild(ch, ctx, canvas)
	}
}

func (d *dashboardBodyWidget) Event(ctx widget.Context, e event.Event) bool {
	if !d.IsVisible() || !d.IsEnabled() {
		return false
	}
	children := []*panelCardWidget{d.leftCard, d.paymentCard, d.statsCard, d.scheduleCard}
	if me, ok := e.(*event.MouseEvent); ok {
		for i := len(children) - 1; i >= 0; i-- {
			ch := children[i]
			if !ch.IsVisible() {
				continue
			}
			if ch.Bounds().Contains(me.Position) {
				if ch.Event(ctx, me) {
					return true
				}
			}
		}
		return false
	}
	if we, ok := e.(*event.WheelEvent); ok {
		for i := len(children) - 1; i >= 0; i-- {
			ch := children[i]
			if !ch.IsVisible() {
				continue
			}
			if ch.Bounds().Contains(we.Position) {
				if ch.Event(ctx, we) {
					return true
				}
			}
		}
		return false
	}
	for i := len(children) - 1; i >= 0; i-- {
		ch := children[i]
		if ch.IsVisible() && ch.Event(ctx, e) {
			return true
		}
	}
	return false
}

func (d *dashboardBodyWidget) Children() []widget.Widget {
	return []widget.Widget{d.leftCard, d.paymentCard, d.statsCard, d.scheduleCard}
}

// statsCardContentWidget keeps the Show/Hide Amortization Schedule button
// pinned to the bottom edge with at least a 16px gap below the statistics rows.
type statsCardContentWidget struct {
	widget.WidgetBase
	header *textLabelWidget
	rows   *primitives.BoxWidget
	button *button.Widget
}

func (s *statsCardContentWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 480
	}
	innerW := width - panelPadX*2
	if innerW < 100 {
		innerW = 100
	}
	hdrSize := widget.LayoutChild(s.header, ctx, geometry.Tight(geometry.Sz(innerW, 24)))
	rowsSize := widget.LayoutChild(s.rows, ctx, geometry.Constraints{MinWidth: innerW, MaxWidth: innerW, MaxHeight: geometry.Infinity})
	btnSize := widget.LayoutChild(s.button, ctx, geometry.Tight(geometry.Sz(innerW, 44)))

	minH := panelPadY + hdrSize.Height + 10 + rowsSize.Height + 16 + btnSize.Height + panelPadY
	height := minH
	if c.MinHeight > height {
		height = c.MinHeight
	}
	s.header.SetBounds(geometry.FromPointSize(geometry.Pt(panelPadX, panelPadY), hdrSize))
	s.rows.SetBounds(geometry.FromPointSize(geometry.Pt(panelPadX, panelPadY+hdrSize.Height+10), rowsSize))
	s.button.SetBounds(geometry.FromPointSize(geometry.Pt(panelPadX, height-panelPadY-btnSize.Height), btnSize))

	size := c.Constrain(geometry.Sz(width, height))
	s.SetBounds(geometry.FromPointSize(s.Position(), size))
	return size
}

func (s *statsCardContentWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !s.IsVisible() {
		return
	}
	for _, ch := range s.Children() {
		widget.StampScreenOrigin(ch, canvas)
		widget.DrawChild(ch, ctx, canvas)
	}
}

func (s *statsCardContentWidget) Event(ctx widget.Context, e event.Event) bool {
	if !s.IsVisible() || !s.IsEnabled() {
		return false
	}
	if me, ok := e.(*event.MouseEvent); ok {
		if !s.button.Bounds().Contains(me.Position) {
			return false
		}
		return s.button.Event(ctx, me)
	}
	return s.button.Event(ctx, e)
}

func (s *statsCardContentWidget) Children() []widget.Widget {
	return []widget.Widget{s.header, s.rows, s.button}
}

// scheduleCardContentWidget places the heading left, 288px payment count
// slider right, and scrollable datatable (capped at 360px) 16px below.
type scheduleCardContentWidget struct {
	widget.WidgetBase
	ui      *mortgageUI
	heading *textLabelWidget
	control widget.Widget
	table   *datatable.Widget
}

func (s *scheduleCardContentWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 960
	}
	innerW := width - panelPadX*2
	if innerW < 200 {
		innerW = 200
	}

	ctrlW := float32(288)
	if innerW < 540 {
		ctrlW = innerW * 0.5
	}
	ctrlSize := widget.LayoutChild(s.control, ctx, geometry.Constraints{MinWidth: ctrlW, MaxWidth: ctrlW, MaxHeight: geometry.Infinity})
	hdrSize := widget.LayoutChild(s.heading, ctx, geometry.Tight(geometry.Sz(innerW-ctrlW-20, 24)))

	rowCount := visibleScheduleCount(s.ui.state.numPayments, len(s.ui.state.schedule))
	tableH := scheduleTableHeight(rowCount)
	tableSize := widget.LayoutChild(s.table, ctx, geometry.Tight(geometry.Sz(innerW, tableH)))

	topRowH := ctrlSize.Height
	if hdrSize.Height > topRowH {
		topRowH = hdrSize.Height
	}
	s.heading.SetBounds(geometry.FromPointSize(geometry.Pt(panelPadX, panelPadY+(topRowH-hdrSize.Height)/2), hdrSize))
	s.control.(interface{ SetBounds(geometry.Rect) }).SetBounds(geometry.FromPointSize(geometry.Pt(panelPadX+innerW-ctrlSize.Width, panelPadY), ctrlSize))
	s.table.SetBounds(geometry.FromPointSize(geometry.Pt(panelPadX, panelPadY+topRowH+16), tableSize))

	height := panelPadY + topRowH + 16 + tableSize.Height + panelPadY
	size := c.Constrain(geometry.Sz(width, height))
	s.SetBounds(geometry.FromPointSize(s.Position(), size))
	return size
}

func (s *scheduleCardContentWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !s.IsVisible() {
		return
	}
	for _, ch := range s.Children() {
		widget.StampScreenOrigin(ch, canvas)
		widget.DrawChild(ch, ctx, canvas)
	}
}

func (s *scheduleCardContentWidget) Event(ctx widget.Context, e event.Event) bool {
	if !s.IsVisible() || !s.IsEnabled() {
		return false
	}
	children := s.Children()
	if me, ok := e.(*event.MouseEvent); ok {
		for i := len(children) - 1; i >= 0; i-- {
			ch := children[i]
			if bw, ok := ch.(interface{ Bounds() geometry.Rect }); ok {
				if !bw.Bounds().Contains(me.Position) {
					continue
				}
			}
			if ch.Event(ctx, me) {
				return true
			}
		}
		return false
	}
	if we, ok := e.(*event.WheelEvent); ok {
		if s.table.Bounds().Contains(we.Position) {
			return s.table.Event(ctx, we)
		}
		return false
	}
	for i := len(children) - 1; i >= 0; i-- {
		if children[i].Event(ctx, e) {
			return true
		}
	}
	return false
}

func (s *scheduleCardContentWidget) Children() []widget.Widget {
	return []widget.Widget{s.heading, s.control, s.table}
}
