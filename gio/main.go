package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/gesture"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

const (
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

	minNumPayments = 1.0
	maxNumPayments = 480.0
)

type UI struct {
	theme *material.Theme
	pal   Palette

	// Mortgage inputs (canonical defaults matching Wails reference)
	propertyValue float64
	downPayment   float64
	interestRate  float64
	loanTermYears uint32
	propertyTax   float64
	homeInsurance float64
	pmiRate       float64
	hoaMonthly    float64

	// Schedule state
	showAmortization bool
	numPayments      int

	// Controls
	darkToggle        pillToggle
	propertySlider    rangeSlider
	downPaymentSlider rangeSlider
	interestSlider    rangeSlider
	termSlider        rangeSlider
	taxSlider         rangeSlider
	insuranceSlider   rangeSlider
	pmiSlider         rangeSlider
	hoaSlider         rangeSlider
	scheduleBtn       accentButton
	numPaymentsSlider rangeSlider

	// Persistent scroll containers & row hover tracking
	mainList   layout.List
	amortList  layout.List
	amortHover []gesture.Hover

	calculator CalculatorService
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("Mortgage Calculator"),
			app.Size(unit.Dp(1080), unit.Dp(780)),
			app.MinSize(unit.Dp(820), unit.Dp(600)),
		)
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func newUI() *UI {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))

	isDark := detectSystemDark()
	ui := &UI{
		theme:         th,
		pal:           paletteForMode(isDark),
		propertyValue: 300000,
		downPayment:   60000,
		interestRate:  5.5,
		loanTermYears: 30,
		propertyTax:   3000,
		homeInsurance: 1200,
		pmiRate:       0.5,
		hoaMonthly:    0,
		numPayments:   12,
	}
	ui.darkToggle.value = isDark
	ui.mainList.Axis = layout.Vertical
	ui.amortList.Axis = layout.Vertical
	ui.syncSlidersFromState()
	return ui
}

func (ui *UI) syncSlidersFromState() {
	ui.propertySlider.Value = ui.propertyValue
	ui.downPaymentSlider.Value = ui.downPayment
	ui.interestSlider.Value = ui.interestRate
	ui.termSlider.Value = float64(ui.loanTermYears)
	ui.taxSlider.Value = ui.propertyTax
	ui.insuranceSlider.Value = ui.homeInsurance
	ui.pmiSlider.Value = ui.pmiRate
	ui.hoaSlider.Value = ui.hoaMonthly
	ui.numPaymentsSlider.Value = float64(ui.numPayments)
}

func run(w *app.Window) error {
	ui := newUI()
	var ops op.Ops

	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// Handle theme toggle before filling the canvas so there is no
			// one-frame lag.
			if ui.darkToggle.update(gtx) {
				ui.pal = paletteForMode(ui.darkToggle.value)
				w.Invalidate()
			}
			ui.applyThemePalette()

			// Fill window canvas.
			paint.Fill(gtx.Ops, ui.pal.Canvas)

			if ui.layout(gtx) {
				w.Invalidate()
			}

			e.Frame(gtx.Ops)
		}
	}
}

func (ui *UI) applyThemePalette() {
	ui.theme.Palette = material.Palette{
		Bg:         ui.pal.Canvas,
		Fg:         ui.pal.Ink,
		ContrastBg: ui.pal.Accent,
		ContrastFg: ui.pal.OnAccent,
	}
}

