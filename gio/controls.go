package main

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

type rangeSlider struct {
	Value   float64
	Min     float64
	Max     float64
	Step    float64
	drag    gesture.Drag
	hover   gesture.Hover
	hovered bool
	focused bool
	length  float32
}

func (s *rangeSlider) update(gtx layout.Context, minVal, maxVal, step float64) bool {
	s.Min = minVal
	s.Max = maxVal
	s.Step = step
	changed := false

	s.hovered = s.hover.Update(gtx.Source)

	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: s},
			key.Filter{Focus: s, Name: key.NameLeftArrow},
			key.Filter{Focus: s, Name: key.NameRightArrow},
			key.Filter{Focus: s, Name: key.NameUpArrow},
			key.Filter{Focus: s, Name: key.NameDownArrow},
			key.Filter{Focus: s, Name: key.NameHome},
			key.Filter{Focus: s, Name: key.NameEnd},
		)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case key.FocusEvent:
			s.focused = e.Focus
		case key.Event:
			if e.State != key.Press {
				continue
			}
			next := s.Value
			switch e.Name {
			case key.NameLeftArrow, key.NameDownArrow:
				next = s.Value - s.Step
			case key.NameRightArrow, key.NameUpArrow:
				next = s.Value + s.Step
			case key.NameHome:
				next = s.Min
			case key.NameEnd:
				next = s.Max
			}
			next = snapFloat(next, s.Min, s.Max, s.Step)
			if math.Abs(next-s.Value) > 1e-12 {
				s.Value = next
				changed = true
			}
		}
	}

	for {
		e, ok := s.drag.Update(gtx.Metric, gtx.Source, gesture.Horizontal)
		if !ok {
			break
		}
		if e.Kind == pointer.Press {
			gtx.Execute(key.FocusCmd{Tag: s})
		}
		if s.length > 0 && (e.Kind == pointer.Press || e.Kind == pointer.Drag) {
			frac := float64(e.Position.X / s.length)
			if frac < 0 {
				frac = 0
			} else if frac > 1 {
				frac = 1
			}
			next := snapFloat(s.Min+frac*(s.Max-s.Min), s.Min, s.Max, s.Step)
			if math.Abs(next-s.Value) > 1e-12 {
				s.Value = next
				changed = true
			}
		}
	}

	return changed
}

