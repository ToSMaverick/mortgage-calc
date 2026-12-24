# Wails desktop visual design reference

Use these default-loan views for the 80–95% visual parity target in
[ADR 0002](adr/0002-wails-visual-design-reference.md). Match the
[glossary](../GLOSSARY.md), hierarchy, spacing and interaction states before
tuning platform-specific details. All dimensions below are logical pixels.

## Light Mode

![Light Mode showing the default $1,712.69 Total Monthly Payment](design-reference/wails-light.png)

## Dark Mode

![Dark Mode with the same loan and payment breakdown](design-reference/wails-dark.png)

## Color

| Role | Light | Dark |
| --- | --- | --- |
| Canvas and even table rows | `#F2F6F8` | `#0F1821` |
| Panel and odd rows | `#FFFFFF` | `#192631` |
| Ink | `#162C38` | `#F0F6FA` |
| Muted text | `#506471` | `#B6C7D2` |
| Borders and dividers | `#DBE4E9` | `#334551` |
| Summary, table header and row hover | `#E6F4F1` | `#213E42` |
| Accent and Principal & Interest | `#006D62` | `#62E0C6` |
| Button and thumb hover | `#00564F` | `#91EFDA` |
| Button text and switch thumb | `#FFFFFF` | `#092E2C` |
| Inactive slider track | `#84939F` | `#728798` |
| Payment hero | `#074E4B` | `#105955` |
| Property Tax | `#396AC5` | `#86AFFF` |
| Home Insurance | `#AE670C` | `#F3B85E` |
| PMI | `#8453B6` | `#C89AFA` |
| HOA Fee | `#BC4863` | `#FA91AA` |

Keep hero text white (`#FFFFFF`) and house outline mint (`#90E5D1`).
Use opaque fills. Maintain at least 4.5:1 for text and 3:1 for controls
against their surfaces. Repeat the bar data in text for color independence.

## Window and type

- Start at 1080 × 780, minimum 820 × 600. Center a shell up to 1200 wide
  with 28 side and 24 bottom padding. Keep the 72-high header pinned to the
  canvas. When using a macOS inset title bar, offset the title 78 from the
  shell content edge to clear the window controls and keep interactive header
  controls excluded from window dragging. Standard native title-bar windows
  can align the title directly with the left column.
- Use two equal columns with 20 gaps. Place inputs on the left and stack
  payment and statistics on the right. Align their bottom edges. Panels use
  18 corners, a 1 border, 20 vertical and 24 horizontal padding and a subtle
  shadow (0, 3, blur 8, `#081E3208`). At widths up to 950, reduce shell and
  content side padding to 16 and omit the house. Allow vertical scrolling.
- Use the platform sans (SF on macOS, Segoe UI on Windows). Body 15/22
  weight 500, unit hints and summary 13/22, section headings 18/24 weight
  650, title 23/22 weight 700. Use tabular digits, right-align row values
  at weight 650 and format USD with grouping and two decimal places.

## Components

1. **Header.** Start in the system appearance. Put Dark Mode at right with a
   12 gap to a 42 × 24 pill. Use muted off, accent on, an 18 circular thumb
   inset 3 and 18 horizontal travel. Match the window background to the canvas.
2. **Loan Information and Additional Costs.** Follow the pictured order.
   Pair each label with an inline accent value. Use three decimals for
   Interest Rate, two for PMI Rate and one for Down Payment percentage and
   LTV. Show the Down Payment percentage and Loan Amount in a tinted strip
   with 9 corners and 9 × 12 padding. Separate the groups with a 1 rule and
   16 top padding. Keep at least 10 between controls.
3. **Sliders.** Use a 24-high target, 5 rounded track and 17 circular panel
   thumb with a 4 accent ring and shadow (0, 1, blur 3, `#081E3233`). Fill
   from the minimum to the current value in accent. Keep keyboard operation
   and a 3 accent focus outline offset 3 on interactive controls.
4. **Total Monthly Payment.** Fill the top of the right panel with the hero
   color, padding 20 × 24. Stack a 16/24 weight 550 label above a 44/54
   weight 700 amount. The decorative 136 × 84 house is optional and may be
   simplified or omitted in native toolkits.
5. **Monthly Payment Breakdown.** Place a 10-high rounded bar 14 below the
   heading. Divide its width by unrounded monthly amounts in row order.
   Zero amounts take no width. For an all-zero payment show only the empty
   track. Keep all five 37-high rows with 10 color dots, muted labels,
   ink values and 1 separators.
6. **Loan Statistics.** Repeat the row layout without dots for Loan-to-Value
   (LTV), Total Loan Cost and Total Interest. Below a 16 gap use a full-width
   44-high accent button with 10 corners and a directional chevron.
7. **Amortization Schedule.** On expansion reveal the full-width panel 20
   below the columns. Pair its heading with a 288-wide payment count slider
   (1–480, initially 12). Leave 16 before the scrolling table. Cap the viewport
   at 360 with a sticky header, alternating rows and 9 × 14 cell padding.
   Left-align Payment # and right-align Payment, Principal, Interest and Balance.

## Parity scope for native implementations

- **Mandatory parity:** Light and Dark color tokens, WCAG AA+ contrast
  thresholds, canonical glossary labels, two-column layout and card
  hierarchy, typography scale and tabular right-aligned figures, proportional
  monthly breakdown bar, styled slider/toggle/button/schedule states, and
  keyboard/focus accessibility.
- **Optional embellishments:** The decorative house illustration (may be
  simplified or omitted), soft panel/thumb drop shadows, and the macOS inset
  title-bar offset (only when using an inset title bar).

## Known implementation pitfalls

Check these recurring issues when adding or updating a Framework Implementation:

- [ ] **macOS inset title-bar dragging.** Scope window dragging strictly to
  primary-button drags that start inside the header bounds (without overflowing
  into content below) and outside interactive header controls such as the Dark
  Mode toggle and its label. Avoid unscoped drag rects or full-width native drag
  strips (for example `InvisibleTitleBarHeight` or
  `app_owns_titlebar_drag: false`) that swallow clicks or start window drags on
  non-primary mouse buttons. Keep drag regions non-focusable where the toolkit
  supports it.
- [ ] **Negative-zero (`$-0.00`) currency dust.** Normalize amounts where
  `abs < 0.005` to `0.0` before formatting USD, and apply a `Signbit` guard
  (such as `math.Signbit` in Go) where parsing or formatting handles signed
  floats, so live `-0` input and IEEE-754 residuals (such as `-2.91e-11` at a
  `0%` Interest Rate) never render as `$-0.00`. Back this with a unit test
  covering `0%` Interest Rate and tiny negative residuals.