func (ui *UI) layout(gtx layout.Context) bool {
	changed := false
	winW := gtx.Constraints.Max.X
	compact := winW <= gtx.Dp(950)

	sidePad := unit.Dp(28)
	panelPadX := unit.Dp(24)
	if compact {
		sidePad = unit.Dp(16)
		panelPadX = unit.Dp(16)
	}

	// Center shell up to 1200dp wide.
	maxShellW := gtx.Dp(1200)
	shellW := min(winW, maxShellW)
	outerX := (winW - shellW) / 2

	return func() bool {
		// Pinned 64dp header at top (native macOS title bar sits above it).
		headerH := gtx.Dp(64)
		paint.FillShape(gtx.Ops, ui.pal.Canvas, clip.Rect{Max: image.Pt(winW, headerH)}.Op())

		hTrans := op.Offset(image.Pt(outerX, 0)).Push(gtx.Ops)
		shellHeaderGtx := gtx
		shellHeaderGtx.Constraints = layout.Exact(image.Pt(shellW, headerH))
		layout.Inset{Left: sidePad, Right: sidePad}.Layout(shellHeaderGtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			gtx.Constraints.Min.Y = gtx.Constraints.Max.Y
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					title := styledLabel(ui.theme, "Mortgage Calculator", unit.Sp(23), font.Bold, ui.pal.Ink)
					title.LineHeight = unit.Sp(26)
					return title.Layout(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min = image.Point{}
					return ui.darkToggle.layout(gtx, ui.theme, ui.pal, "Dark Mode")
				}),
			)
		})
		hTrans.Pop()

		// Scrollable body below header.
		bodyTrans := op.Offset(image.Pt(0, headerH)).Push(gtx.Ops)
		bodyH := max(gtx.Constraints.Max.Y-headerH, 0)
		bodyGtx := gtx
		bodyGtx.Constraints = layout.Exact(image.Pt(winW, bodyH))

		ui.mainList.Layout(bodyGtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			return layout.Inset{
				Left:   unit.Dp(float32(outerX) / gtx.Metric.PxPerDp),
				Right:  unit.Dp(float32(outerX) / gtx.Metric.PxPerDp),
				Bottom: unit.Dp(24),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: sidePad, Right: sidePad}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					colGap := gtx.Dp(20)
					availW := gtx.Constraints.Max.X
					colW := max((availW-colGap)/2, 100)

					inputs := MortgageInputs{
						PropertyValue:       ui.propertyValue,
						DownPayment:         ui.downPayment,
						LoanAmount:          ui.propertyValue - ui.downPayment,
						InterestRate:        ui.interestRate,
						LoanTermYears:       ui.loanTermYears,
						PropertyTaxAnnual:   ui.propertyTax,
						HomeInsuranceAnnual: ui.homeInsurance,
						PmiRate:             ui.pmiRate,
						HoaMonthly:          ui.hoaMonthly,
					}
					payment := ui.calculator.CalculatePayment(inputs)
					ltv := ui.calculator.CalculateLtv(inputs.PropertyValue, inputs.LoanAmount)
					totalCost := ui.calculator.CalculateTotalCost(payment.PrincipalInterest, inputs.LoanTermYears)
					totalInterest := totalCost - inputs.LoanAmount

					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							c, dims := ui.layoutColumns(gtx, colW, colGap, panelPadX, compact, inputs, payment, ltv, totalCost, totalInterest)
							if c {
								changed = true
							}
							return dims
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if !ui.showAmortization {
								return layout.Dimensions{}
							}
							return layout.Inset{Top: unit.Dp(20)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
								c, dims := ui.layoutAmortization(gtx, panelPadX)
								if c {
									changed = true
								}
								return dims
							})
						}),
					)
				})
			})
		})
		bodyTrans.Pop()
		return changed
	}()
}