func (s *rangeSlider) layout(gtx layout.Context, pal Palette) layout.Dimensions {
	height := gtx.Dp(24)
	thumbOuter := gtx.Dp(17)
	thumbRadius := thumbOuter / 2
	ringWidth := gtx.Dp(4)
	trackH := gtx.Dp(5)
	trackR := gtx.Dp(3)

	width := gtx.Constraints.Max.X
	if width < thumbOuter*2 {
		width = max(gtx.Constraints.Min.X, thumbOuter*2)
	}
	usable := width - thumbOuter
	s.length = float32(usable)

	size := image.Pt(width, height)
	area := image.Rectangle{Max: size}

	// Register focus, drag, hover, and pointer cursor on the full slider hit
	// area (offsetting drag coordinates to track start without clipping the
	// outer half of the thumb at Min/Max), then pop the clip so the 3dp offset
	// focus ring paints unclipped.
	stack := clip.Rect(area).Push(gtx.Ops)
	event.Op(gtx.Ops, s)
	s.hover.Add(gtx.Ops)
	pointer.CursorPointer.Add(gtx.Ops)
	trans := op.Offset(image.Pt(thumbRadius, 0)).Push(gtx.Ops)
	s.drag.Add(gtx.Ops)
	trans.Pop()
	stack.Pop()

	// Compute fraction.
	var frac float64
	if s.Max > s.Min {
		frac = (s.Value - s.Min) / (s.Max - s.Min)
		if frac < 0 {
			frac = 0
		} else if frac > 1 {
			frac = 1
		}
	}
	thumbX := thumbRadius + int(math.Round(frac*float64(usable)))
	cy := height / 2

	// Focus ring.
	if s.focused {
		drawFocusRing(gtx, area, gtx.Dp(6), pal.Accent)
	}

	// Inactive track.
	trackTop := cy - trackH/2
	trackRect := image.Rect(thumbRadius, trackTop, thumbRadius+usable, trackTop+trackH)
	paint.FillShape(gtx.Ops, pal.Track, clip.UniformRRect(trackRect, trackR).Op(gtx.Ops))

	// Active filled track.
	if thumbX > thumbRadius {
		fillRect := image.Rect(thumbRadius, trackTop, thumbX, trackTop+trackH)
		paint.FillShape(gtx.Ops, pal.Accent, clip.UniformRRect(fillRect, trackR).Op(gtx.Ops))
	}

	// Subtle thumb shadow.
	shadowOff := gtx.Dp(1)
	shadowRect := image.Rect(
		thumbX-thumbRadius, cy-thumbRadius+shadowOff,
		thumbX-thumbRadius+thumbOuter, cy-thumbRadius+thumbOuter+shadowOff,
	)
	paint.FillShape(gtx.Ops, pal.ThumbShadow, clip.Ellipse(shadowRect).Op(gtx.Ops))

	// Thumb outer ring (accent or hover).
	ringColor := pal.Accent
	if s.hovered || s.drag.Dragging() {
		ringColor = pal.Hover
	}
	outerRect := image.Rect(
		thumbX-thumbRadius, cy-thumbRadius,
		thumbX-thumbRadius+thumbOuter, cy-thumbRadius+thumbOuter,
	)
	paint.FillShape(gtx.Ops, ringColor, clip.Ellipse(outerRect).Op(gtx.Ops))

	// Thumb inner fill (panel color, leaving 4dp ring).
	innerRect := image.Rect(
		outerRect.Min.X+ringWidth, outerRect.Min.Y+ringWidth,
		outerRect.Max.X-ringWidth, outerRect.Max.Y-ringWidth,
	)
	paint.FillShape(gtx.Ops, pal.Panel, clip.Ellipse(innerRect).Op(gtx.Ops))

	return layout.Dimensions{Size: size}
}

type pillToggle struct {
	value   bool
	click   gesture.Click
	focused bool
}

func (t *pillToggle) update(gtx layout.Context) bool {
	changed := false

	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: t},
			key.Filter{Focus: t, Name: key.NameSpace},
			key.Filter{Focus: t, Name: key.NameReturn},
			key.Filter{Focus: t, Name: key.NameEnter},
		)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case key.FocusEvent:
			t.focused = e.Focus
		case key.Event:
			if e.State == key.Press {
				t.value = !t.value
				changed = true
			}
		}
	}

	for {
		e, ok := t.click.Update(gtx.Source)
		if !ok {
			break
		}
		if e.Kind == gesture.KindClick {
			t.value = !t.value
			gtx.Execute(key.FocusCmd{Tag: t})
			changed = true
		}
	}

	return changed
}

