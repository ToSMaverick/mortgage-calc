package main

import (
	"fmt"
	"math"

	"github.com/gogpu/ui/a11y"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/datatable"
	"github.com/gogpu/ui/core/scrollview"
	"github.com/gogpu/ui/core/slider"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/widget"
)

const (
	// Keep aligned with gogpu/ui core/slider internal thumbRadius (10px) so
	// pointer hit-testing and visual thumb position match exactly.
	sliderHitRadius     float32 = 10
	sliderTrackHeight   float32 = 5
	sliderThumbOuterRad float32 = 8.5
	sliderThumbRingW    float32 = 4

	focusRingWidth  float32 = 3
	focusRingOffset float32 = 3

	switchWidth  float32 = 42
	switchHeight float32 = 24
	switchThumbD float32 = 18
	switchInset  float32 = 3
	switchGap    float32 = 12

	panelRadius    float32 = 18
	panelPadX      float32 = 24
	panelPadY      float32 = 20
	scheduleHeader float32 = 36
	scheduleCellPX float32 = 14
)

// paletteSource provides the active Light or Dark Palette dynamically so
// custom widget painters reflect theme toggles immediately on redraw.
type paletteSource func() Palette

// --- Slider painter ---

type appSliderPainter struct {
	palette paletteSource
}

func (p appSliderPainter) SliderThumbRadius() float32 { return sliderHitRadius }
func (p appSliderPainter) SliderTrackHeight() float32 { return sliderTrackHeight }

func (p appSliderPainter) PaintSlider(canvas widget.Canvas, ps slider.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	bounds := ps.Bounds
	trackY := bounds.Min.Y + bounds.Height()/2
	trackLeft := bounds.Min.X + sliderHitRadius
	trackRight := bounds.Max.X - sliderHitRadius
	trackWidth := trackRight - trackLeft
	if trackWidth <= 0 {
		return
	}

	thumbX := trackLeft + ps.Progress*trackWidth
	trackTop := trackY - sliderTrackHeight/2

	// Inactive track.
	canvas.DrawRoundRect(
		geometry.NewRect(trackLeft, trackTop, trackWidth, sliderTrackHeight),
		pal.Track,
		sliderTrackHeight/2,
	)

	// Active track fill.
	activeColor := pal.Accent
	if ps.Hovered || ps.Dragging {
		activeColor = pal.Hover
	}
	activeWidth := thumbX - trackLeft
	if activeWidth > 0 {
		canvas.DrawRoundRect(
			geometry.NewRect(trackLeft, trackTop, activeWidth, sliderTrackHeight),
			activeColor,
			sliderTrackHeight/2,
		)
	}

	center := geometry.Pt(thumbX, trackY)

	// Subtle thumb shadow (0, 1, blur ~3, #081E3233).
	canvas.DrawCircle(
		geometry.Pt(center.X, center.Y+1),
		sliderThumbOuterRad+1.2,
		pal.ThumbShadow.WithAlpha(pal.ThumbShadow.A*0.5),
	)
	canvas.DrawCircle(
		geometry.Pt(center.X, center.Y+1),
		sliderThumbOuterRad+0.2,
		pal.ThumbShadow,
	)

	// 17px circular panel thumb with a 4px accent ring.
	ringRadius := sliderThumbOuterRad - sliderThumbRingW/2
	canvas.DrawCircle(center, sliderThumbOuterRad, pal.Panel)
	canvas.StrokeCircle(center, ringRadius, activeColor, sliderThumbRingW)

	// Keyboard focus outline (3px accent offset 3px).
	if ps.Focused && !ps.Disabled {
		focusRect := geometry.NewRect(
			bounds.Min.X-focusRingOffset,
			bounds.Min.Y-focusRingOffset,
			bounds.Width()+focusRingOffset*2,
			bounds.Height()+focusRingOffset*2,
		)
		canvas.StrokeRoundRect(focusRect, pal.Accent, 8, focusRingWidth)
	}
}

// --- Accent button painter ---

type accentButtonPainter struct {
	palette  paletteSource
	expanded func() bool
}

func (p accentButtonPainter) ButtonHeight(_ button.Size) float32             { return 44 }
func (p accentButtonPainter) ButtonPadding(_ button.Size) (float32, float32) { return 20, 10 }
func (p accentButtonPainter) ButtonFontSize(_ button.Size) float32           { return 15 }
func (p accentButtonPainter) ButtonRadius() float32                          { return 10 }

