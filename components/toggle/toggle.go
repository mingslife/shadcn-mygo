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
	// Variant picks the surface: Outline adds an input-colored border.
	Variant Variant
	// Size sets the height (32 default, 28 SM, 36 LG).
	Size Size
	// Icon draws a leading SVG (16px, 14 at SM).
	Icon *ui.SVG
	// IconOn replaces Icon while pressed, as the bookmark filling in.
	IconOn *ui.SVG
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

// Base draws the styled toggle without children, for callers building
// their own content (a toggle group's custom item).
func Base(c *ui.Context, on *bool, p Props) ui.Element {
	tk := theme.TokensOf(c)
	h, fs := float32(32), float32(14)
	radius := tk.Radius
	switch p.Size {
	case SizeSM:
		h, fs = 28, 12.8
		radius = min(tk.Radius-2, 12)
	case SizeLG:
		h = 36
	}
	// px-2.5; a leading icon tightens the start (pl-2, pl-1.5 at SM).
	pl := float32(10)
	if p.Icon != nil || p.IconOn != nil {
		pl = 8
		if p.Size == SizeSM {
			pl = 6
		}
	}
	e := ui.ToggleBase(c, on).Height(h).MinWidth(h).
		PaddingStart(pl).PaddingEnd(10).Gap(4).
		Radius(radius).Cursor(ui.CursorPointer).
		FocusRing(false).Transition(transition).
		FontSize(fs).FontWeight(500)
	if p.Title != "" {
		e.Label(p.Title)
	}

	// nova: the label stays foreground; hover and pressed wash muted.
	bg := ui.Transparent
	if e.Hovered() || *on {
		bg = tk.Muted
	}
	if p.Disabled {
		// Disabled already halves the opacity (MyGo auto-dimming); an
		// extra Opacity(0.5) would quarter it.
		e.Disabled(true)
	}
	e.Background(bg).TextColor(tk.Foreground)
	if p.Variant == Outline {
		e.Border(1, tk.Input)
	}
	if !p.Disabled && e.FocusVisible() {
		e.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
	return e
}

// Toggle draws the button toggling *on. Changed reports the flip.
func Toggle(c *ui.Context, on *bool, label string, p Props) ui.Element {
	e := Base(c, on, p)
	icon := p.Icon
	if *on && p.IconOn != nil {
		icon = p.IconOn
	}
	fs, iconSize := float32(14), float32(16)
	if p.Size == SizeSM {
		fs, iconSize = 12.8, 14
	}
	e.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(iconSize)
		}
		if label != "" {
			ui.Text(c, label).SingleLine().FontSize(fs).FontWeight(500)
		}
	})
	return e
}