func (t *pillToggle) layout(gtx layout.Context, th *material.Theme, pal Palette, label string) layout.Dimensions {
	pillW := gtx.Dp(42)
	pillH := gtx.Dp(24)
	inset := gtx.Dp(3)
	thumbD := gtx.Dp(18)
	gap := gtx.Dp(12)

	// Measure label with zero min constraints so it hugs its text.
	lblGtx := gtx
	lblGtx.Constraints.Min = image.Point{}
	macro := op.Record(gtx.Ops)
	lbl := styledLabel(th, label, unit.Sp(15), font.Medium, pal.Ink)
	lbl.LineHeight = unit.Sp(18)
	lblDims := lbl.Layout(lblGtx)
	lblCall := macro.Stop()

	totalW := lblDims.Size.X + gap + pillW
	totalH := max(lblDims.Size.Y, pillH)
	size := image.Pt(totalW, totalH)

	// Scope clip to input registration so the 3dp offset focus ring paints unclipped.
	stack := clip.Rect{Max: size}.Push(gtx.Ops)
	event.Op(gtx.Ops, t)
	t.click.Add(gtx.Ops)
	pointer.CursorPointer.Add(gtx.Ops)
	stack.Pop()

	// Draw label vertically centered.
	lblY := (totalH - lblDims.Size.Y) / 2
	lblTrans := op.Offset(image.Pt(0, lblY)).Push(gtx.Ops)
	lblCall.Add(gtx.Ops)
	lblTrans.Pop()

	// Draw pill at right.
	pillX := lblDims.Size.X + gap
	pillY := (totalH - pillH) / 2
	pillRect := image.Rect(pillX, pillY, pillX+pillW, pillY+pillH)

	if t.focused {
		drawFocusRing(gtx, pillRect, pillH/2+gtx.Dp(3), pal.Accent)
	}

	trackColor := pal.Muted
	if t.value {
		trackColor = pal.Accent
		if t.click.Hovered() {
			trackColor = pal.Hover
		}
	}
	paint.FillShape(gtx.Ops, trackColor, clip.UniformRRect(pillRect, pillH/2).Op(gtx.Ops))

	thumbX := pillRect.Min.X + inset
	if t.value {
		thumbX += gtx.Dp(18)
	}
	thumbRect := image.Rect(thumbX, pillRect.Min.Y+inset, thumbX+thumbD, pillRect.Min.Y+inset+thumbD)
	paint.FillShape(gtx.Ops, pal.OnAccent, clip.Ellipse(thumbRect).Op(gtx.Ops))

	return layout.Dimensions{Size: size}
}

type accentButton struct {
	click   gesture.Click
	focused bool
}

func (b *accentButton) update(gtx layout.Context) bool {
	clicked := false

	for {
		ev, ok := gtx.Event(
			key.FocusFilter{Target: b},
			key.Filter{Focus: b, Name: key.NameSpace},
			key.Filter{Focus: b, Name: key.NameReturn},
			key.Filter{Focus: b, Name: key.NameEnter},
		)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case key.FocusEvent:
			b.focused = e.Focus
		case key.Event:
			if e.State == key.Press {
				clicked = true
			}
		}
	}

	for {
		e, ok := b.click.Update(gtx.Source)
		if !ok {
			break
		}
		if e.Kind == gesture.KindClick {
			gtx.Execute(key.FocusCmd{Tag: b})
			clicked = true
		}
	}

	return clicked
}

func (b *accentButton) layout(gtx layout.Context, th *material.Theme, pal Palette, label string, expanded bool) layout.Dimensions {
	height := gtx.Dp(44)
	radius := gtx.Dp(10)
	width := gtx.Constraints.Max.X
	if width < gtx.Constraints.Min.X {
		width = gtx.Constraints.Min.X
	}
	size := image.Pt(width, height)
	rect := image.Rectangle{Max: size}

	// Scope clip to input registration so the 3dp offset focus ring paints unclipped.
	stack := clip.Rect(rect).Push(gtx.Ops)
	event.Op(gtx.Ops, b)
	b.click.Add(gtx.Ops)
	pointer.CursorPointer.Add(gtx.Ops)
	stack.Pop()

	if b.focused {
		drawFocusRing(gtx, rect, radius+gtx.Dp(3), pal.Accent)
	}

	bg := pal.Accent
	if b.click.Hovered() {
		bg = pal.Hover
	}
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(rect, radius).Op(gtx.Ops))

	// Measure label + chevron with zero min constraints so both center cleanly.
	lblGtx := gtx
	lblGtx.Constraints.Min = image.Point{}
	macro := op.Record(gtx.Ops)
	lbl := styledLabel(th, label, unit.Sp(15), font.Bold, pal.OnAccent)
	lbl.LineHeight = unit.Sp(18)
	lblDims := lbl.Layout(lblGtx)
	lblCall := macro.Stop()

	chevSize := gtx.Dp(14)
	gap := gtx.Dp(10)
	contentW := lblDims.Size.X + gap + chevSize
	startX := (width - contentW) / 2
	lblY := (height - lblDims.Size.Y) / 2

	lblTrans := op.Offset(image.Pt(startX, lblY)).Push(gtx.Ops)
	lblCall.Add(gtx.Ops)
	lblTrans.Pop()

	chevX := startX + lblDims.Size.X + gap
	chevY := (height - chevSize) / 2
	chevTrans := op.Offset(image.Pt(chevX, chevY)).Push(gtx.Ops)
	drawChevron(gtx, chevSize, pal.OnAccent, expanded)
	chevTrans.Pop()

	return layout.Dimensions{Size: size}
}

