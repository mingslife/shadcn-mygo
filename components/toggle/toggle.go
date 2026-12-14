// Package toggle is the shadcn/ui Toggle for MyGo: a pressable button that
// stays pressed, bound to the caller's bool.
package toggle

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Variant int

const (
	Default Variant = iota
	Outline
)

type Size int

const (
	SizeDefault Size = iota
	SizeSM
	SizeLG
)

type Props struct {
	// Variant picks the surface: Outline adds a border.
	Variant Variant
	// Size sets the height (36 default, 32 SM, 40 LG).
	Size Size
	// Icon draws a leading 16px SVG.
	Icon *ui.SVG
	// Disabled fades the toggle and stops it responding.
	Disabled bool
	// Title names the toggle for assistive technology.
	Title string
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// Toggle draws the button toggling *on. Changed reports the flip.
func Toggle(c *ui.Context, on *bool, label string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	h, px := float32(36), float32(8)
	switch p.Size {
	case SizeSM:
		h, px = 32, 6
	case SizeLG:
		h, px = 40, 10
	}
	e := ui.ToggleBase(c, on).Height(h).MinWidth(h).PaddingX(px).Gap(4).
		Radius(tk.Radius - 2).Cursor(ui.CursorPointer).
		FocusRing(false).Transition(transition)
	if p.Title != "" {
		e.Label(p.Title)
	}

	fg := tk.MutedForeground
	bg := ui.Transparent
	if e.Hovered() || *on {
		bg, fg = tk.Accent, tk.AccentForeground
	}
	if p.Disabled {
		e.Disabled(true).Opacity(0.5)
	}
	e.Background(bg).TextColor(fg)
	if p.Variant == Outline {
		e.Border(1, tk.Border)
	}
	if !p.Disabled && e.FocusVisible() {
		e.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}

	e.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16)
		}
		if label != "" {
			ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500)
		}
	})
	return e
}
