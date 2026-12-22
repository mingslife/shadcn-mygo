// Package radiogroup is the shadcn/ui RadioGroup for MyGo: circles choosing
// one value into the caller's string signal, each with a clickable label.
package radiogroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Group opens the group's column with gap 8, items aligned at the start;
// build Items inside content.
func Group(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(8), s.Align(s.Start), s.NoShrink(true)).Role(ui.RoleRadioGroup)
	e.Children(content)
	return e
}

type Props struct {
	// Disabled fades the item and stops it responding.
	Disabled bool
}

// Item draws one radio circle with label, selecting value into selected.
func Item(selected *ui.Signal[string], value, label string, p Props) ui.Element {
	return ItemWithLabelWeight(selected, value, label, p, 500)
}

// ItemWithLabelWeight draws an item with an explicitly styled label.
func ItemWithLabelWeight(selected *ui.Signal[string], value, label string, p Props, weight int) ui.Element {
	row := ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	row.Children(func() {
		circle := Control(selected, value, p)
		textAttrs := []s.Attr{
			s.FontSize(14),
			s.FontWeight(s.Weight(weight)),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		}
		if p.Disabled {
			textAttrs = append(textAttrs, s.Opacity(0.5))
		}
		text := ui.Text(label).Style(textAttrs...)
		if !p.Disabled {
			// Clicking the label chooses the item, as label[for].
			circle.LabelledBy(text)
		}
	})
	return row
}

// Control draws a radio without a built-in label, for custom layouts. Associate
// a visible caption with LabelledBy or provide an accessible Label.
func Control(selected *ui.Signal[string], value string, p Props) ui.Element {
	attrs := []s.Attr{
		s.Width(16),
		s.Height(16),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(999),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(1),
		s.Background(func() s.Color {
			if selected.Get() == value {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
			}
			return theme.Adaptive(func(t *theme.Tokens) s.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.3))
				}
				return s.Transparent
			})
		}),
		s.BorderColor(func() s.Color {
			if selected.Get() == value {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
			}
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })
		}),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		ring := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })
		ringHalf := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })
		attrs = append(attrs, s.FocusVisible(
			s.BorderColor(ring),
			s.Shadow(s.BoxShadow{Spread: 3, Color: ringHalf}),
		))
	}
	circle := ui.RadioBase(selected, value).Style(attrs...).FocusRing(false)
	if p.Disabled {
		circle.Disabled(true)
	}
	circle.Children(func() {
		ui.Show(func() bool { return selected.Get() == value }, func() {
			ui.Box().Style(
				s.Width(8),
				s.Height(8),
				s.Radius(999),
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })),
			)
		})
	})
	return circle
}