func drawChevron(gtx layout.Context, size int, c color.NRGBA, up bool) {
	s := float32(size)
	var p clip.Path
	p.Begin(gtx.Ops)
	if up {
		p.MoveTo(f32.Pt(s*0.18, s*0.68))
		p.LineTo(f32.Pt(s*0.50, s*0.32))
		p.LineTo(f32.Pt(s*0.82, s*0.68))
	} else {
		p.MoveTo(f32.Pt(s*0.18, s*0.32))
		p.LineTo(f32.Pt(s*0.50, s*0.68))
		p.LineTo(f32.Pt(s*0.82, s*0.32))
	}
	strokeWidth := float32(gtx.Dp(2))
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: strokeWidth}.Op())
}

func drawFocusRing(gtx layout.Context, target image.Rectangle, radius int, c color.NRGBA) {
	offset := gtx.Dp(3)
	ringRect := image.Rect(
		target.Min.X-offset, target.Min.Y-offset,
		target.Max.X+offset, target.Max.Y+offset,
	)
	strokeWidth := float32(gtx.Dp(3))
	rr := clip.UniformRRect(ringRect, radius)
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: rr.Path(gtx.Ops), Width: strokeWidth}.Op())
}

func drawPanel(gtx layout.Context, pal Palette, radiusDp unit.Dp, content layout.Widget) layout.Dimensions {
	r := gtx.Dp(radiusDp)
	borderW := float32(gtx.Dp(1))

	var dims layout.Dimensions
	return layout.Stack{}.Layout(gtx,
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min
			// Soft drop shadow (0, 3, blur approximation).
			shRect := image.Rect(-gtx.Dp(1), gtx.Dp(2), size.X+gtx.Dp(1), size.Y+gtx.Dp(5))
			paint.FillShape(gtx.Ops, pal.Shadow, clip.UniformRRect(shRect, r+gtx.Dp(1)).Op(gtx.Ops))

			rect := image.Rectangle{Max: size}
			paint.FillShape(gtx.Ops, pal.Panel, clip.UniformRRect(rect, r).Op(gtx.Ops))
			return layout.Dimensions{Size: size}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			dims = content(gtx)
			return dims
		}),
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := dims.Size
			if size.X == 0 || size.Y == 0 {
				size = gtx.Constraints.Min
			}
			rect := image.Rectangle{Max: size}
			paint.FillShape(gtx.Ops, pal.Line, clip.Stroke{
				Path:  clip.UniformRRect(rect, r).Path(gtx.Ops),
				Width: borderW,
			}.Op())
			return layout.Dimensions{Size: size}
		}),
	)
}

