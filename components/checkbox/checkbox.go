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
		// Disabled halves the opacity itself.
		e.Disabled(true)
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

// LabelProps composes the text beside the box, as the docs' Field with
// FieldLabel and FieldDescription.
type LabelProps struct {
	Label string
	// Description is muted helper text under the label.
	Description string
	// Normal weights the label 400, as font-normal on the docs' group.
	Normal bool
	// Card frames the row as the docs' FieldLabel wrapping a Field:
	// rounded border, hover wash, primary tint when checked; clicking
	// anywhere on it toggles.
	Card bool
}

// WithLabel draws the box followed by a clickable text label, as an HTML
// label wrapping its input: clicking the text toggles *checked too.
func WithLabel(c *ui.Context, checked *bool, label string, p Props) ui.Element {
	return With(c, checked, LabelProps{Label: label}, p)
}

// With draws the box beside a label and optional description; the label
// click toggles as htmlFor does, and Card makes the whole frame clickable.
func With(c *ui.Context, checked *bool, lp LabelProps, p Props) ui.Element {
	tk := theme.TokensOf(c)
	if lp.Card {
		return labelCard(c, tk, checked, lp, p)
	}
	// Row centers vertically already; no Center() — it would center the
	// pair across the stretched field width too.
	row := ui.Row(c).Gap(8).Shrink(0)
	if lp.Description != "" {
		row.AlignItems(ui.Start)
	}
	row.Children(func() {
		box := Checkbox(c, checked, p)
		if lp.Description != "" {
			box.MarginTop(1)
		}
		// The field fades each part once, as the docs' data-disabled: box
		// 0.5 and label 0.5 — never nested, which would stack to 0.25.
		col := ui.Column(c).Gap(2)
		if p.Disabled {
			col.Opacity(0.5)
		}
		col.Children(func() {
			weight := 500
			if lp.Normal {
				weight = 400
			}
			color := tk.Foreground
			if p.Invalid {
				color = tk.Destructive
			}
			t := ui.Text(c, lp.Label).FontSize(14).FontWeight(weight).
				LineHeight(1.375).TextColor(color)
			if !p.Disabled {
				t.Cursor(ui.CursorPointer).OnClick(func() { *checked = !*checked })
			}
			if lp.Description != "" {
				ui.Text(c, lp.Description).FontSize(14).LineHeight(1.5).
					TextColor(tk.MutedForeground)
			}
		})
	})
	return row
}

// labelCard frames the field as the docs' clickable FieldLabel: rounded
// border, hover wash, and a primary tint once checked.
func labelCard(c *ui.Context, tk *theme.Tokens, checked *bool, lp LabelProps, p Props) ui.Element {
	bg, border := tk.Background, tk.Border
	if *checked {
		tint, edge := 0.05, 0.3
		if tk.Dark {
			tint, edge = 0.1, 0.2
		}
		bg = theme.Over(tk.Background, tk.Primary.Alpha(float32(tint)))
		border = theme.Over(tk.Background, tk.Primary.Alpha(float32(edge)))
	}
	card := ui.Column(c).Padding(10).Radius(tk.Radius).
		Border(1, border).Background(bg).Cursor(ui.CursorPointer)
	if p.Disabled {
		card.Cursor(ui.CursorDefault)
	}
	var box ui.Element
	card.Children(func() {
		row := ui.Row(c).Gap(8).AlignItems(ui.Start).Shrink(0)
		row.Children(func() {
			box = Checkbox(c, checked, p)
			box.MarginTop(1)
			col := ui.Column(c).Gap(2)
			if p.Disabled {
				col.Opacity(0.5)
			}
			col.Children(func() {
				ui.Text(c, lp.Label).FontSize(14).FontWeight(500).
					LineHeight(1.375).TextColor(tk.Foreground)
				if lp.Description != "" {
					ui.Text(c, lp.Description).FontSize(14).LineHeight(1.5).
						TextColor(tk.MutedForeground)
				}
			})
		})
	})
	if !p.Disabled {
		if !*checked && card.Hovered() {
			card.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
		}
		if box.FocusVisible() {
			card.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
		}
		card.OnClick(func() { *checked = !*checked })
	}
	return card
}
