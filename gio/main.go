package main

import (
	"fmt"
	"image/color"
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type UI struct {
	theme *material.Theme

	// Inputs
	propertyValue float32
	downPayment   float32
	interestRate  float32
	loanTerm      float32
	propertyTax   float32
	homeInsurance float32
	pmiRate       float32
	hoaMonthly    float32

	// Widgets
	propertySlider    widget.Float
	downPaymentSlider widget.Float
	interestSlider    widget.Float
	termSlider        widget.Float
	taxSlider         widget.Float
	insuranceSlider   widget.Float
	pmiSlider         widget.Float
	hoaSlider         widget.Float

	showAmortization  widget.Bool
	numPaymentsSlider widget.Float
	numPayments       float32

	isDark widget.Bool

	calculator CalculatorService
	list       layout.List
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Mortgage Calculator (Gio)"), app.Size(unit.Dp(1000), unit.Dp(800)))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))

	ui := &UI{
		theme:         th,
		propertyValue: 300000,
		downPayment:   60000,
		interestRate:  5.5,
		loanTerm:      30,
		propertyTax:   3000,
		homeInsurance: 1200,
		pmiRate:       0.5,
		hoaMonthly:    0,
		numPayments:   12,
	}
	ui.list.Axis = layout.Vertical

	// Initialize sliders
	ui.propertySlider.Value = (ui.propertyValue - 50000) / (2000000 - 50000)
	ui.downPaymentSlider.Value = ui.downPayment / ui.propertyValue
	ui.interestSlider.Value = ui.interestRate / 15.0
	ui.termSlider.Value = (ui.loanTerm - 1) / (40 - 1)
	ui.taxSlider.Value = ui.propertyTax / 20000
	ui.insuranceSlider.Value = ui.homeInsurance / 5000
	ui.pmiSlider.Value = ui.pmiRate / 2.0
	ui.hoaSlider.Value = ui.hoaMonthly / 1000
	ui.numPaymentsSlider.Value = (ui.numPayments - 1) / (480 - 1)

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)

			// 1. Check for dark mode change BEFORE drawing background
			// This fixes the "one-frame-behind" issue
			if ui.isDark.Update(gtx) {
				w.Invalidate()
			}

			// 2. Update Palette
			ui.updatePalette()

			// 3. Fill background
			paint.Fill(gtx.Ops, ui.theme.Palette.Bg)

			// 4. Draw UI and check for slider changes
			if ui.layout(gtx) {
				w.Invalidate()
			}

			e.Frame(gtx.Ops)
		}
	}
}

func (ui *UI) updatePalette() {
	if ui.isDark.Value {
		ui.theme.Palette = material.Palette{
			Fg:         color.NRGBA{R: 245, G: 247, B: 250, A: 255},
			Bg:         color.NRGBA{R: 45, G: 52, B: 54, A: 255},
			ContrastBg: color.NRGBA{R: 116, G: 185, B: 255, A: 255},
			ContrastFg: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		}
	} else {
		ui.theme.Palette = material.Palette{
			Fg:         color.NRGBA{R: 45, G: 52, B: 54, A: 255},
			Bg:         color.NRGBA{R: 245, G: 247, B: 250, A: 255},
			ContrastBg: color.NRGBA{R: 9, G: 132, B: 227, A: 255},
			ContrastFg: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		}
	}
}

func (ui *UI) layout(gtx layout.Context) bool {
	changed := false
	layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return ui.list.Layout(gtx, 1, func(gtx layout.Context, index int) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Flexed(1, material.H4(ui.theme, "Mortgage Calculator").Layout),
						layout.Rigid(material.CheckBox(ui.theme, &ui.isDark, "Dark Mode").Layout),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						layout.Flexed(0.45, func(gtx layout.Context) layout.Dimensions {
							if ui.layoutInputs(gtx) {
								changed = true
							}
							return layout.Dimensions{Size: gtx.Constraints.Min}
						}),
						layout.Rigid(layout.Spacer{Width: unit.Dp(40)}.Layout),
						layout.Flexed(0.45, ui.layoutResults),
					)
				}),
				layout.Rigid(layout.Spacer{Height: unit.Dp(40)}.Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if ui.layoutAmortization(gtx) {
						changed = true
					}
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}),
			)
		})
	})
	return changed
}

