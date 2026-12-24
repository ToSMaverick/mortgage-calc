package main

import (
	"math"
	"slices"
	"testing"

	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/event"
	"github.com/gogpu/ui/geometry"
	"github.com/gogpu/ui/uitest"
	"github.com/gogpu/ui/widget"
)

func TestFormatUSD(t *testing.T) {
	tests := []struct {
		name string
		val  float64
		want string
	}{
		{"zero", 0, "$0.00"},
		{"negative zero", math.Copysign(0, -1), "$0.00"},
		{"ieee754 negative residual", -2.91e-11, "$0.00"},
		{"near-zero negative dust", -0.0049, "$0.00"},
		{"near-zero positive dust", 0.0049, "$0.00"},
		{"non-finite NaN", math.NaN(), "$0.00"},
		{"non-finite Inf", math.Inf(1), "$0.00"},
		{"small positive", 50.5, "$50.50"},
		{"default total monthly", 1712.69, "$1,712.69"},
		{"default property value", 300000, "$300,000.00"},
		{"millions", 2000000, "$2,000,000.00"},
		{"negative real amount", -1234.56, "-$1,234.56"},
		{"rounds to whole dollar", 999.999, "$1,000.00"},
		{"hundreds boundary", 999.99, "$999.99"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatUSD(tc.val); got != tc.want {
				t.Errorf("formatUSD(%v) = %q, want %q", tc.val, got, tc.want)
			}
		})
	}
}

func TestFormatPercent(t *testing.T) {
	tests := []struct {
		name     string
		val      float64
		decimals int
		want     string
	}{
		{"interest rate 3 decimals", 5.5, 3, "5.500%"},
		{"pmi rate 2 decimals", 0.5, 2, "0.50%"},
		{"ltv 1 decimal", 80.0, 1, "80.0%"},
		{"negative zero", math.Copysign(0, -1), 1, "0.0%"},
		{"negative zero dust", -0.0001, 2, "0.00%"},
		{"zero", 0, 1, "0.0%"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatPercent(tc.val, tc.decimals); got != tc.want {
				t.Errorf("formatPercent(%v, %d) = %q, want %q", tc.val, tc.decimals, got, tc.want)
			}
		})
	}
}

func TestFormatLoanTerm(t *testing.T) {
	if got := formatLoanTerm(1); got != "1 year" {
		t.Errorf("formatLoanTerm(1) = %q, want %q", got, "1 year")
	}
	if got := formatLoanTerm(30); got != "30 years" {
		t.Errorf("formatLoanTerm(30) = %q, want %q", got, "30 years")
	}
}

func TestClampDownPaymentAndPercent(t *testing.T) {
	if got := clampDownPayment(70000, 60000); got != 60000 {
		t.Errorf("clampDownPayment(70000, 60000) = %v, want 60000", got)
	}
	if got := clampDownPayment(-5000, 300000); got != 0 {
		t.Errorf("clampDownPayment(-5000, 300000) = %v, want 0", got)
	}
	if got := downPaymentPercent(60000, 300000); math.Abs(got-20.0) > 1e-9 {
		t.Errorf("downPaymentPercent(60000, 300000) = %v, want 20.0", got)
	}
	if got := downPaymentPercent(1000, 0); got != 0 {
		t.Errorf("downPaymentPercent(1000, 0) = %v, want 0", got)
	}
}