// layoutColumns lays out the left inputs card and right stacked payment +
// statistics cards at equal widths, aligning their bottom edges.
func (ui *UI) layoutColumns(
	gtx layout.Context,
	colW, colGap int,
	panelPadX unit.Dp,
	compact bool,
	inputs MortgageInputs,
	payment MortgagePayment,
	ltv, totalCost, totalInterest float64,
) (bool, layout.Dimensions) {
	changed := false

	// Process slider & button events before recording layout so state is current
	// for both columns in this frame.
	if ui.propertySlider.update(gtx, minPropertyValue, maxPropertyValue, stepPropertyVal) {
		ui.propertyValue = ui.propertySlider.Value
		ui.downPayment = clampDownPayment(ui.downPayment, ui.propertyValue)
		ui.downPaymentSlider.Value = ui.downPayment
		changed = true
	}
	if ui.downPaymentSlider.update(gtx, 0, ui.propertyValue, stepDownPayment) {
		ui.downPayment = clampDownPayment(ui.downPaymentSlider.Value, ui.propertyValue)
		ui.downPaymentSlider.Value = ui.downPayment
		changed = true
	}
	if ui.interestSlider.update(gtx, 0, maxInterestRate, stepInterestRate) {
		ui.interestRate = ui.interestSlider.Value
		changed = true
	}
	if ui.termSlider.update(gtx, minLoanTerm, maxLoanTerm, 1) {
		ui.loanTermYears = uint32(ui.termSlider.Value)
		changed = true
	}
	if ui.taxSlider.update(gtx, 0, maxPropertyTax, stepPropertyTax) {
		ui.propertyTax = ui.taxSlider.Value
		changed = true
	}
	if ui.insuranceSlider.update(gtx, 0, maxHomeInsurance, stepHomeInsurance) {
		ui.homeInsurance = ui.insuranceSlider.Value
		changed = true
	}
	if ui.pmiSlider.update(gtx, 0, maxPmiRate, stepPmiRate) {
		ui.pmiRate = ui.pmiSlider.Value
		changed = true
	}
	if ui.hoaSlider.update(gtx, 0, maxHoaMonthly, stepHoaMonthly) {
		ui.hoaMonthly = ui.hoaSlider.Value
		changed = true
	}
	if ui.scheduleBtn.update(gtx) {
		ui.showAmortization = !ui.showAmortization
		changed = true
	}

	// Recompute derived values if an input slider changed above.
	if changed {
		inputs = MortgageInputs{
			PropertyValue:       ui.propertyValue,
			DownPayment:         ui.downPayment,
			LoanAmount:          ui.propertyValue - ui.downPayment,
			InterestRate:        ui.interestRate,
			LoanTermYears:       ui.loanTermYears,
			PropertyTaxAnnual:   ui.propertyTax,
			HomeInsuranceAnnual: ui.homeInsurance,
			PmiRate:             ui.pmiRate,
			HoaMonthly:          ui.hoaMonthly,
		}
		payment = ui.calculator.CalculatePayment(inputs)
		ltv = ui.calculator.CalculateLtv(inputs.PropertyValue, inputs.LoanAmount)
		totalCost = ui.calculator.CalculateTotalCost(payment.PrincipalInterest, inputs.LoanTermYears)
		totalInterest = totalCost - inputs.LoanAmount
	}

	// First pass: measure natural heights without emitting ops into parent.
	var scratchOps op.Ops
	measureGtx := gtx
	measureGtx.Ops = &scratchOps
	measureGtx.Constraints = layout.Constraints{Min: image.Pt(colW, 0), Max: image.Pt(colW, 10000)}
	leftDims := ui.layoutInputsCard(measureGtx, panelPadX, 0, inputs)
	scratchOps.Reset()
	rightDims := ui.layoutRightColumn(measureGtx, panelPadX, 0, compact, payment, ltv, totalCost, totalInterest)

	targetH := max(leftDims.Size.Y, rightDims.Size.Y)

	// Final emit pass with exact equal height so bottom edges align cleanly.
	leftGtx := gtx
	leftGtx.Constraints = layout.Constraints{Min: image.Pt(colW, targetH), Max: image.Pt(colW, targetH)}
	ui.layoutInputsCard(leftGtx, panelPadX, targetH, inputs)

	rTrans := op.Offset(image.Pt(colW+colGap, 0)).Push(gtx.Ops)
	rightGtx := gtx
	rightGtx.Constraints = layout.Constraints{Min: image.Pt(colW, targetH), Max: image.Pt(colW, targetH)}
	ui.layoutRightColumn(rightGtx, panelPadX, targetH, compact, payment, ltv, totalCost, totalInterest)
	rTrans.Pop()

	return changed, layout.Dimensions{Size: image.Pt(colW*2+colGap, targetH)}
}