func (ui *UI) layoutInputs(gtx layout.Context) bool {
	changed := false
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(ui.theme, "Loan Information").Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.propertySlider.Update(gtx) {
				ui.propertyValue = ui.propertySlider.Value*(2000000-50000) + 50000
				changed = true
			}
			return ui.labeledSlider("Property Value", &ui.propertySlider, fmt.Sprintf("$%.0f", ui.propertyValue))(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.downPaymentSlider.Update(gtx) {
				ui.downPayment = ui.downPaymentSlider.Value * ui.propertyValue
				changed = true
			}
			return ui.labeledSlider("Down Payment", &ui.downPaymentSlider, fmt.Sprintf("$%.0f", ui.downPayment))(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.interestSlider.Update(gtx) {
				ui.interestRate = ui.interestSlider.Value * 15.0
				changed = true
			}
			return ui.labeledSlider("Interest Rate", &ui.interestSlider, fmt.Sprintf("%.3f%%", ui.interestRate))(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.termSlider.Update(gtx) {
				ui.loanTerm = ui.termSlider.Value*(40-1) + 1
				changed = true
			}
			return ui.labeledSlider("Loan Term (Years)", &ui.termSlider, fmt.Sprintf("%.0f", ui.loanTerm))(gtx)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
		layout.Rigid(material.H6(ui.theme, "Additional Costs").Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.taxSlider.Update(gtx) {
				ui.propertyTax = ui.taxSlider.Value * 20000
				changed = true
			}
			return ui.labeledSlider("Property Tax ($/yr)", &ui.taxSlider, fmt.Sprintf("$%.0f", ui.propertyTax))(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.insuranceSlider.Update(gtx) {
				ui.homeInsurance = ui.insuranceSlider.Value * 5000
				changed = true
			}
			return ui.labeledSlider("Insurance ($/yr)", &ui.insuranceSlider, fmt.Sprintf("$%.0f", ui.homeInsurance))(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.pmiSlider.Update(gtx) {
				ui.pmiRate = ui.pmiSlider.Value * 2.0
				changed = true
			}
			return ui.labeledSlider("PMI Rate", &ui.pmiSlider, fmt.Sprintf("%.2f%%", ui.pmiRate))(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			if ui.hoaSlider.Update(gtx) {
				ui.hoaMonthly = ui.hoaSlider.Value * 1000
				changed = true
			}
			return ui.labeledSlider("HOA Fees ($/mo)", &ui.hoaSlider, fmt.Sprintf("$%.0f", ui.hoaMonthly))(gtx)
		}),
	)
	return changed
}

func (ui *UI) labeledSlider(label string, f *widget.Float, valStr string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(material.Body1(ui.theme, fmt.Sprintf("%s: %s", label, valStr)).Layout),
			layout.Rigid(material.Slider(ui.theme, f).Layout),
		)
	}
}

func (ui *UI) layoutResults(gtx layout.Context) layout.Dimensions {
	inputs := MortgageInputs{
		PropertyValue:       float64(ui.propertyValue),
		DownPayment:         float64(ui.downPayment),
		LoanAmount:          float64(ui.propertyValue - ui.downPayment),
		InterestRate:        float64(ui.interestRate),
		LoanTermYears:       uint32(ui.loanTerm),
		PropertyTaxAnnual:   float64(ui.propertyTax),
		HomeInsuranceAnnual: float64(ui.homeInsurance),
		PmiRate:             float64(ui.pmiRate),
		HoaMonthly:          float64(ui.hoaMonthly),
	}
	payment := ui.calculator.CalculatePayment(inputs)
	ltv := ui.calculator.CalculateLtv(inputs.PropertyValue, inputs.LoanAmount)
	totalCost := ui.calculator.CalculateTotalCost(payment.PrincipalInterest, inputs.LoanTermYears)

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(ui.theme, "Monthly Payment Breakdown").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Stack{}.Layout(gtx,
				layout.Expanded(func(gtx layout.Context) layout.Dimensions {
					c := ui.theme.Palette.ContrastBg
					if ui.isDark.Value {
						c.A = 40
					} else {
						c.A = 20
					}
					defer clip.Rect{Max: gtx.Constraints.Min}.Push(gtx.Ops).Pop()
					paint.Fill(gtx.Ops, c)
					return layout.Dimensions{Size: gtx.Constraints.Min}
				}),
				layout.Stacked(func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(20)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(material.Body2(ui.theme, "Total Monthly Payment").Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								label := material.H3(ui.theme, fmt.Sprintf("$%.2f", payment.TotalMonthly))
								label.Color = color.NRGBA{R: 0, G: 184, B: 148, A: 255}
								if ui.isDark.Value {
									label.Color = color.NRGBA{R: 85, G: 239, B: 196, A: 255}
								}
								return label.Layout(gtx)
							}),
						)
					})
				}),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
		layout.Rigid(ui.resultRow("Principal & Interest", payment.PrincipalInterest)),
		layout.Rigid(ui.resultRow("Property Tax", payment.PropertyTax)),
		layout.Rigid(ui.resultRow("Home Insurance", payment.HomeInsurance)),
		layout.Rigid(ui.resultRow("PMI", payment.Pmi)),
		layout.Rigid(ui.resultRow("HOA Fees", payment.Hoa)),
		layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
		layout.Rigid(material.H6(ui.theme, "Loan Statistics").Layout),
		layout.Rigid(ui.statRow("LTV Ratio", fmt.Sprintf("%.1f%%", ltv))),
		layout.Rigid(ui.statRow("Total Loan Cost", fmt.Sprintf("$%.2f", totalCost))),
		layout.Rigid(ui.statRow("Total Interest Paid", fmt.Sprintf("$%.2f", totalCost-inputs.LoanAmount))),
		layout.Rigid(layout.Spacer{Height: unit.Dp(20)}.Layout),
		layout.Rigid(material.CheckBox(ui.theme, &ui.showAmortization, "Show Amortization Schedule").Layout),
	)
}