func TestBreakdownSegments(t *testing.T) {
	pal := lightPalette()
	payment := MortgagePayment{
		PrincipalInterest: 1362.69,
		PropertyTax:       250,
		HomeInsurance:     100,
		Pmi:               0,
		Hoa:               0,
		TotalMonthly:      1712.69,
	}
	segs := breakdownSegments(payment, pal)
	if len(segs) != 5 {
		t.Fatalf("len(segs) = %d, want 5", len(segs))
	}
	wantLabels := []string{"Principal & Interest", "Property Tax", "Home Insurance", "PMI", "HOA Fee"}
	wantColors := []widget.Color{pal.Accent, pal.Blue, pal.Gold, pal.Purple, pal.Rose}
	var fracSum float64
	for i, seg := range segs {
		if seg.Label != wantLabels[i] {
			t.Errorf("seg[%d].Label = %q, want %q", i, seg.Label, wantLabels[i])
		}
		if seg.Color != wantColors[i] {
			t.Errorf("seg[%d].Color = %+v, want %+v", i, seg.Color, wantColors[i])
		}
		fracSum += seg.Fraction
	}
	if math.Abs(fracSum-1.0) > 1e-9 {
		t.Errorf("sum of fractions = %v, want 1.0", fracSum)
	}
	if segs[3].Fraction != 0 || segs[4].Fraction != 0 {
		t.Errorf("zero amounts should have 0 fraction, got PMI=%v HOA=%v", segs[3].Fraction, segs[4].Fraction)
	}

	// All-zero payment
	zeroSegs := breakdownSegments(MortgagePayment{}, pal)
	for i, seg := range zeroSegs {
		if seg.Fraction != 0 {
			t.Errorf("zeroSegs[%d].Fraction = %v, want 0", i, seg.Fraction)
		}
	}
}

