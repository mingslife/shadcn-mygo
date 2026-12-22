// Package radiogroup is the shadcn/ui RadioGroup for MyGo: circles choosing
// one value into the caller's string, each with a clickable label.
package radiogroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Group opens the group's column with gap 8, items aligned at the start;
// build Items inside content.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).AlignItems(ui.Start).Role(ui.RoleRadioGroup).Shrink(0)
	e.Children(content)
	return e
}

type Props struct {
	// Disabled fades the item and stops it responding.
	Disabled bool
	// Invalid rings the circle with the destructive color, as aria-invalid;
	// a checked circle keeps its primary border.
	Invalid bool
}

// LabelProps composes the text beside the circle, as the docs' Field with
// FieldLabel and FieldDescription.
type LabelProps struct {
	Label string
	// Description is muted helper text under the label.
	Description string
	// Normal weights the label 400, as font-normal on the docs' groups.
	Normal bool
	// Card frames the row as the docs' FieldLabel wrapping a Field: rounded
	// border, hover wash, primary tint when selected, the circle at the
	// trailing edge; clicking anywhere on it selects the item.
	Card bool
}

// Item draws one radio circle with a clickable label beside it, gap 12, as
// the docs' RadioGroupItem with a Label.
func Item(c *ui.Context, selected *string, value, label string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).Gap(12).AlignItems(ui.Center).Shrink(0)
	row.Children(func() {
		circle := Control(c, selected, value, p)
		if label == "" {
			return
		}
		text := ui.Text(c, label).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
		if p.Invalid {
			text.TextColor(tk.Destructive)
		}
		if p.Disabled {
			text.Opacity(0.5)
		} else {
			// Clicking the label chooses the item, as label[for].
			circle.LabelledBy(text)
		}
	})
	return row
}

// ItemWithLabelWeight draws a field-style item with an explicitly weighted
// label.
func ItemWithLabelWeight(c *ui.Context, selected *string, value, label string, p Props, weight int) ui.Element {
	return With(c, selected, value, LabelProps{Label: label, Normal: weight < 500}, p)
}

// With draws the circle beside a label and optional description, as a
// horizontal Field: gap 8, the parts top aligned when a description shows.
// Card makes the whole frame clickable with the circle at its trailing edge.
func With(c *ui.Context, selected *string, value string, lp LabelProps, p Props) ui.Element {
	tk := theme.TokensOf(c)
	if lp.Card {
		return labelCard(c, tk, selected, value, lp, p)
	}
	row := ui.Row(c).Gap(8).Shrink(0)
	if lp.Description != "" {
		row.AlignItems(ui.Start)
	} else {
		row.AlignItems(ui.Center)
	}
	row.Children(func() {
		circle := Control(c, selected, value, p)
		if lp.Description != "" {
			circle.MarginTop(1)
		}
		if lp.Label == "" && lp.Description == "" {
			return
		}
		// The field fades each part once, as data-disabled on the docs' Field:
		// circle 0.5 and text 0.5 — never nested, which would stack to 0.25.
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
			if lp.Label != "" {
				text := ui.Text(c, lp.Label).FontSize(14).FontWeight(weight).
					LineHeight(1.375).TextColor(color)
				if !p.Disabled {
					circle.LabelledBy(text)
				}
			}
			if lp.Description != "" {
				desc := ui.Text(c, lp.Description).FontSize(14).LineHeight(1.5).
					TextColor(tk.MutedForeground)
				circle.DescribedBy(desc)
			}
		})
	})
	return row
}

// labelCard frames the field as the docs' clickable FieldLabel: rounded
// border, hover wash, and a primary tint once selected.
func labelCard(c *ui.Context, tk *theme.Tokens, selected *string, value string, lp LabelProps, p Props) ui.Element {
	on := *selected == value
	bg, border := tk.Background, tk.Border
	if on {
		tint, edge := float32(0.05), float32(0.3)
		if tk.Dark {
			tint, edge = 0.1, 0.2
		}
		bg = theme.Over(tk.Background, tk.Primary.Alpha(tint))
		border = theme.Over(tk.Background, tk.Primary.Alpha(edge))
	}
	card := ui.Row(c).Gap(8).AlignItems(ui.Start).Padding(10).FillWidth().
		Radius(tk.Radius).Border(1, border).Background(bg).Cursor(ui.CursorPointer)
	if p.Disabled {
		card.Cursor(ui.CursorDefault)
	}
	var circle ui.Element
	card.Children(func() {
		col := ui.Column(c).Gap(2).Grow(1).MinWidth(0)
		if p.Disabled {
			col.Opacity(0.5)
		}
		var title, desc ui.Element
		col.Children(func() {
			if lp.Label != "" {
				title = ui.Text(c, lp.Label).FontSize(14).FontWeight(500).
					LineHeight(1.375).TextColor(tk.Foreground)
			}
			if lp.Description != "" {
				desc = ui.Text(c, lp.Description).FontSize(14).LineHeight(1.5).
					TextColor(tk.MutedForeground)
			}
		})
		circle = Control(c, selected, value, p).MarginTop(1)
		if title.Valid() {
			circle.LabelledBy(title)
		}
		if desc.Valid() {
			circle.DescribedBy(desc)
		}
	})
	if !p.Disabled {
		if !on && card.Hovered() {
			card.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
		}
		if circle.FocusVisible() {
			card.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
		}
		card.OnClick(func() { *selected = value })
	}
	return card
}

// Control draws a radio without a built-in label, for custom layouts. Associate
// a visible caption with LabelledBy or provide an accessible Label.
func Control(c *ui.Context, selected *string, value string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	on := *selected == value
	circle := ui.RadioBase(c, selected, value).Size(16, 16).Center().
		Radius(999).Cursor(ui.CursorPointer).FocusRing(false)
	border, bg := tk.Input, ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	if on {
		border, bg = tk.Primary, tk.Primary
	}
	if p.Invalid {
		circle.Invalid(true)
		// aria-invalid rings the circle at rest, as aria-invalid:ring-3; the
		// checked circle keeps its primary border.
		if !on {
			border = tk.Destructive
			if tk.Dark {
				border = tk.Destructive.Alpha(0.5)
			}
		}
		ring := tk.Destructive.Alpha(0.2)
		if tk.Dark {
			ring = tk.Destructive.Alpha(0.4)
		}
		circle.Shadow(0, 0, 0, 3, ring)
	}
	if p.Disabled {
		// Disabled halves the opacity itself; an extra Opacity(0.5) would
		// quarter it.
		circle.Disabled(true)
	}
	circle.Background(bg).Border(1, border)
	if !p.Disabled && circle.FocusVisible() {
		circle.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
	if on {
		circle.Children(func() {
			ui.Box(c).Size(8, 8).Radius(999).Background(tk.PrimaryForeground)
		})
	}
	return circle
}