func (p accentButtonPainter) PaintButton(canvas widget.Canvas, ps button.PaintState) {
	if ps.Bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	bg := pal.Accent
	if ps.Hovered || ps.Pressed {
		bg = pal.Hover
	}
	radius := float32(10)
	if ps.Radius != nil {
		radius = *ps.Radius
	}
	canvas.DrawRoundRect(ps.Bounds, bg, radius)

	if ps.Focused && !ps.Disabled {
		focusRect := geometry.NewRect(
			ps.Bounds.Min.X-focusRingOffset,
			ps.Bounds.Min.Y-focusRingOffset,
			ps.Bounds.Width()+focusRingOffset*2,
			ps.Bounds.Height()+focusRingOffset*2,
		)
		canvas.StrokeRoundRect(focusRect, pal.Accent, radius+focusRingOffset, focusRingWidth)
	}

	const fontSize float32 = 15
	const chevronW float32 = 14
	const chevronGap float32 = 10
	textW := canvas.MeasureText(ps.Text, fontSize, true)
	totalW := textW + chevronGap + chevronW
	startX := ps.Bounds.Min.X + (ps.Bounds.Width()-totalW)/2
	midY := ps.Bounds.Min.Y + ps.Bounds.Height()/2

	textRect := geometry.NewRect(startX, ps.Bounds.Min.Y, textW+4, ps.Bounds.Height())
	canvas.DrawText(ps.Text, textRect, fontSize, pal.OnAccent, true, widget.TextAlignLeft)

	// Directional chevron.
	cx := startX + textW + chevronGap + chevronW/2
	if p.expanded != nil && p.expanded() {
		// Upward chevron when expanded.
		canvas.DrawLine(geometry.Pt(cx-5.5, midY+2.75), geometry.Pt(cx, midY-2.75), pal.OnAccent, 2.2)
		canvas.DrawLine(geometry.Pt(cx, midY-2.75), geometry.Pt(cx+5.5, midY+2.75), pal.OnAccent, 2.2)
	} else {
		// Downward chevron when collapsed.
		canvas.DrawLine(geometry.Pt(cx-5.5, midY-2.75), geometry.Pt(cx, midY+2.75), pal.OnAccent, 2.2)
		canvas.DrawLine(geometry.Pt(cx, midY+2.75), geometry.Pt(cx+5.5, midY-2.75), pal.OnAccent, 2.2)
	}
}

// --- Schedule table painter ---

type scheduleTablePainter struct {
	palette paletteSource
}

func (p scheduleTablePainter) PaintHeader(canvas widget.Canvas, bounds geometry.Rect, _ datatable.HeaderPaintState) {
	if bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	canvas.DrawRect(bounds, pal.Tint)
	// Bottom divider matching the active palette.
	canvas.DrawLine(
		geometry.Pt(bounds.Min.X, bounds.Max.Y-1),
		geometry.Pt(bounds.Max.X, bounds.Max.Y-1),
		pal.Line,
		1,
	)
}

func (p scheduleTablePainter) PaintHeaderCell(canvas widget.Canvas, bounds geometry.Rect, hcs datatable.HeaderCellPaintState) {
	if bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	padR := scheduleCellPX
	if hcs.Title == "Balance" {
		padR += 10
	}
	textBounds := geometry.NewRect(
		bounds.Min.X+scheduleCellPX,
		bounds.Min.Y,
		bounds.Width()-scheduleCellPX-padR,
		bounds.Height(),
	)
	canvas.DrawText(hcs.Title, textBounds, 13, pal.Ink, true, hcs.Align)
}

func (p scheduleTablePainter) PaintRow(canvas widget.Canvas, rps datatable.RowPaintState) {
	if rps.Bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	bg := pal.Panel
	if rps.RowIndex%2 == 1 {
		bg = pal.Canvas
	}
	if rps.Hovered && !rps.Disabled {
		bg = pal.Tint
	}
	canvas.DrawRect(rps.Bounds, bg)
	if rps.RowIndex == 0 {
		// Cover datatable's built-in light header divider with the themed line color.
		canvas.DrawLine(
			geometry.Pt(rps.Bounds.Min.X, rps.Bounds.Min.Y+0.5),
			geometry.Pt(rps.Bounds.Max.X, rps.Bounds.Min.Y+0.5),
			pal.Line,
			1.5,
		)
	}
	canvas.DrawLine(
		geometry.Pt(rps.Bounds.Min.X, rps.Bounds.Max.Y-0.5),
		geometry.Pt(rps.Bounds.Max.X, rps.Bounds.Max.Y-0.5),
		pal.Line,
		1,
	)
}

func (p scheduleTablePainter) PaintCell(canvas widget.Canvas, cps datatable.CellPaintState) {
	if cps.Bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	color := pal.Ink
	bold := false
	if cps.ColIndex == 0 {
		color = pal.Muted
	}
	if cps.ColIndex == 1 {
		bold = true
	}
	padR := scheduleCellPX
	if cps.ColIndex == 4 {
		padR += 10
	}
	textBounds := geometry.NewRect(
		cps.Bounds.Min.X+scheduleCellPX,
		cps.Bounds.Min.Y,
		cps.Bounds.Width()-scheduleCellPX-padR,
		cps.Bounds.Height(),
	)
	canvas.DrawText(cps.Value, textBounds, 13, color, bold, cps.Align)
}