func TestVisibleScheduleCount(t *testing.T) {
	if got := visibleScheduleCount(12, 360); got != 12 {
		t.Errorf("got %d, want 12", got)
	}
	if got := visibleScheduleCount(480, 360); got != 360 {
		t.Errorf("got %d, want 360", got)
	}
	if got := visibleScheduleCount(0, 360); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
	if got := visibleScheduleCount(-5, 360); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestMortgageStateDefaultsAndRecalculate(t *testing.T) {
	st := newMortgageState()
	if got := formatUSD(st.payment.TotalMonthly); got != "$1,712.69" {
		t.Errorf("default TotalMonthly = %s, want $1,712.69", got)
	}
	if got := formatPercent(st.ltv, 1); got != "80.0%" {
		t.Errorf("default LTV = %s, want 80.0%%", got)
	}
	if got := formatUSD(st.totalCost); got != "$490,569.70" {
		t.Errorf("default Total Loan Cost = %s, want $490,569.70", got)
	}
	if got := formatUSD(st.totalInterest); got != "$250,569.70" {
		t.Errorf("default Total Interest = %s, want $250,569.70", got)
	}
	if st.numPayments != 12 {
		t.Errorf("default numPayments = %d, want 12", st.numPayments)
	}
	if st.showAmortization {
		t.Errorf("default showAmortization = true, want false")
	}

	// Lowering Property Value below Down Payment clamps Down Payment.
	st.propertyValue = 50000
	st.recalculate()
	if st.downPayment != 50000 {
		t.Errorf("downPayment after propertyValue drop = %v, want 50000", st.downPayment)
	}
	if st.loanAmount != 0 {
		t.Errorf("loanAmount = %v, want 0", st.loanAmount)
	}
	if got := formatUSD(st.totalInterest); got != "$0.00" {
		t.Errorf("zero loan totalInterest = %s, want $0.00", got)
	}
}

func relativeLuminance(c widget.Color) float64 {
	linearize := func(s float64) float64 {
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(float64(c.R)) + 0.7152*linearize(float64(c.G)) + 0.0722*linearize(float64(c.B))
}

func contrastRatio(fg, bg widget.Color) float64 {
	l1 := relativeLuminance(fg)
	l2 := relativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func TestPaletteWCAGContrast(t *testing.T) {
	for _, tc := range []struct {
		name string
		pal  Palette
	}{
		{"light", lightPalette()},
		{"dark", darkPalette()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			textPairs := []struct {
				label  string
				fg, bg widget.Color
			}{
				{"ink on panel", tc.pal.Ink, tc.pal.Panel},
				{"ink on canvas", tc.pal.Ink, tc.pal.Canvas},
				{"muted on panel", tc.pal.Muted, tc.pal.Panel},
				{"muted on canvas", tc.pal.Muted, tc.pal.Canvas},
				{"muted on tint", tc.pal.Muted, tc.pal.Tint},
				{"accent on panel", tc.pal.Accent, tc.pal.Panel},
				{"accent on tint", tc.pal.Accent, tc.pal.Tint},
				{"onAccent on accent", tc.pal.OnAccent, tc.pal.Accent},
				{"onAccent on hover", tc.pal.OnAccent, tc.pal.Hover},
				{"heroText on hero", tc.pal.HeroText, tc.pal.Hero},
			}
			for _, p := range textPairs {
				ratio := contrastRatio(p.fg, p.bg)
				if ratio < 4.5 {
					t.Errorf("%s contrast = %.2f, want >= 4.50", p.label, ratio)
				}
			}
			controlPairs := []struct {
				label  string
				fg, bg widget.Color
			}{
				{"accent on panel", tc.pal.Accent, tc.pal.Panel},
				{"track on panel", tc.pal.Track, tc.pal.Panel},
				{"blue on panel", tc.pal.Blue, tc.pal.Panel},
				{"gold on panel", tc.pal.Gold, tc.pal.Panel},
				{"purple on panel", tc.pal.Purple, tc.pal.Panel},
				{"rose on panel", tc.pal.Rose, tc.pal.Panel},
			}
			for _, p := range controlPairs {
				ratio := contrastRatio(p.fg, p.bg)
				if ratio < 3.0 {
					t.Errorf("%s control contrast = %.2f, want >= 3.00", p.label, ratio)
				}
			}
		})
	}
}

func TestUIRendersLightDarkCompactAndSchedule(t *testing.T) {
	cases := []struct {
		name      string
		dark      bool
		width     int
		height    int
		schedule  bool
		scrollY   float32
		wantTexts []string
		wantLines int // compact hides house glyph lines
	}{
		{
			name:   "light",
			dark:   false,
			width:  1080,
			height: 780,
			wantTexts: []string{
				"Mortgage Calculator", "Dark Mode", "Loan Information", "Additional Costs",
				"Total Monthly Payment", "$1,712.69", "Monthly Payment Breakdown",
				"$1,362.69", "$250.00", "$100.00", "Loan Statistics",
				"80.0%", "$490,569.70", "$250,569.70", "Show Amortization Schedule",
			},
			wantLines: 20,
		},
		{
			name:      "dark",
			dark:      true,
			width:     1080,
			height:    780,
			wantTexts: []string{"Mortgage Calculator", "$1,712.69", "Show Amortization Schedule"},
			wantLines: 20,
		},
		{
			name:      "compact-light",
			dark:      false,
			width:     900,
			height:    780,
			wantTexts: []string{"Mortgage Calculator", "$1,712.69"},
			wantLines: 0,
		},
		{
			name:     "schedule-light",
			dark:     false,
			width:    1080,
			height:   780,
			schedule: true,
			scrollY:  520,
			wantTexts: []string{
				"Amortization Schedule", "Number of payments", "12",
				"Payment #", "Payment", "Principal", "Interest", "Balance",
				"$239,737.31", "Hide Amortization Schedule",
			},
			wantLines: 20,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui := newMortgageUI(tc.dark, nil, nil)
			if tc.schedule {
				ui.toggleSchedule()
				ui.scrollYSig.Set(tc.scrollY)
			}
			ctx := widget.NewContext()
			ctx.SetWindowSize(geometry.Sz(float32(tc.width), float32(tc.height)))
			canvas := &uitest.MockCanvas{}
			ui.root.Layout(ctx, geometry.Tight(geometry.Sz(float32(tc.width), float32(tc.height))))
			widget.DrawTree(ui.root, ctx, canvas)

			var texts []string
			for _, dt := range canvas.Texts {
				texts = append(texts, dt.Text)
			}
			for _, want := range tc.wantTexts {
				if !slices.Contains(texts, want) {
					t.Errorf("missing expected drawn text %q in %s", want, tc.name)
				}
			}
			if tc.name == "compact-light" && ui.showHouse() {
				t.Errorf("expected house illustration to be hidden at width %d", tc.width)
			}
			if tc.name != "compact-light" && !ui.showHouse() {
				t.Errorf("expected house illustration to be visible at width %d", tc.width)
			}
			if len(canvas.Lines) < tc.wantLines {
				t.Errorf("expected at least %d lines drawn, got %d", tc.wantLines, len(canvas.Lines))
			}
		})
	}
}

func TestUIThemeSwitchAndScheduleInteraction(t *testing.T) {
	ui := newMortgageUI(false, nil, nil)
	ctx := widget.NewContext()
	ui.root.Layout(ctx, geometry.Tight(geometry.Sz(1080, 780)))

	// Left-click the Dark Mode pill switch.
	swCenter := ui.themeSwitch.Bounds().Center()
	press := event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, swCenter, swCenter, 0)
	if !ui.root.Event(ctx, press) {
		t.Fatal("expected themeSwitch click to be consumed")
	}
	if !ui.isDark() {
		t.Fatal("expected dark mode to toggle on")
	}

	// Click back to light mode via Space key while focused.
	space := event.NewKeyEvent(event.KeyPress, event.KeySpace, ' ', 0)
	if !ui.root.Event(ctx, space) {
		t.Fatal("expected Space key to toggle focused themeSwitch")
	}
	if ui.isDark() {
		t.Fatal("expected dark mode to toggle back off")
	}

	// Verify Show Amortization Schedule expands and updates button label.
	ui.toggleSchedule()
	if !ui.state.showAmortization {
		t.Fatal("expected showAmortization to be true")
	}
	if got := ui.btnLabelSig.Get(); got != "Hide Amortization Schedule" {
		t.Fatalf("button label = %q, want %q", got, "Hide Amortization Schedule")
	}
	if got := ui.rowCountSig.Get(); got != 12 {
		t.Fatalf("rowCountSig = %d, want 12", got)
	}
	if !ui.revealSchedule {
		t.Fatal("expected revealSchedule to be set until layout runs")
	}
	ui.root.Layout(ctx, geometry.Tight(geometry.Sz(1080, 780)))
	if ui.revealSchedule {
		t.Fatal("expected revealSchedule to be cleared after layout")
	}
	if got := ui.scrollYSig.Get(); got <= 0 {
		t.Fatalf("expected scrollYSig > 0 to reveal schedule, got %v", got)
	}
}