func (ui *UI) layoutInputsCard(gtx layout.Context, panelPadX unit.Dp, minH int, inputs MortgageInputs) layout.Dimensions {
	if minH > 0 {
		gtx.Constraints.Min.Y = minH
	}
	return drawPanel(gtx, ui.pal, unit.Dp(18), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{
			Top:    unit.Dp(20),
			Bottom: unit.Dp(20),
			Left:   panelPadX,
			Right:  panelPadX,
		}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			innerMinH := max(minH-gtx.Dp(40), 0)
			if innerMinH > 0 {
				gtx.Constraints.Min.Y = innerMinH
			}
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return styledLabel(ui.theme, "Loan Information", unit.Sp(18), font.Bold, ui.pal.Ink).Layout(gtx)
				}),
				layout.Rigid(ui.labeledSliderRow("Property Value", "", formatUSD(ui.propertyValue), &ui.propertySlider)),
				layout.Rigid(ui.labeledSliderRow("Down Payment", "", formatUSD(ui.downPayment), &ui.downPaymentSlider)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.layoutSummaryStrip(gtx, inputs)
				}),
				layout.Rigid(ui.labeledSliderRow("Interest Rate", "", formatPercent(ui.interestRate, 3), &ui.interestSlider)),
				layout.Rigid(ui.labeledSliderRow("Loan Term", "", formatLoanTerm(ui.loanTermYears), &ui.termSlider)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return drawHorizontalRule(gtx, ui.pal.Line)
					})
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(4)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return styledLabel(ui.theme, "Additional Costs", unit.Sp(18), font.Bold, ui.pal.Ink).Layout(gtx)
					})
				}),
				layout.Rigid(ui.labeledSliderRow("Property Tax", "annual", formatUSD(ui.propertyTax), &ui.taxSlider)),
				layout.Rigid(ui.labeledSliderRow("Home Insurance", "annual", formatUSD(ui.homeInsurance), &ui.insuranceSlider)),
				layout.Rigid(ui.labeledSliderRow("PMI Rate", "annual", formatPercent(ui.pmiRate, 2), &ui.pmiSlider)),
				layout.Rigid(ui.labeledSliderRow("HOA Fee", "monthly", formatUSD(ui.hoaMonthly), &ui.hoaSlider)),
			)
		})
	})
}

func (ui *UI) layoutSummaryStrip(gtx layout.Context, inputs MortgageInputs) layout.Dimensions {
	pctStr := formatPercent(downPaymentPercent(inputs.DownPayment, inputs.PropertyValue), 1)
	loanStr := formatUSD(inputs.LoanAmount)
	r := gtx.Dp(9)

	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Min.Y)}
			paint.FillShape(gtx.Ops, ui.pal.Tint, clip.UniformRRect(rect, r).Op(gtx.Ops))
			return layout.Dimensions{Size: rect.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(9), Bottom: unit.Dp(9), Left: unit.Dp(12), Right: unit.Dp(12)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(styledLabel(ui.theme, "Down Payment  ", unit.Sp(13), font.Medium, ui.pal.Muted).Layout),
							layout.Rigid(styledLabel(ui.theme, pctStr, unit.Sp(13), font.Bold, ui.pal.Accent).Layout),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(styledLabel(ui.theme, "Loan Amount  ", unit.Sp(13), font.Medium, ui.pal.Muted).Layout),
							layout.Rigid(styledLabel(ui.theme, loanStr, unit.Sp(13), font.Bold, ui.pal.Accent).Layout),
						)
					}),
				)
			})
		}),
	)
}