func (p scheduleTablePainter) PaintEmptyState(canvas widget.Canvas, bounds geometry.Rect) {
	if bounds.IsEmpty() {
		return
	}
	pal := p.palette()
	canvas.DrawText("No payments to display", bounds, 14, pal.Muted, false, widget.TextAlignCenter)
}

// --- Scrollbar painter ---

type appScrollbarPainter struct {
	palette paletteSource
}

func (p appScrollbarPainter) PaintScrollbar(canvas widget.Canvas, ps scrollview.PaintState) {
	if ps.Bounds.IsEmpty() || !ps.VScrollVisible {
		return
	}
	pal := p.palette()
	thumbColor := pal.Track.WithAlpha(0.55)
	if ps.Hovered {
		thumbColor = pal.Track.WithAlpha(0.8)
	}
	if ps.Dragging {
		thumbColor = pal.Accent.WithAlpha(0.9)
	}
	canvas.DrawRoundRect(ps.VThumbRect, thumbColor, 4)
}

// --- Theme pill switch widget ---

type themeSwitchWidget struct {
	widget.WidgetBase
	palette  paletteSource
	isDark   func() bool
	onToggle func()
	hovered  bool
}

func newThemeSwitchWidget(pal paletteSource, isDark func() bool, onToggle func()) *themeSwitchWidget {
	w := &themeSwitchWidget{
		palette:  pal,
		isDark:   isDark,
		onToggle: onToggle,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *themeSwitchWidget) IsFocusable() bool { return w.IsVisible() && w.IsEnabled() }

func (w *themeSwitchWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	const labelEstimate float32 = 82
	size := c.Constrain(geometry.Sz(labelEstimate+switchGap+switchWidth, 32))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *themeSwitchWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	pal := w.palette()
	dark := w.isDark()
	bounds := w.Bounds()
	midY := bounds.Min.Y + bounds.Height()/2

	pillRect := geometry.NewRect(bounds.Max.X-switchWidth, midY-switchHeight/2, switchWidth, switchHeight)
	labelRect := geometry.NewRect(bounds.Min.X, bounds.Min.Y, bounds.Width()-switchWidth-switchGap, bounds.Height())
	canvas.DrawText("Dark Mode", labelRect, 15, pal.Ink, false, widget.TextAlignRight)

	trackColor := pal.Track
	if dark {
		trackColor = pal.Accent
	}
	if w.hovered {
		if dark {
			trackColor = pal.Hover
		} else {
			trackColor = pal.Track.Lerp(pal.Ink, 0.15)
		}
	}
	canvas.DrawRoundRect(pillRect, trackColor, switchHeight/2)

	travel := switchWidth - switchThumbD - switchInset*2
	thumbX := pillRect.Min.X + switchInset + switchThumbD/2
	if dark {
		thumbX += travel
	}
	thumbColor := widget.ColorWhite
	if dark {
		thumbColor = pal.OnAccent
	}
	canvas.DrawCircle(geometry.Pt(thumbX, midY), switchThumbD/2, thumbColor)

	if w.IsFocused() {
		focusRect := geometry.NewRect(
			pillRect.Min.X-focusRingOffset,
			pillRect.Min.Y-focusRingOffset,
			pillRect.Width()+focusRingOffset*2,
			pillRect.Height()+focusRingOffset*2,
		)
		canvas.StrokeRoundRect(focusRect, pal.Accent, switchHeight/2+focusRingOffset, focusRingWidth)
	}
}

func (w *themeSwitchWidget) Event(ctx widget.Context, e event.Event) bool {
	if !w.IsVisible() || !w.IsEnabled() {
		return false
	}
	switch ev := e.(type) {
	case *event.MouseEvent:
		switch ev.MouseType {
		case event.MouseEnter:
			w.hovered = true
			ctx.SetCursor(widget.CursorPointer)
			w.SetNeedsRedraw(true)
			ctx.InvalidateRect(w.Bounds())
			return true
		case event.MouseLeave:
			w.hovered = false
			ctx.SetCursor(widget.CursorDefault)
			w.SetNeedsRedraw(true)
			ctx.InvalidateRect(w.Bounds())
			return true
		case event.MousePress:
			if ev.Button == event.ButtonLeft {
				ctx.RequestFocus(w)
				if w.onToggle != nil {
					w.onToggle()
				}
				return true
			}
		}
	case *event.KeyEvent:
		if w.IsFocused() && (ev.KeyType == event.KeyPress) && (ev.Key == event.KeySpace || ev.Key == event.KeyEnter) {
			if w.onToggle != nil {
				w.onToggle()
			}
			return true
		}
	}
	return false
}

func (w *themeSwitchWidget) Children() []widget.Widget { return nil }

func (w *themeSwitchWidget) AccessibilityRole() a11y.Role { return a11y.RoleSwitch }
func (w *themeSwitchWidget) AccessibilityLabel() string   { return "Dark Mode" }
func (w *themeSwitchWidget) AccessibilityHint() string    { return "Toggle light and dark theme" }
func (w *themeSwitchWidget) AccessibilityValue() string   { return fmt.Sprintf("%t", w.isDark()) }
func (w *themeSwitchWidget) AccessibilityState() a11y.State {
	checked := a11y.CheckedFalse
	if w.isDark() {
		checked = a11y.CheckedTrue
	}
	return a11y.State{Checked: checked}
}
func (w *themeSwitchWidget) AccessibilityActions() []a11y.Action {
	return []a11y.Action{a11y.ActionClick}
}

// --- Static/dynamic leaf widgets for reference visual fidelity ---

type textLabelWidget struct {
	widget.WidgetBase
	text     func() string
	fontSize float32
	height   float32
	bold     bool
	color    func() widget.Color
	align    widget.TextAlign
}

func newTextLabel(text func() string, fontSize, height float32, bold bool, color func() widget.Color, align widget.TextAlign) *textLabelWidget {
	w := &textLabelWidget{
		text:     text,
		fontSize: fontSize,
		height:   height,
		bold:     bold,
		color:    color,
		align:    align,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *textLabelWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 200
	}
	size := c.Constrain(geometry.Sz(width, w.height))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *textLabelWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	canvas.DrawText(w.text(), w.Bounds(), w.fontSize, w.color(), w.bold, w.align)
}

func (w *textLabelWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *textLabelWidget) Children() []widget.Widget                  { return nil }

// sliderHeaderWidget draws label + optional muted unit hint on the left,
// and an inline accent value on the right.
type sliderHeaderWidget struct {
	widget.WidgetBase
	palette paletteSource
	label   string
	unit    string
	value   func() string
}

func newSliderHeader(pal paletteSource, label, unit string, value func() string) *sliderHeaderWidget {
	w := &sliderHeaderWidget{
		palette: pal,
		label:   label,
		unit:    unit,
		value:   value,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *sliderHeaderWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 300
	}
	size := c.Constrain(geometry.Sz(width, 20))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *sliderHeaderWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	pal := w.palette()
	b := w.Bounds()
	labelW := canvas.MeasureText(w.label, 15, false)
	canvas.DrawText(w.label, geometry.NewRect(b.Min.X, b.Min.Y, labelW+6, b.Height()), 15, pal.Ink, false, widget.TextAlignLeft)
	if w.unit != "" {
		unitX := b.Min.X + labelW + 7
		unitW := canvas.MeasureText(w.unit, 13, false)
		canvas.DrawText(w.unit, geometry.NewRect(unitX, b.Min.Y+1, unitW+6, b.Height()-1), 13, pal.Muted, false, widget.TextAlignLeft)
	}
	canvas.DrawText(w.value(), b, 15, pal.Accent, true, widget.TextAlignRight)
}

func (w *sliderHeaderWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *sliderHeaderWidget) Children() []widget.Widget                  { return nil }

// summaryStripWidget draws the tinted Down Payment % / Loan Amount summary row.
type summaryStripWidget struct {
	widget.WidgetBase
	palette paletteSource
	state   func() *mortgageState
}

func newSummaryStrip(pal paletteSource, st func() *mortgageState) *summaryStripWidget {
	w := &summaryStripWidget{palette: pal, state: st}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *summaryStripWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 400
	}
	size := c.Constrain(geometry.Sz(width, 38))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *summaryStripWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	pal := w.palette()
	st := w.state()
	b := w.Bounds()
	canvas.DrawRoundRect(b, pal.Tint, 9)

	const padX float32 = 12
	const fontSize float32 = 13
	dpLabel := "Down Payment "
	dpVal := formatPercent(downPaymentPercent(st.downPayment, st.propertyValue), 1)
	dpLabelW := canvas.MeasureText(dpLabel, fontSize, false)
	canvas.DrawText(dpLabel, geometry.NewRect(b.Min.X+padX, b.Min.Y, dpLabelW+6, b.Height()), fontSize, pal.Muted, false, widget.TextAlignLeft)
	canvas.DrawText(dpVal, geometry.NewRect(b.Min.X+padX+dpLabelW+4, b.Min.Y, 80, b.Height()), fontSize, pal.Accent, true, widget.TextAlignLeft)

	loanLabel := "Loan Amount "
	loanVal := formatUSD(st.loanAmount)
	loanValW := canvas.MeasureText(loanVal, fontSize, true)
	loanLabelW := canvas.MeasureText(loanLabel, fontSize, false)
	valX := b.Max.X - padX - loanValW
	canvas.DrawText(loanVal, geometry.NewRect(valX-4, b.Min.Y, loanValW+8, b.Height()), fontSize, pal.Accent, true, widget.TextAlignRight)
	canvas.DrawText(loanLabel, geometry.NewRect(valX-loanLabelW-6, b.Min.Y, loanLabelW+8, b.Height()), fontSize, pal.Muted, false, widget.TextAlignRight)
}