func drawBreakdownBar(gtx layout.Context, pal Palette, segs []breakdownItem) layout.Dimensions {
	h := gtx.Dp(10)
	r := gtx.Dp(5)
	w := gtx.Constraints.Max.X
	if w < 1 {
		return layout.Dimensions{}
	}
	rect := image.Rect(0, 0, w, h)
	defer clip.UniformRRect(rect, r).Push(gtx.Ops).Pop()

	// Empty track background.
	paint.Fill(gtx.Ops, pal.Line)

	x := 0
	var activeCount int
	for _, seg := range segs {
		if seg.Fraction > 0 {
			activeCount++
		}
	}
	seen := 0
	for _, seg := range segs {
		if seg.Fraction <= 0 {
			continue
		}
		seen++
		segW := int(math.Round(seg.Fraction * float64(w)))
		if seen == activeCount {
			segW = w - x
		}
		if segW <= 0 {
			continue
		}
		segRect := image.Rect(x, 0, x+segW, h)
		paint.FillShape(gtx.Ops, seg.Color, clip.Rect(segRect).Op())
		x += segW
	}
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func drawHouseIllustration(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	scale := float32(gtx.Dp(1))
	pt := func(x, y float32) f32.Point {
		return f32.Pt(x*scale, y*scale)
	}
	sw := 1.7 * scale

	var p clip.Path
	p.Begin(gtx.Ops)
	// Ground line.
	p.MoveTo(pt(4, 75))
	p.LineTo(pt(132, 75))
	// Main gable walls.
	p.MoveTo(pt(26, 75))
	p.LineTo(pt(26, 39))
	p.LineTo(pt(55, 12))
	p.LineTo(pt(84, 39))
	p.LineTo(pt(84, 75))
	// Front roof overhang.
	p.MoveTo(pt(19, 41))
	p.LineTo(pt(55, 7))
	p.LineTo(pt(91, 41))
	// Side roof & wall.
	p.MoveTo(pt(55, 7))
	p.LineTo(pt(89, 7))
	p.LineTo(pt(116, 41))
	p.LineTo(pt(91, 41))
	p.MoveTo(pt(109, 41))
	p.LineTo(pt(109, 75))
	// Door.
	p.MoveTo(pt(43, 75))
	p.LineTo(pt(43, 50))
	p.LineTo(pt(61, 50))
	p.LineTo(pt(61, 75))
	// Front window.
	p.MoveTo(pt(70, 50))
	p.LineTo(pt(76, 50))
	p.LineTo(pt(76, 60))
	p.LineTo(pt(70, 60))
	p.Close()
	// Side window.
	p.MoveTo(pt(93, 50))
	p.LineTo(pt(101, 50))
	p.LineTo(pt(101, 60))
	p.LineTo(pt(93, 60))
	p.Close()
	// Left tree trunk & canopy.
	p.MoveTo(pt(14, 75))
	p.LineTo(pt(14, 58))
	p.MoveTo(pt(14, 66))
	p.CubeTo(pt(1, 66), pt(9, 43), pt(14, 43))
	p.CubeTo(pt(19, 43), pt(27, 66), pt(14, 66))
	// Right tree trunk & canopy.
	p.MoveTo(pt(120, 75))
	p.LineTo(pt(120, 55))
	p.MoveTo(pt(120, 66))
	p.CubeTo(pt(105, 66), pt(115, 40), pt(120, 40))
	p.CubeTo(pt(125, 40), pt(135, 66), pt(120, 66))

	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: sw}.Op())

	// Gable circular window (cx=55, cy=33, r=6).
	circleRect := image.Rect(
		int(math.Round(float64(49*scale))),
		int(math.Round(float64(27*scale))),
		int(math.Round(float64(61*scale))),
		int(math.Round(float64(39*scale))),
	)
	paint.FillShape(gtx.Ops, c, clip.Stroke{
		Path:  clip.Ellipse(circleRect).Path(gtx.Ops),
		Width: sw,
	}.Op())

	return layout.Dimensions{Size: image.Pt(gtx.Dp(136), gtx.Dp(84))}
}

func styledLabel(th *material.Theme, txt string, size unit.Sp, weight font.Weight, c color.NRGBA) material.LabelStyle {
	lbl := material.Label(th, size, txt)
	lbl.Font.Weight = weight
	lbl.Color = c
	lbl.LineHeight = size * 1.42
	lbl.Alignment = text.Start
	return lbl
}

func drawHorizontalRule(gtx layout.Context, c color.NRGBA) layout.Dimensions {
	h := max(gtx.Dp(1), 1)
	w := gtx.Constraints.Max.X
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: image.Pt(w, h)}.Op())
	return layout.Dimensions{Size: image.Pt(w, h)}
}

func drawColorDot(gtx layout.Context, c color.NRGBA, diameterDp unit.Dp) layout.Dimensions {
	d := gtx.Dp(diameterDp)
	paint.FillShape(gtx.Ops, c, clip.Ellipse(image.Rect(0, 0, d, d)).Op(gtx.Ops))
	return layout.Dimensions{Size: image.Pt(d, d)}
}