func (ui *UI) labeledSliderRow(label, unitHint, display string, slider *rangeSlider) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		gtx.Constraints.Min.Y = 0
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				gtx.Constraints.Min.Y = 0
				return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween, Alignment: layout.Baseline}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						if unitHint == "" {
							return styledLabel(ui.theme, label, unit.Sp(15), font.Medium, ui.pal.Ink).Layout(gtx)
						}
						return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Baseline}.Layout(gtx,
							layout.Rigid(styledLabel(ui.theme, label+" ", unit.Sp(15), font.Medium, ui.pal.Ink).Layout),
							layout.Rigid(styledLabel(ui.theme, unitHint, unit.Sp(13), font.Normal, ui.pal.Muted).Layout),
						)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Min = image.Point{}
						return styledLabel(ui.theme, display, unit.Sp(15), font.Bold, ui.pal.Accent).Layout(gtx)
					}),
				)
			}),
			layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return slider.layout(gtx, ui.pal)
			}),
		)
	}
}

func (ui *UI) layoutRightColumn(
	gtx layout.Context,
	panelPadX unit.Dp,
	targetH int,
	compact bool,
	payment MortgagePayment,
	ltv, totalCost, totalInterest float64,
) layout.Dimensions {
	gap := gtx.Dp(20)
	var scratchOps op.Ops
	mGtx := gtx
	mGtx.Ops = &scratchOps
	mGtx.Constraints.Min.Y = 0
	topDims := ui.layoutPaymentCard(mGtx, panelPadX, compact, payment)

	statsMinH := 0
	if targetH > 0 {
		statsMinH = max(targetH-topDims.Size.Y-gap, 0)
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			return ui.layoutPaymentCard(gtx, panelPadX, compact, payment)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = statsMinH
			return ui.layoutStatsCard(gtx, panelPadX, statsMinH, ltv, totalCost, totalInterest)
		}),
	)
}

func (ui *UI) layoutPaymentCard(gtx layout.Context, panelPadX unit.Dp, compact bool, payment MortgagePayment) layout.Dimensions {
	segs := breakdownSegments(payment, ui.pal)
	r := gtx.Dp(18)

	return drawPanel(gtx, ui.pal, unit.Dp(18), func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			// Hero banner clipped to top rounded corners, spanning full panel width.
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Stack{}.Layout(gtx,
					layout.Expanded(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Min.Y)
						rect := image.Rectangle{Max: size}
						heroShape := clip.RRect{Rect: rect, NW: r, NE: r}.Op(gtx.Ops)
						paint.FillShape(gtx.Ops, ui.pal.Hero, heroShape)
						return layout.Dimensions{Size: size}
					}),
					layout.Stacked(func(gtx layout.Context) layout.Dimensions {
						return layout.Inset{Top: unit.Dp(20), Bottom: unit.Dp(20), Left: panelPadX, Right: panelPadX}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle, Spacing: layout.SpaceBetween}.Layout(gtx,
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											lbl := styledLabel(ui.theme, "Total Monthly Payment", unit.Sp(16), font.Medium, ui.pal.HeroText)
											lbl.LineHeight = unit.Sp(22)
											return lbl.Layout(gtx)
										}),
										layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
										layout.Rigid(func(gtx layout.Context) layout.Dimensions {
											amt := styledLabel(ui.theme, formatUSD(payment.TotalMonthly), unit.Sp(42), font.Bold, ui.pal.HeroText)
											amt.LineHeight = unit.Sp(50)
											return amt.Layout(gtx)
										}),
									)
								}),
								layout.Rigid(func(gtx layout.Context) layout.Dimensions {
									gtx.Constraints.Min = image.Point{}
									if compact {
										return layout.Dimensions{}
									}
									return drawHouseIllustration(gtx, ui.pal.HouseOutline)
								}),
							)
						})
					}),
				)
			}),
			// Monthly Payment Breakdown section.
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Top: unit.Dp(20), Bottom: unit.Dp(20), Left: panelPadX, Right: panelPadX}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					children := []layout.FlexChild{
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return styledLabel(ui.theme, "Monthly Payment Breakdown", unit.Sp(18), font.Bold, ui.pal.Ink).Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(14)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return drawBreakdownBar(gtx, ui.pal, segs)
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
					}
					for i, seg := range segs {
						if i > 0 {
							children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return drawHorizontalRule(gtx, ui.pal.Line)
							}))
						}
						segCopy := seg
						children = append(children, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return ui.breakdownRow(gtx, segCopy)
						}))
					}
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
				})
			}),
		)
	})
}