func (w *summaryStripWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *summaryStripWidget) Children() []widget.Widget                  { return nil }

// proportionalBarWidget renders the 10px rounded stacked payment breakdown bar.
type proportionalBarWidget struct {
	widget.WidgetBase
	palette paletteSource
	payment func() MortgagePayment
}

func newProportionalBar(pal paletteSource, payment func() MortgagePayment) *proportionalBarWidget {
	w := &proportionalBarWidget{palette: pal, payment: payment}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *proportionalBarWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 400
	}
	size := c.Constrain(geometry.Sz(width, 10))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *proportionalBarWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	pal := w.palette()
	b := w.Bounds()
	r := b.Height() / 2

	// Empty rounded pill track.
	canvas.DrawRoundRect(b, pal.Line, r)

	// Collect non-zero segments so we can paint crisp pill endcaps without
	// relying on nested SDF clip rects across GPU backends.
	var active []breakdownItem
	for _, seg := range breakdownSegments(w.payment(), pal) {
		if seg.Fraction > 0 {
			active = append(active, seg)
		}
	}
	if len(active) == 0 {
		return
	}
	if len(active) == 1 {
		canvas.DrawRoundRect(b, active[0].Color, r)
		return
	}

	midY := b.Min.Y + r
	x := b.Min.X
	for i, seg := range active {
		segW := float32(seg.Fraction) * b.Width()
		if i == len(active)-1 || x+segW > b.Max.X {
			segW = b.Max.X - x
		}
		if segW <= 0 {
			continue
		}
		x1 := x
		x2 := x + segW
		switch i {
		case 0:
			// Clip left rounded cap to the segment so narrow segments cannot bleed right.
			canvas.PushClip(geometry.NewRect(x1, b.Min.Y, segW, b.Height()))
			capW := r
			if capW > segW {
				capW = segW
			}
			canvas.DrawCircle(geometry.Pt(x1+r, midY), r, seg.Color)
			if x2 > x1+capW {
				canvas.DrawRect(geometry.NewRect(x1+capW, b.Min.Y, x2-(x1+capW), b.Height()), seg.Color)
			}
			canvas.PopClip()
		case len(active) - 1:
			// Clip right rounded cap to the segment so narrow segments cannot bleed left.
			canvas.PushClip(geometry.NewRect(x1, b.Min.Y, segW, b.Height()))
			capW := r
			if capW > segW {
				capW = segW
			}
			if x2-capW > x1 {
				canvas.DrawRect(geometry.NewRect(x1, b.Min.Y, (x2-capW)-x1, b.Height()), seg.Color)
			}
			canvas.DrawCircle(geometry.Pt(x2-r, midY), r, seg.Color)
			canvas.PopClip()
		default:
			canvas.DrawRect(geometry.NewRect(x1, b.Min.Y, segW, b.Height()), seg.Color)
		}
		x += segW
	}
}

