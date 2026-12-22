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
func Item(selected *ui.Signal[string], value, label string, p Props) ui.Element {
	row := ui.Row().Style(s.Gap(12), s.Align(s.Center), s.NoShrink(true))
	row.Children(func() {
		circle := Control(selected, value, p)
		if label == "" {
			return
		}
		labelColor := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if p.Invalid {
				return t.Destructive
			}
			return t.Foreground
		})
		tAttrs := []s.Attr{s.FontSize(14), s.FontWeight(500), s.TextColor(labelColor)}
		if p.Disabled {
			tAttrs = append(tAttrs, s.Opacity(0.5))
		}
		text := ui.Text(label).Style(tAttrs...)
		if !p.Disabled {
			// Clicking the label chooses the item, as label[for].
			circle.LabelledBy(text)
		}
	})
	return row
}

// ItemWithLabelWeight draws a field-style item with an explicitly weighted
// label.
func ItemWithLabelWeight(selected *ui.Signal[string], value, label string, p Props, weight int) ui.Element {
	return With(selected, value, LabelProps{Label: label, Normal: weight < 500}, p)
}

// With draws the circle beside a label and optional description, as a
// horizontal Field: gap 8, the parts top aligned when a description shows.
// Card makes the whole frame clickable with the circle at its trailing edge.
func With(selected *ui.Signal[string], value string, lp LabelProps, p Props) ui.Element {
	tk := theme.TokensOf()
	if lp.Card {
		return labelCard(tk, selected, value, lp, p)
	}
	rowAttrs := []s.Attr{s.Gap(8), s.NoShrink(true)}
	if lp.Description != "" {
		rowAttrs = append(rowAttrs, s.Align(s.Start))
	} else {
		rowAttrs = append(rowAttrs, s.Align(s.Center))
	}
	row := ui.Row().Style(rowAttrs...)
	row.Children(func() {
		circle := Control(selected, value, p)
		if lp.Description != "" {
			circle.Style(s.MarginTop(1))
		}
		if lp.Label == "" && lp.Description == "" {
			return
		}
		// The field fades each part once, as data-disabled on the docs' Field:
		// circle 0.5 and text 0.5 — never nested, which would stack to 0.25.
		colAttrs := []s.Attr{s.Gap(2)}
		if p.Disabled {
			colAttrs = append(colAttrs, s.Opacity(0.5))
		}
		col := ui.Column().Style(colAttrs...)
		col.Children(func() {
			weight := 500
			if lp.Normal {
				weight = 400
			}
			labelColor := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					return t.Destructive
				}
				return t.Foreground
			})
			if lp.Label != "" {
				text := ui.Text(lp.Label).Style(s.FontSize(14), s.FontWeight(weight), s.LineHeight(1.375), s.TextColor(labelColor))
				if !p.Disabled {
					circle.LabelledBy(text)
				}
			}
			if lp.Description != "" {
				desc := ui.Text(lp.Description).Style(
					s.FontSize(14), s.LineHeight(1.5),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
				circle.DescribedBy(desc)
			}
		})
	})
	return row
}

// labelCard frames the field as the docs' clickable FieldLabel: rounded
// border, hover wash, and a primary tint once selected.
func labelCard(tk *theme.Tokens, selected *ui.Signal[string], value string, lp LabelProps, p Props) ui.Element {
	on := func() bool { return selected.Get() == value }
	baseBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })
	tintBg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		alpha := float32(0.05)
		if t.Dark {
			alpha = 0.1
		}
		return theme.Over(t.Background, t.Primary.Alpha(alpha))
	})
	hoverBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Background, t.Muted.Alpha(0.5)) })
	baseBorder := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
	tintBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
		alpha := float32(0.3)
		if t.Dark {
			alpha = 0.2
		}
		return theme.Over(t.Background, t.Primary.Alpha(alpha))
	})
	ringColor := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })
	ringBorder := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })

	cardAttrs := []s.Attr{
		s.Gap(8), s.Align(s.Start), s.Padding(10), s.Width(s.Fill), s.Radius(tk.Radius),
		s.BorderWidth(1),
		s.Background(func() s.Color {
			if on() {
				return tintBg
			}
			return baseBg
		}),
		s.BorderColor(func() s.Color {
			if on() {
				return tintBorder
			}
			return baseBorder
		}),
	}
	if p.Disabled {
		cardAttrs = append(cardAttrs, s.Cursor(s.CursorDefault))
	} else {
		cardAttrs = append(cardAttrs,
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(hoverBg)),
			s.FocusWithin(s.BorderColor(ringBorder), s.Shadow(s.BoxShadow{Spread: 3, Color: ringColor})),
		)
	}
	card := ui.Row().Style(cardAttrs...)
	card.Children(func() {
		colAttrs := []s.Attr{s.Gap(2), s.Grow(1), s.MinWidth(0)}
		if p.Disabled {
			colAttrs = append(colAttrs, s.Opacity(0.5))
		}
		col := ui.Column().Style(colAttrs...)
		var title, desc ui.Element
		col.Children(func() {
			if lp.Label != "" {
				title = ui.Text(lp.Label).Style(
					s.FontSize(14), s.FontWeight(500), s.LineHeight(1.375),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				)
			}
			if lp.Description != "" {
				desc = ui.Text(lp.Description).Style(
					s.FontSize(14), s.LineHeight(1.5),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
		})
		circle := Control(selected, value, p).Style(s.Margin(1, 0, 0, 0))
		if title.Valid() {
			circle.LabelledBy(title)
		}
		if desc.Valid() {
			circle.DescribedBy(desc)
		}
	})
	if !p.Disabled {
		card.OnClick(func() { selected.Set(value) })
	}
	return card
}

// Control draws a radio without a built-in label, for custom layouts. Associate
// a visible caption with LabelledBy or provide an accessible Label.
func Control(selected *ui.Signal[string], value string, p Props) ui.Element {
	on := func() bool { return selected.Get() == value }
	checkedBg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
	uncheckedBg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	borderOff := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return t.Destructive.Alpha(0.5)
			}
			return t.Destructive
		}
		return t.Input
	})
	invalidRing := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return t.Destructive.Alpha(0.4)
		}
		return t.Destructive.Alpha(0.2)
	})
	focusRing := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })
	focusBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if p.Invalid {
			if t.Dark {
				return t.Destructive.Alpha(0.5)
			}
			return t.Destructive
		}
		return t.Ring
	})

	attrs := []s.Attr{
		s.Width(16), s.Height(16), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(999), s.BorderWidth(1),
		s.Background(func() s.Color {
			if on() {
				return checkedBg
			}
			return uncheckedBg
		}),
		s.BorderColor(func() s.Color {
			if on() {
				return checkedBg
			}
			return borderOff
		}),
	}
	if p.Invalid {
		attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 3, Color: invalidRing}))
	}
	if p.Disabled {
		attrs = append(attrs, s.Cursor(s.CursorDefault))
	} else {
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			s.FocusVisible(
				s.BorderColor(focusBorder),
				s.Shadow(s.BoxShadow{Spread: 3, Color: focusRing}),
			),
		)
	}
	circle := ui.RadioBase(selected, value).Style(attrs...).FocusRing(false).Invalid(p.Invalid)
	if p.Disabled {
		// Disabled halves the opacity itself; an extra Opacity(0.5) would
		// quarter it.
		circle.Disabled(true)
	}
	circle.Children(func() {
		ui.Show(on, func() {
			ui.Box().Style(
				s.Width(8), s.Height(8), s.Radius(999),
				s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })),
			)
		})
	})
	return circle
}