func (ui *UI) breakdownRow(gtx layout.Context, seg breakdownItem) layout.Dimensions {
	rowH := gtx.Dp(37)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = rowH
	return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return drawColorDot(gtx, seg.Color, unit.Dp(10))
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					lbl := styledLabel(ui.theme, seg.Label, unit.Sp(15), font.Normal, ui.pal.Muted)
					lbl.LineHeight = unit.Sp(18)
					return lbl.Layout(gtx)
				}),
			)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			lbl := styledLabel(ui.theme, formatUSD(seg.Amount), unit.Sp(15), font.Bold, ui.pal.Ink)
			lbl.LineHeight = unit.Sp(18)
			return lbl.Layout(gtx)
		}),
	)
}

func (ui *UI) layoutStatsCard(gtx layout.Context, panelPadX unit.Dp, minH int, ltv, totalCost, totalInterest float64) layout.Dimensions {
	if minH > 0 {
		gtx.Constraints.Min.Y = minH
	}
	return drawPanel(gtx, ui.pal, unit.Dp(18), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(20), Bottom: unit.Dp(20), Left: panelPadX, Right: panelPadX}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			innerMinH := max(minH-gtx.Dp(40), 0)
			if innerMinH > 0 {
				gtx.Constraints.Min.Y = innerMinH
			}
			btnLabel := "Show Amortization Schedule"
			if ui.showAmortization {
				btnLabel = "Hide Amortization Schedule"
			}
			return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return styledLabel(ui.theme, "Loan Statistics", unit.Sp(18), font.Bold, ui.pal.Ink).Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return ui.statRow(gtx, "Loan-to-Value (LTV)", formatPercent(ltv, 1))
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return drawHorizontalRule(gtx, ui.pal.Line)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return ui.statRow(gtx, "Total Loan Cost", formatUSD(totalCost))
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return drawHorizontalRule(gtx, ui.pal.Line)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return ui.statRow(gtx, "Total Interest", formatUSD(totalInterest))
						}),
						layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
					)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.scheduleBtn.layout(gtx, ui.theme, ui.pal, btnLabel, ui.showAmortization)
				}),
			)
		})
	})
}

func (ui *UI) statRow(gtx layout.Context, label, value string) layout.Dimensions {
	rowH := gtx.Dp(37)
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	gtx.Constraints.Min.Y = rowH
	return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween, Alignment: layout.Middle}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			lbl := styledLabel(ui.theme, label, unit.Sp(15), font.Normal, ui.pal.Muted)
			lbl.LineHeight = unit.Sp(18)
			return lbl.Layout(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			lbl := styledLabel(ui.theme, value, unit.Sp(15), font.Bold, ui.pal.Ink)
			lbl.LineHeight = unit.Sp(18)
			return lbl.Layout(gtx)
		}),
	)
}

