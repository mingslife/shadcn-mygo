// Package button is the shadcn/ui Button for MyGo: six variants and eight
// sizes over the neutral theme, in immediate mode. State lives behind the
// caller's variables; events are per-frame queries on the returned element:
//
//	if button.Button(c, "Save", button.ButtonProps{}).Clicked() { save() }
package button

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/addonmark"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Variant picks the surface, matching shadcn's variant prop.
type Variant int

const (
	Default Variant = iota
	Destructive
	Outline
	Secondary
	Ghost
	Link
)

// Size sets height, padding, font size and icon glyph, matching shadcn's
// size prop. The Icon sizes are square and take no label.
type Size int

const (
	SizeDefault Size = iota
	SizeXS
	SizeSM
	SizeLG
	SizeIcon
	SizeIconXS
	SizeIconSM
	SizeIconLG
)

type ButtonProps struct {
	// Variant picks the surface: Default fills with primary, Destructive with
	// the destructive color, Outline sits on the background with a border,
	// Secondary uses a neutral fill, Ghost and Link have no surface.
	Variant Variant
	// Size sets the height (24, 32, 36 or 40), padding and font size; the
	// Icon sizes are square boxes for a lone icon.
	Size Size
	// Icon draws an SVG at the size's glyph (16px default, 12px for XS),
	// shrinking the padding on its side as shadcn's data-icon rules do.
	Icon *ui.SVG
	// IconEnd places Icon after the label instead of before it.
	IconEnd bool
	// Spinner draws the rotating loading arc in the text color; SpinnerEnd
	// places it after the label.
	Spinner    bool
	SpinnerEnd bool
	// Disabled fades the button to 50% and stops it responding.
	Disabled bool
	// Title names the button for assistive technology; set it for icon-only
	// buttons, which have no label to name them.
	Title string
	// Href opens the url when the button is clicked, as buttonVariants on a
	// plain <a>.
	Href string
}

// Button draws a shadcn button with label and reports events on the returned
// element: Clicked, Hovered, Pressed, Focused.
func Button(c *ui.Context, label string, p ButtonProps) ui.Element {
	return StyleButton(c, ui.ButtonBase(c), label, p)
}

// StyleButton gives b, a button of any kind such as a menu trigger
// (ui.MenuBase), the look of Button with label — the asChild escape hatch.
func StyleButton(c *ui.Context, b ui.Element, label string, p ButtonProps) ui.Element {
	addonmark.Button()
	tk := theme.TokensOf(c)
	m := metricsOf(p.Size)
	start := (p.Icon != nil && !p.IconEnd) || (p.Spinner && !p.SpinnerEnd)
	end := (p.Icon != nil && p.IconEnd) || (p.Spinner && p.SpinnerEnd)
	pl, pr := m.paddingX, m.paddingX
	if start {
		pl = m.iconPadding
	}
	if end {
		pr = m.iconPadding
	}

	b.Height(m.height).Padding(0, pr, 0, pl).Gap(m.gap).Radius(tk.Radius - 2).
		FontSize(m.fontSize).FontWeight(500).
		Cursor(ui.CursorPointer).FocusRing(false).Transition(transition)
	if m.square > 0 {
		// Center the lone icon: ButtonBase does this itself, but StyleButton
		// also dresses plain rows (a collapsible/menu trigger), which start
		// left-aligned.
		b.Width(m.square).Padding(0).Center()
	}
	if p.Title != "" {
		b.Label(p.Title)
	}

	state := stateOf(b)
	if p.Disabled {
		state = rest
		// Disabled already dims by half on its own; turn that off and fade
		// the button as one group, as CSS disabled:opacity-50 does.
		b.Disabled(true).DimDisabled(false).Opacity(0.5)
	}
	bg, border, fg := colors(tk, p.Variant, state)
	b.Background(bg).TextColor(fg)
	if p.Variant == Outline {
		b.Border(1, border)
	}
	if b.Pressed() && !p.Disabled {
		b.Translate(0, 1) // active:translate-y-px
	}
	if p.Href != "" && b.Clicked() {
		c.OpenURL(p.Href)
	}
	if b.FocusVisible() && !p.Disabled {
		// Keyboard focus only, as CSS :focus-visible: a mouse click focuses
		// the button too, but must not ring it.
		ring := tk.Ring.Alpha(0.5)
		if p.Variant == Destructive {
			ring = tk.Destructive.Alpha(0.2)
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
			}
		}
		b.Shadow(0, 0, 0, 3, ring)
		if p.Variant == Outline {
			b.Border(1, tk.Ring)
		}
	}

	slot := func(atEnd bool) {
		if p.Spinner && p.SpinnerEnd == atEnd {
			sp := spinner.Spinner(c)
			sp.FontSize(m.glyph).TextColor(fg)
		} else if p.Icon != nil && p.IconEnd == atEnd {
			ui.Icon(c, p.Icon).FontSize(m.glyph).TextColor(fg)
		}
	}
	b.Children(func() {
		slot(false)
		if label != "" {
			t := ui.Text(c, label).SingleLine()
			if p.Variant == Link {
				t.UnderlineOffset(4)
				if state != rest {
					t.Underline()
				}
			}
		}
		slot(true)
	})
	return b
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