func (w *proportionalBarWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *proportionalBarWidget) Children() []widget.Widget                  { return nil }

// breakdownRowWidget renders a 37px row with optional 10px color dot, muted
// label left, bold right-aligned ink value, and optional 1px bottom rule.
type breakdownRowWidget struct {
	widget.WidgetBase
	palette   paletteSource
	dotColor  func() (widget.Color, bool)
	label     string
	value     func() string
	separator bool
}

func newSummaryRow(pal paletteSource, dotColor func() (widget.Color, bool), label string, value func() string, separator bool) *breakdownRowWidget {
	w := &breakdownRowWidget{
		palette:   pal,
		dotColor:  dotColor,
		label:     label,
		value:     value,
		separator: separator,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *breakdownRowWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 400
	}
	size := c.Constrain(geometry.Sz(width, 37))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *breakdownRowWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	pal := w.palette()
	b := w.Bounds()
	labelX := b.Min.X
	if w.dotColor != nil {
		if dot, ok := w.dotColor(); ok {
			canvas.DrawCircle(geometry.Pt(b.Min.X+5, b.Min.Y+b.Height()/2), 5, dot)
			labelX += 18
		}
	}
	canvas.DrawText(w.label, geometry.NewRect(labelX, b.Min.Y, b.Max.X-labelX-120, b.Height()), 15, pal.Muted, false, widget.TextAlignLeft)
	canvas.DrawText(w.value(), b, 15, pal.Ink, true, widget.TextAlignRight)
	if w.separator {
		canvas.DrawLine(geometry.Pt(b.Min.X, b.Max.Y-0.5), geometry.Pt(b.Max.X, b.Max.Y-0.5), pal.Line, 1)
	}
}