func (ui *UI) resultRow(label string, val float64) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(material.Body1(ui.theme, label).Layout),
			layout.Rigid(material.Body1(ui.theme, fmt.Sprintf("$%.2f", val)).Layout),
		)
	}
}

func (ui *UI) statRow(label string, val string) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(material.Body1(ui.theme, label).Layout),
			layout.Rigid(material.Body1(ui.theme, val).Layout),
		)
	}
}

func (ui *UI) layoutAmortization(gtx layout.Context) bool {
	if !ui.showAmortization.Value {
		return false
	}

	changed := false
	if ui.numPaymentsSlider.Update(gtx) {
		ui.numPayments = ui.numPaymentsSlider.Value*(480-1) + 1
		changed = true
	}

	schedule := ui.calculator.GenerateAmortizationSchedule(
		float64(ui.propertyValue-ui.downPayment),
		float64(ui.interestRate),
		uint32(ui.loanTerm),
	)

	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(material.H6(ui.theme, "Amortization Schedule").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(material.Body1(ui.theme, "Show payments: ").Layout),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = gtx.Dp(200)
					return material.Slider(ui.theme, &ui.numPaymentsSlider).Layout(gtx)
				}),
				layout.Rigid(layout.Spacer{Width: unit.Dp(10)}.Layout),
				layout.Rigid(material.Body1(ui.theme, fmt.Sprintf("%.0f", ui.numPayments)).Layout),
			)
		}),
		layout.Rigid(layout.Spacer{Height: unit.Dp(10)}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.Y = gtx.Dp(300)
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{}.Layout(gtx,
						layout.Flexed(1, material.Body1(ui.theme, "Pmt #").Layout),
						layout.Flexed(2, material.Body1(ui.theme, "Payment").Layout),
						layout.Flexed(2, material.Body1(ui.theme, "Principal").Layout),
						layout.Flexed(2, material.Body1(ui.theme, "Interest").Layout),
						layout.Flexed(2, material.Body1(ui.theme, "Balance").Layout),
					)
				}),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					var list layout.List
					list.Axis = layout.Vertical
					entriesToShow := int(ui.numPayments)
					if entriesToShow > len(schedule) {
						entriesToShow = len(schedule)
					}
					return list.Layout(gtx, entriesToShow, func(gtx layout.Context, i int) layout.Dimensions {
						e := schedule[i]
						return layout.Flex{}.Layout(gtx,
							layout.Flexed(1, material.Body2(ui.theme, fmt.Sprintf("%d", e.PaymentNumber)).Layout),
							layout.Flexed(2, material.Body2(ui.theme, fmt.Sprintf("$%.2f", e.PaymentAmount)).Layout),
							layout.Flexed(2, material.Body2(ui.theme, fmt.Sprintf("$%.2f", e.PrincipalPayment)).Layout),
							layout.Flexed(2, material.Body2(ui.theme, fmt.Sprintf("$%.2f", e.InterestPayment)).Layout),
							layout.Flexed(2, material.Body2(ui.theme, fmt.Sprintf("$%.2f", e.RemainingBalance)).Layout),
						)
					})
				}),
			)
		}),
	)
	return changed
}
