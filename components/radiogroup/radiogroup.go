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
}

// Item draws one radio circle with label, selecting value into *selected.
func Item(c *ui.Context, selected *string, value, label string, p Props) ui.Element {
	return ItemWithLabelWeight(c, selected, value, label, p, 500)
}

// ItemWithLabelWeight draws an item with an explicitly styled label.
func ItemWithLabelWeight(c *ui.Context, selected *string, value, label string, p Props, weight int) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).Gap(8).Center().Shrink(0)
	row.Children(func() {
		circle := Control(c, selected, value, p)
		text := ui.Text(c, label).FontSize(14).FontWeight(weight).TextColor(tk.Foreground)
		if p.Disabled {
			text.Opacity(0.5)
		} else {
			// Clicking the label chooses the item, as label[for].
			circle.LabelledBy(text)
		}
	})
	return row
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
	if p.Disabled {
		circle.Disabled(true).Opacity(0.5)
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