func (w *breakdownRowWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *breakdownRowWidget) Children() []widget.Widget                  { return nil }

// heroBannerWidget renders the Hero-filled header of the Payment card with the
// Total Monthly Payment readout and optional 136x84 mint house illustration.
type heroBannerWidget struct {
	widget.WidgetBase
	palette   paletteSource
	totalText func() string
	showHouse func() bool
}

func newHeroBanner(pal paletteSource, totalText func() string, showHouse func() bool) *heroBannerWidget {
	w := &heroBannerWidget{
		palette:   pal,
		totalText: totalText,
		showHouse: showHouse,
	}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *heroBannerWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 480
	}
	size := c.Constrain(geometry.Sz(width, 124))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *heroBannerWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	pal := w.palette()
	b := w.Bounds()
	// Match the panel's 18px rounded top corners while keeping the bottom edge
	// square against the breakdown section.
	canvas.DrawRoundRect(b, pal.Hero, panelRadius)
	if b.Height() > panelRadius {
		canvas.DrawRect(geometry.NewRect(b.Min.X, b.Min.Y+panelRadius, b.Width(), b.Height()-panelRadius), pal.Hero)
	}

	tx := b.Min.X + panelPadX
	ty := b.Min.Y + panelPadY
	textW := b.Width() - panelPadX*2
	if w.showHouse != nil && w.showHouse() && b.Width() >= 380 {
		textW -= 148
	}
	canvas.DrawText("Total Monthly Payment", geometry.NewRect(tx, ty, textW, 24), 16, pal.HeroText, true, widget.TextAlignLeft)
	canvas.DrawText(w.totalText(), geometry.NewRect(tx, ty+26, textW, 56), 44, pal.HeroText, true, widget.TextAlignLeft)

	if w.showHouse != nil && w.showHouse() && b.Width() >= 380 {
		drawHouseGlyph(canvas, b.Max.X-panelPadX-136, b.Min.Y+20, pal.HouseOutline, pal.Hero)
	}
}

func (w *heroBannerWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *heroBannerWidget) Children() []widget.Widget                  { return nil }

// drawHouseGlyph draws a simplified vector line-art house matching the Wails
// reference SVG (136x84 viewBox, stroke 1.7px, mint #90E5D1).
func drawHouseGlyph(canvas widget.Canvas, ox, oy float32, stroke, fill widget.Color) {
	pt := func(x, y float32) geometry.Point { return geometry.Pt(ox+x, oy+y) }
	line := func(x1, y1, x2, y2 float32) {
		canvas.DrawLine(pt(x1, y1), pt(x2, y2), stroke, 1.7)
	}

	// Ground line.
	line(4, 75, 132, 75)

	// Main gable body & roof.
	line(26, 75, 26, 39)
	line(26, 39, 55, 12)
	line(55, 12, 84, 39)
	line(84, 39, 84, 75)
	// Roof overhang.
	line(19, 41, 55, 7)
	line(55, 7, 91, 41)

	// Side wing.
	line(55, 7, 89, 7)
	line(89, 7, 116, 41)
	line(116, 41, 91, 41)
	line(109, 41, 109, 75)

	// Door & windows.
	canvas.StrokeRect(geometry.NewRect(ox+43, oy+50, 18, 25), stroke, 1.7)
	canvas.StrokeRect(geometry.NewRect(ox+70, oy+50, 6, 10), stroke, 1.7)
	canvas.StrokeRect(geometry.NewRect(ox+93, oy+50, 8, 10), stroke, 1.7)
	canvas.StrokeCircle(pt(55, 33), 6, stroke, 1.7)

	// Left & right stylized trees (opaque hero fill clears trunk cleanly).
	line(14, 75, 14, 58)
	canvas.DrawCircle(pt(14, 53), 7.5, fill)
	canvas.StrokeCircle(pt(14, 53), 7.5, stroke, 1.7)
	line(120, 75, 120, 56)
	canvas.DrawCircle(pt(120, 50), 9.0, fill)
	canvas.StrokeCircle(pt(120, 50), 9.0, stroke, 1.7)
}

type ruleWidget struct {
	widget.WidgetBase
	palette paletteSource
}

func newRule(pal paletteSource) *ruleWidget {
	w := &ruleWidget{palette: pal}
	w.SetVisible(true)
	w.SetEnabled(true)
	return w
}