type metrics struct {
	height, paddingX, iconPadding, gap, fontSize, glyph, square float32
}

// metricsOf mirrors nova's cn-button-size-*: default h-8 px-2.5, xs h-6,
// sm h-7, lg h-9; icons square. iconPadding is the has-data-[icon=inline-*]
// side padding (pl-2 / pr-2, xs/sm: 1.5).
func metricsOf(s Size) metrics {
	m := metrics{height: 32, paddingX: 10, iconPadding: 8, gap: 6, fontSize: 14, glyph: 16}
	switch s {
	case SizeXS:
		m = metrics{height: 24, paddingX: 8, iconPadding: 6, gap: 4, fontSize: 12, glyph: 12}
	case SizeSM:
		m = metrics{height: 28, paddingX: 10, iconPadding: 6, gap: 4, fontSize: 12.8, glyph: 14}
	case SizeLG:
		m = metrics{height: 36, paddingX: 10, iconPadding: 8, gap: 6, fontSize: 14, glyph: 16}
	case SizeIcon:
		m = metrics{height: 32, square: 32, gap: 6, fontSize: 14, glyph: 16}
	case SizeIconXS:
		m = metrics{height: 24, square: 24, gap: 4, fontSize: 12, glyph: 12}
	case SizeIconSM:
		m = metrics{height: 28, square: 28, gap: 4, fontSize: 12.8, glyph: 14}
	case SizeIconLG:
		m = metrics{height: 36, square: 36, gap: 6, fontSize: 14, glyph: 16}
	}
	return m
}

type state int

const (
	rest  state = iota
	hover       // shadcn has no separate pressed color; press keeps the hover look
)

func stateOf(e ui.Element) state {
	if e.Hovered() || e.Pressed() {
		return hover
	}
	return rest
}

func colors(tk *theme.Tokens, v Variant, s state) (bg, border, fg ui.Color) {
	page := tk.Background
	switch v {
	case Destructive:
		// nova: bg-destructive/10 text-destructive, hover /20; dark /20, hover /30.
		a := float32(0.1)
		if tk.Dark {
			a = 0.2
		}
		if s == hover {
			a += 0.1
		}
		return theme.Over(page, tk.Destructive.Alpha(a)), ui.Transparent, tk.Destructive
	case Outline:
		bg, border, fg = page, tk.Border, tk.Foreground
		if tk.Dark {
			bg, border = theme.Over(page, tk.Input.Alpha(0.3)), tk.Input
		}
		if s == hover {
			bg = tk.Muted
			if tk.Dark {
				bg = theme.Over(page, tk.Input.Alpha(0.5))
			}
		}
		return bg, border, fg
	case Secondary:
		bg = tk.Secondary
		if s == hover {
			bg = tk.Secondary.MixOklab(tk.Foreground, 0.05)
		}
		return bg, ui.Transparent, tk.SecondaryForeground
	case Ghost:
		if s == hover {
			bg = tk.Muted
			if tk.Dark {
				bg = tk.Muted.Alpha(0.5)
			}
			return bg, ui.Transparent, tk.Foreground
		}
		return ui.Transparent, ui.Transparent, tk.Foreground
	case Link:
		return ui.Transparent, ui.Transparent, tk.Primary
	default:
		bg = tk.Primary
		if s == hover {
			bg = theme.Over(page, tk.Primary.Alpha(0.8))
		}
		return bg, ui.Transparent, tk.PrimaryForeground
	}
}