func (ui *UI) layoutAmortization(gtx layout.Context, panelPadX unit.Dp) (bool, layout.Dimensions) {
	changed := false
	if ui.numPaymentsSlider.update(gtx, minNumPayments, maxNumPayments, 1) {
		ui.numPayments = int(ui.numPaymentsSlider.Value)
		changed = true
	}

	schedule := ui.calculator.GenerateAmortizationSchedule(
		ui.propertyValue-ui.downPayment,
		ui.interestRate,
		ui.loanTermYears,
	)
	count := visibleScheduleCount(ui.numPayments, len(schedule))
	if len(ui.amortHover) < count {
		grown := make([]gesture.Hover, count)
		copy(grown, ui.amortHover)
		ui.amortHover = grown
	}

	dims := drawPanel(gtx, ui.pal, unit.Dp(18), func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: unit.Dp(20), Bottom: unit.Dp(20), Left: panelPadX, Right: panelPadX}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				// Header with heading & 288dp payment count slider.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					gtx.Constraints.Min.Y = 0
					return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return styledLabel(ui.theme, "Amortization Schedule", unit.Sp(18), font.Bold, ui.pal.Ink).Layout(gtx)
						}),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							sliderW := min(gtx.Dp(288), max(gtx.Constraints.Max.X/2, gtx.Dp(180)))
							gtx.Constraints.Min.X = sliderW
							gtx.Constraints.Max.X = sliderW
							gtx.Constraints.Min.Y = 0
							return ui.labeledSliderRow("Number of payments", "", fmt.Sprintf("%d", ui.numPayments), &ui.numPaymentsSlider)(gtx)
						}),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(16)}.Layout),
				// Sticky header row.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return ui.tableHeaderRow(gtx)
				}),
				// Scrollable rows capped at 360dp.
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Max.Y = gtx.Dp(360)
					return ui.amortList.Layout(gtx, count, func(gtx layout.Context, i int) layout.Dimensions {
						return ui.tableDataRow(gtx, i, schedule[i])
					})
				}),
			)
		})
	})

	return changed, dims
}

func (ui *UI) tableHeaderRow(gtx layout.Context) layout.Dimensions {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Min.Y)}
			paint.FillShape(gtx.Ops, ui.pal.Tint, clip.Rect(rect).Op())
			return layout.Dimensions{Size: rect.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(9), Bottom: unit.Dp(9), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(0.14, ui.cellLabel("Payment #", font.Bold, ui.pal.Ink, text.Start)),
					layout.Flexed(0.21, ui.cellLabel("Payment", font.Bold, ui.pal.Ink, text.End)),
					layout.Flexed(0.21, ui.cellLabel("Principal", font.Bold, ui.pal.Ink, text.End)),
					layout.Flexed(0.21, ui.cellLabel("Interest", font.Bold, ui.pal.Ink, text.End)),
					layout.Flexed(0.23, ui.cellLabel("Balance", font.Bold, ui.pal.Ink, text.End)),
				)
			})
		}),
	)
}

func (ui *UI) tableDataRow(gtx layout.Context, idx int, entry AmortizationEntry) layout.Dimensions {
	hovered := ui.amortHover[idx].Update(gtx.Source)
	bg := ui.pal.Panel
	if idx%2 == 1 {
		bg = ui.pal.Canvas
	}
	if hovered {
		bg = ui.pal.Tint
	}
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			rect := image.Rectangle{Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Min.Y)}
			stack := clip.Rect(rect).Push(gtx.Ops)
			ui.amortHover[idx].Add(gtx.Ops)
			paint.Fill(gtx.Ops, bg)
			stack.Pop()
			return layout.Dimensions{Size: rect.Max}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(9), Bottom: unit.Dp(9), Left: unit.Dp(14), Right: unit.Dp(14)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(0.14, ui.cellLabel(fmt.Sprintf("%d", entry.PaymentNumber), font.Medium, ui.pal.Ink, text.Start)),
					layout.Flexed(0.21, ui.cellLabel(formatUSD(entry.PaymentAmount), font.Medium, ui.pal.Ink, text.End)),
					layout.Flexed(0.21, ui.cellLabel(formatUSD(entry.PrincipalPayment), font.Medium, ui.pal.Ink, text.End)),
					layout.Flexed(0.21, ui.cellLabel(formatUSD(entry.InterestPayment), font.Medium, ui.pal.Ink, text.End)),
					layout.Flexed(0.23, ui.cellLabel(formatUSD(entry.RemainingBalance), font.Medium, ui.pal.Ink, text.End)),
				)
			})
		}),
	)
}

func (ui *UI) cellLabel(txt string, weight font.Weight, c color.NRGBA, align text.Alignment) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		lbl := styledLabel(ui.theme, txt, unit.Sp(14), weight, c)
		lbl.Alignment = align
		return lbl.Layout(gtx)
	}
}