type stubWindowProvider struct {
	size  geometry.Size
	scale float64
}

func (p *stubWindowProvider) Size() (int, int) {
	return int(p.size.Width), int(p.size.Height)
}
func (p *stubWindowProvider) ScaleFactor() float64 { return p.scale }
func (p *stubWindowProvider) RequestRedraw()       {}

func dragSliderAt(t *testing.T, win *app.Window, s *capturedSlider, frac float32) {
	t.Helper()
	origin := s.inner.ScreenOrigin()
	b := s.inner.Bounds()
	trackLeft := origin.X + sliderHitRadius
	trackRight := origin.X + b.Width() - sliderHitRadius
	y := origin.Y + b.Height()/2
	startX := trackLeft + (trackRight-trackLeft)*0.5
	targetX := trackLeft + (trackRight-trackLeft)*frac

	start := geometry.Pt(startX, y)
	target := geometry.Pt(targetX, y)
	win.HandleEvent(event.NewMouseEvent(event.MousePress, event.ButtonLeft, event.ButtonStateLeft, start, start, 0))
	win.HandleEvent(event.NewMouseEvent(event.MouseMove, event.ButtonNone, event.ButtonStateLeft, target, target, 0))
	win.HandleEvent(event.NewMouseEvent(event.MouseRelease, event.ButtonLeft, 0, target, target, 0))
}

