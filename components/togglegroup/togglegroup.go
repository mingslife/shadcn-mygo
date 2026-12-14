// Package togglegroup is the shadcn/ui Toggle Group for MyGo: a row (or
// column) of toggles sharing one pressed set, bound to the caller's flags.
package togglegroup

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation lays the toggles out.
type Orientation int

const (
	Horizontal Orientation = iota
	Vertical
)

type Props struct {
	// Orientation lays the items in a row (default) or a column.
	Orientation Orientation
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// Group opens the shared track; build Items inside content.
func Group(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	var g ui.Element
	if p.Orientation == Vertical {
		g = ui.Column(c)
	} else {
		g = ui.Row(c)
	}
	g.Gap(1).Padding(3).Radius(tk.Radius).Background(tk.Muted).Shrink(0)
	g.Children(content)
	return g
}

// Item draws one toggle of the group, pressing with *on.
func Item(c *ui.Context, on *bool, label string, icon *ui.SVG) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.ToggleBase(c, on).Height(28).MinWidth(28).PaddingX(8).Gap(4).
		Radius(tk.Radius - 3).Cursor(ui.CursorPointer).
		FocusRing(false).Transition(transition)
	e.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(16)
		}
		if label != "" {
			ui.Text(c, label).SingleLine().FontSize(14).FontWeight(500)
		}
	})
	fg := tk.MutedForeground
	if *on {
		e.Background(tk.Background).Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.1))
		fg = tk.Foreground
	}
	e.TextColor(fg)
	if e.FocusVisible() {
		e.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
	return e
}