func (w *ruleWidget) Layout(_ widget.Context, c geometry.Constraints) geometry.Size {
	width := c.MaxWidth
	if width >= geometry.Infinity {
		width = 300
	}
	size := c.Constrain(geometry.Sz(width, 1))
	w.SetBounds(geometry.FromPointSize(w.Position(), size))
	return size
}

func (w *ruleWidget) Draw(_ widget.Context, canvas widget.Canvas) {
	if !w.IsVisible() {
		return
	}
	b := w.Bounds()
	canvas.DrawLine(geometry.Pt(b.Min.X, b.Min.Y+0.5), geometry.Pt(b.Max.X, b.Min.Y+0.5), w.palette().Line, 1)
}

func (w *ruleWidget) Event(_ widget.Context, _ event.Event) bool { return false }
func (w *ruleWidget) Children() []widget.Widget                  { return nil }

// captureContext intercepts PointerCapturer calls from an inner slider so
// app.Window captures the wrapper instead of the inner widget, allowing the
// wrapper to translate captured window-space pointer coordinates before
// forwarding them to slider.Widget.
type captureContext struct {
	widget.Context
	target    widget.Widget
	base      widget.PointerCapturer
	onCapture func(bool)
}

func (c *captureContext) CapturePointer(_ widget.Widget) {
	if c.onCapture != nil {
		c.onCapture(true)
	}
	c.base.CapturePointer(c.target)
}

func (c *captureContext) ReleasePointer(_ widget.Widget) {
	if c.onCapture != nil {
		c.onCapture(false)
	}
	c.base.ReleasePointer(c.target)
}

// capturedSlider wraps slider.Widget so captured pointer events delivered in
// untranslated window coordinates by app.Window.HandleEvent are mapped back
// into the inner slider's local coordinate space. It also supports an optional
// dynamic upper bound (used by Down Payment to track Property Value).
type capturedSlider struct {
	widget.WidgetBase
	inner     *slider.Widget
	capturing bool

	dynamicMax bool
	getMax     func() float64
	getValue   func() float64
	setValue   func(float64)
	step       float64
}

func newCapturedSlider(opts ...slider.Option) *capturedSlider {
	s := &capturedSlider{inner: slider.New(opts...)}
	s.SetVisible(true)
	s.SetEnabled(true)
	s.inner.SetParent(s)
	return s
}

func newDynamicMaxSlider(painter slider.Painter, getMax, getValue func() float64, setValue func(float64), step float64) *capturedSlider {
	s := &capturedSlider{
		dynamicMax: true,
		getMax:     getMax,
		getValue:   getValue,
		setValue:   setValue,
		step:       step,
	}
	s.SetVisible(true)
	s.SetEnabled(true)
	s.inner = slider.New(
		slider.Min(0),
		slider.Max(1),
		slider.ValueFn(func() float32 {
			maxVal := s.getMax()
			if maxVal <= 0 {
				return 0
			}
			frac := s.getValue() / maxVal
			if frac < 0 {
				frac = 0
			}
			if frac > 1 {
				frac = 1
			}
			return float32(frac)
		}),
		slider.OnChange(func(frac float32) {
			maxVal := s.getMax()
			raw := float64(frac) * maxVal
			snapped := snapToStep(raw, 0, maxVal, s.step)
			s.setValue(snapped)
		}),
		slider.PainterOpt(painter),
		slider.A11yHint("Down Payment"),
	)
	s.inner.SetParent(s)
	return s
}

func snapToStep(val, minVal, maxVal, step float64) float64 {
	if val <= minVal {
		return minVal
	}
	if val >= maxVal {
		return maxVal
	}
	if step <= 0 {
		return val
	}
	snapped := minVal + math.Round((val-minVal)/step)*step
	if snapped < minVal {
		return minVal
	}
	if snapped > maxVal {
		return maxVal
	}
	return snapped
}

func (s *capturedSlider) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(s.inner, ctx, c)
	s.inner.SetBounds(geometry.FromPointSize(geometry.Point{}, size))
	s.SetBounds(geometry.FromPointSize(s.Position(), size))
	return size
}

func (s *capturedSlider) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !s.IsVisible() {
		return
	}
	canvas.PushTransform(s.Bounds().Min)
	widget.StampScreenOrigin(s.inner, canvas)
	s.inner.Draw(ctx, canvas)
	canvas.PopTransform()
}