func TestUISliderCaptureDragThroughWindowHandleEvent(t *testing.T) {
	wp := &stubWindowProvider{size: geometry.Sz(1080, 780), scale: 1}
	uiApp := app.New(app.WithWindowProvider(wp))
	ui := newMortgageUI(false, nil, uiApp)
	uiApp.SetRoot(ui.root)

	win := uiApp.Window()
	canvas := &uitest.MockCanvas{}
	win.Frame()
	widget.DrawTree(ui.root, widget.NewContext(), canvas)

	// Left-column Property Value slider: dragging to min/mid/max in window coordinates
	// must track accurately without jumping right by shellLeft + 24.
	dragSliderAt(t, win, ui.propSlider, 0)
	if ui.state.propertyValue != minPropertyValue {
		t.Fatalf("propSlider dragged to 0%% = %v, want %v", ui.state.propertyValue, minPropertyValue)
	}
	dragSliderAt(t, win, ui.propSlider, 0.5)
	midWant := minPropertyValue + (maxPropertyValue-minPropertyValue)*0.5
	if math.Abs(ui.state.propertyValue-midWant) > stepPropertyVal {
		t.Fatalf("propSlider dragged to 50%% = %v, want ~%v", ui.state.propertyValue, midWant)
	}
	dragSliderAt(t, win, ui.propSlider, 1)
	if ui.state.propertyValue != maxPropertyValue {
		t.Fatalf("propSlider dragged to 100%% = %v, want %v", ui.state.propertyValue, maxPropertyValue)
	}

	// Expand Amortization Schedule and redraw so numPaymentsSlider has its scrolled ScreenOrigin.
	ui.toggleSchedule()
	win.Frame()
	widget.DrawTree(ui.root, widget.NewContext(), canvas)

	// numPaymentsSlider must move accurately across [1, 480] and not pin to 480.
	dragSliderAt(t, win, ui.numPaymentsSlider, 0)
	if ui.state.numPayments != minNumPayments {
		t.Fatalf("numPaymentsSlider dragged to 0%% = %d, want %d", ui.state.numPayments, minNumPayments)
	}
	dragSliderAt(t, win, ui.numPaymentsSlider, 0.5)
	if ui.state.numPayments < 235 || ui.state.numPayments > 245 {
		t.Fatalf("numPaymentsSlider dragged to 50%% = %d, want ~240", ui.state.numPayments)
	}
	dragSliderAt(t, win, ui.numPaymentsSlider, 1)
	if ui.state.numPayments != maxNumPayments {
		t.Fatalf("numPaymentsSlider dragged to 100%% = %d, want %d", ui.state.numPayments, maxNumPayments)
	}
}

func TestUIToggleScheduleUpdatesLayoutWithoutResize(t *testing.T) {
	wp := &stubWindowProvider{size: geometry.Sz(1080, 780), scale: 1}
	uiApp := app.New(app.WithWindowProvider(wp))
	ui := newMortgageUI(false, nil, uiApp)
	uiApp.SetRoot(ui.root)

	win := uiApp.Window()
	win.Frame()
	collapsedH := ui.body.Bounds().Height()
	if ui.scheduleCard.IsVisible() {
		t.Fatal("expected scheduleCard hidden initially")
	}

	ui.toggleSchedule()
	win.Frame()
	expandedH := ui.body.Bounds().Height()
	if !ui.scheduleCard.IsVisible() {
		t.Fatal("expected scheduleCard visible after expanding without resize")
	}
	if ui.scheduleCard.Bounds().Height() <= 0 || expandedH <= collapsedH {
		t.Fatalf("expected expanded body height > collapsed height, got expanded=%v collapsed=%v cardH=%v",
			expandedH, collapsedH, ui.scheduleCard.Bounds().Height())
	}

	ui.toggleSchedule()
	win.Frame()
	recollapsedH := ui.body.Bounds().Height()
	if ui.scheduleCard.IsVisible() {
		t.Fatal("expected scheduleCard hidden after collapsing without resize")
	}
	if recollapsedH != collapsedH {
		t.Fatalf("recollapsed body height = %v, want %v", recollapsedH, collapsedH)
	}
}

