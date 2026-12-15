// Package checkbox is the shadcn/ui Checkbox for MyGo: a 16×16 box bound
// to the caller's bool, filling with primary and showing a check when on.
package checkbox

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Disabled fades the box to 50% and stops it responding.
	Disabled bool
	// Invalid rings the box with the destructive color, as aria-invalid.
	Invalid bool
	// Title names the box for assistive technology.
	Title string
}

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))

// Checkbox draws a box toggling *checked. Changed reports the flip.
func Checkbox(c *ui.Context, checked *bool, p Props) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.CheckboxBase(c, checked).Size(16, 16).Center().
		Radius(4).Cursor(ui.CursorPointer).
		FocusRing(false).Transition(transition)
	if p.Title != "" {
		e.Label(p.Title)
	}

	border, bg, fg := tk.Input, ui.Transparent, tk.PrimaryForeground
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	if *checked {
		border, bg = tk.Primary, tk.Primary
	}
	if p.Disabled {
		e.Disabled(true).Opacity(0.5)
	}
	e.Background(bg).Border(1, border)

	if !p.Disabled && e.FocusVisible() {
		ring := tk.Ring.Alpha(0.5)
		if p.Invalid {
			ring = tk.Destructive.Alpha(0.2)
			border = tk.Destructive
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
			}
		}
		if !p.Invalid {
			border = tk.Ring
		}
		e.Border(1, border).Shadow(0, 0, 0, 3, ring)
	} else if p.Invalid {
		border = tk.Destructive
		if *checked {
			border = tk.Primary
		}
		e.Border(1, border)
	}

	if *checked {
		e.Children(func() { ui.Icon(c, check).FontSize(14).TextColor(fg) })
	}
	return e
}

// WithLabel draws the box followed by a clickable text label, as an HTML
// label wrapping its input: clicking the text toggles *checked too.
func WithLabel(c *ui.Context, checked *bool, label string, p Props) ui.Element {
	row := ui.Row(c).Gap(8).Center().Cursor(ui.CursorPointer).Shrink(0)
	if p.Disabled {
		row.Opacity(0.5)
	}
	row.Children(func() {
		Checkbox(c, checked, p)
		t := ui.Text(c, label).FontSize(14).FontWeight(500).
			TextColor(theme.TokensOf(c).Foreground)
		if p.Disabled {
			t.Opacity(0.5)
		}
	})
	if !p.Disabled {
		row.OnClick(func() { *checked = !*checked })
	}
	return row
}