func (s *capturedSlider) Event(ctx widget.Context, ev event.Event) bool {
	if !s.IsVisible() || !s.IsEnabled() {
		return false
	}
	if s.dynamicMax {
		if ke, ok := ev.(*event.KeyEvent); ok && s.inner.IsFocused() && (ke.KeyType == event.KeyPress || ke.KeyType == event.KeyRepeat) {
			cur := s.getValue()
			maxVal := s.getMax()
			switch ke.Key {
			case event.KeyRight, event.KeyUp:
				s.setValue(snapToStep(cur+s.step, 0, maxVal, s.step))
				return true
			case event.KeyLeft, event.KeyDown:
				s.setValue(snapToStep(cur-s.step, 0, maxVal, s.step))
				return true
			case event.KeyPageUp:
				s.setValue(snapToStep(cur+s.step*10, 0, maxVal, s.step))
				return true
			case event.KeyPageDown:
				s.setValue(snapToStep(cur-s.step*10, 0, maxVal, s.step))
				return true
			case event.KeyHome:
				s.setValue(0)
				return true
			case event.KeyEnd:
				s.setValue(maxVal)
				return true
			}
		}
	}

	innerCtx := ctx
	if pc, ok := ctx.(widget.PointerCapturer); ok {
		innerCtx = &captureContext{
			Context: ctx,
			target:  s,
			base:    pc,
			onCapture: func(active bool) {
				s.capturing = active
			},
		}
	}

	if me, ok := ev.(*event.MouseEvent); ok {
		local := *me
		if s.capturing && (me.MouseType == event.MouseMove || me.MouseType == event.MouseRelease || me.MouseType == event.MousePress) {
			// Captured events arrive in untranslated window coordinates from
			// app.Window.HandleEvent; map back into inner slider coordinates.
			local.Position = me.Position.Sub(s.inner.ScreenOrigin()).Add(s.inner.Bounds().Min)
		} else {
			local.Position = me.Position.Sub(s.Bounds().Min)
		}
		consumed := s.inner.Event(innerCtx, &local)
		if me.MouseType == event.MouseRelease && me.Buttons == 0 {
			s.capturing = false
		}
		return consumed
	}
	return s.inner.Event(innerCtx, ev)
}

func (s *capturedSlider) Children() []widget.Widget { return []widget.Widget{s.inner} }

// panelCardWidget renders a theme-aware opaque panel with 18px corners, 1px
// border, subtle drop shadow, and clipped child content.
type panelCardWidget struct {
	widget.WidgetBase
	palette paletteSource
	child   widget.Widget
}

func newPanelCard(pal paletteSource, child widget.Widget) *panelCardWidget {
	p := &panelCardWidget{palette: pal, child: child}
	p.SetVisible(true)
	p.SetEnabled(true)
	if ps, ok := child.(interface{ SetParent(widget.Widget) }); ok {
		ps.SetParent(p)
	}
	return p
}

func (p *panelCardWidget) Layout(ctx widget.Context, c geometry.Constraints) geometry.Size {
	size := widget.LayoutChild(p.child, ctx, c)
	p.child.(interface{ SetBounds(geometry.Rect) }).SetBounds(geometry.FromPointSize(geometry.Point{}, size))
	result := c.Constrain(size)
	p.SetBounds(geometry.FromPointSize(p.Position(), result))
	return result
}

func (p *panelCardWidget) Draw(ctx widget.Context, canvas widget.Canvas) {
	if !p.IsVisible() {
		return
	}
	pal := p.palette()
	b := p.Bounds()

	// Subtle soft drop shadow (0, 3, blur 8, #081E3208 in Light Mode).
	shadowBase := pal.Shadow
	canvas.DrawRoundRect(b.Expand(4).TranslateXY(0, 4), shadowBase.WithAlpha(shadowBase.A*0.6), panelRadius+4)
	canvas.DrawRoundRect(b.Expand(2).TranslateXY(0, 2.5), shadowBase, panelRadius+2)

	// Panel opaque fill.
	canvas.DrawRoundRect(b, pal.Panel, panelRadius)

	// Clip children to rounded panel corners.
	canvas.PushClipRoundRect(b, panelRadius)
	canvas.PushTransform(b.Min)
	widget.StampScreenOrigin(p.child, canvas)
	widget.DrawChild(p.child, ctx, canvas)
	canvas.PopTransform()
	canvas.PopClip()

	// 1px border on top.
	canvas.StrokeRoundRect(b, pal.Line, panelRadius, 1)
}

func (p *panelCardWidget) Event(ctx widget.Context, e event.Event) bool {
	if !p.IsVisible() || !p.IsEnabled() {
		return false
	}
	if me, ok := e.(*event.MouseEvent); ok {
		local := *me
		local.Position = me.Position.Sub(p.Bounds().Min)
		return p.child.Event(ctx, &local)
	}
	if we, ok := e.(*event.WheelEvent); ok {
		local := *we
		local.Position = we.Position.Sub(p.Bounds().Min)
		return p.child.Event(ctx, &local)
	}
	return p.child.Event(ctx, e)
}

func (p *panelCardWidget) Children() []widget.Widget { return []widget.Widget{p.child} }