func TestUIScrollClampingAndReveal(t *testing.T) {
	if got := clampScrollY(-20, 1000, 700); got != 0 {
		t.Errorf("negative offset = %v, want 0", got)
	}
	if got := clampScrollY(150, 1000, 700); got != 150 {
		t.Errorf("in-range offset = %v, want 150", got)
	}
	if got := clampScrollY(999, 1000, 700); got != 300 {
		t.Errorf("over-max offset = %v, want 300", got)
	}
	if got := clampScrollY(50, 500, 700); got != 0 {
		t.Errorf("content shorter than viewport = %v, want 0", got)
	}

	ui := newMortgageUI(false, nil, nil)
	ctx := widget.NewContext()

	// Overscroll while collapsed clamps back to maxScroll (0).
	ui.scrollYSig.Set(9999)
	ui.root.Layout(ctx, geometry.Tight(geometry.Sz(1080, 780)))
	if got := ui.scrollYSig.Get(); got != 0 {
		t.Errorf("collapsed outer scrollYSig = %v, want 0", got)
	}

	// Expanding reveals against computed maxScrollY rather than hardcoded 520.
	ui.toggleSchedule()
	ui.root.Layout(ctx, geometry.Tight(geometry.Sz(1080, 780)))
	expectedMax := ui.body.Bounds().Height() - ui.scrollView.Bounds().Height()
	if expectedMax < 0 {
		expectedMax = 0
	}
	if got := ui.scrollYSig.Get(); got != expectedMax {
		t.Errorf("reveal scrollYSig = %v, want exact maxScrollY %v", got, expectedMax)
	}

	// Shrinking numPayments clamps tableScrollYSig so rows never go blank.
	ui.state.numPayments = 360
	ui.syncRowCount()
	ui.tableScrollYSig.Set(5000)
	ui.state.numPayments = 20
	ui.syncRowCount()
	wantTableMax := float32(20)*scheduleRowHeight - (scheduleTableHeight(20) - scheduleHeader)
	if got := ui.tableScrollYSig.Get(); got != wantTableMax {
		t.Errorf("tableScrollYSig after shrink to 20 = %v, want %v", got, wantTableMax)
	}

	// Shrinking Loan Term below numPayments also clamps tableScrollYSig.
	ui.state.numPayments = 360
	ui.syncRowCount()
	ui.tableScrollYSig.Set(4000)
	ui.state.loanTermYears = 1 // 12 payments total
	ui.onInputsChanged()
	wantTermMax := float32(12)*scheduleRowHeight - (scheduleTableHeight(12) - scheduleHeader)
	if got := ui.tableScrollYSig.Get(); got != wantTermMax {
		t.Errorf("tableScrollYSig after 1-year term = %v, want %v", got, wantTermMax)
	}
}

func TestProportionalBarClipsEndcaps(t *testing.T) {
	bar := newProportionalBar(lightPalette, func() MortgagePayment {
		return MortgagePayment{
			PrincipalInterest: 1,
			PropertyTax:       998,
			Hoa:               1,
		}
	})
	ctx := widget.NewContext()
	bar.Layout(ctx, geometry.Tight(geometry.Sz(200, 10)))
	canvas := &uitest.MockCanvas{}
	bar.Draw(ctx, canvas)

	// Narrow first and last segments (width 0.2px < radius 5px) must each push/pop a clip.
	if len(canvas.Clips) != 2 || canvas.PopClipCount != 2 {
		t.Fatalf("expected 2 clipped endcaps (clips=2, pop=2), got clips=%d pop=%d",
			len(canvas.Clips), canvas.PopClipCount)
	}
	if math.Abs(float64(canvas.Clips[0].Min.X)) > 0.01 || math.Abs(float64(canvas.Clips[0].Width()-0.2)) > 0.01 {
		t.Errorf("left endcap clip = %+v, want Min.X=0 Width=0.2", canvas.Clips[0])
	}
	if math.Abs(float64(canvas.Clips[1].Max.X-200)) > 0.01 || math.Abs(float64(canvas.Clips[1].Width()-0.2)) > 0.01 {
		t.Errorf("right endcap clip = %+v, want Max.X=200 Width=0.2", canvas.Clips[1])
	}
}

func TestHeroBannerRoundsTopCorners(t *testing.T) {
	hero := newHeroBanner(lightPalette, func() string { return "$1,712.69" }, func() bool { return false })
	ctx := widget.NewContext()
	hero.Layout(ctx, geometry.Tight(geometry.Sz(480, 124)))
	canvas := &uitest.MockCanvas{}
	hero.Draw(ctx, canvas)

	if len(canvas.RoundRects) == 0 || canvas.RoundRects[0].Radius != panelRadius {
		t.Fatalf("expected hero rounded rect with radius %v, got %+v", panelRadius, canvas.RoundRects)
	}
	if len(canvas.Rects) == 0 || canvas.Rects[0].Bounds.Min.Y != panelRadius {
		t.Fatalf("expected lower square hero fill starting at Y=%v, got %+v", panelRadius, canvas.Rects)
	}
}
