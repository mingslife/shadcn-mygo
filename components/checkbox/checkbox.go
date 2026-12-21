// Package checkbox is the shadcn/ui Checkbox for MyGo: a 16×16 box bound
// to the caller's bool signal, filling with primary and showing a check when on.
package checkbox

import (
	"time"

	s "github.com/egoist/mygo/style"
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

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

var check = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))

// Checkbox draws a box toggling checked.
func Checkbox(checked *ui.Signal[bool], p Props) ui.Element {
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.PrimaryForeground })
	attrs := []s.Attr{
		s.Width(16),
		s.Height(16),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(4),
		s.Cursor(s.CursorPointer),
		s.BorderWidth(1),
		s.Background(func() s.Color {
			tk := theme.TokensOf()
			if checked.Get() {
				return tk.Primary
			}
			if tk.Dark {
				return theme.Over(tk.Background, tk.Input.Alpha(0.3))
			}
			return s.Transparent
		}),
		s.BorderColor(func() s.Color {
			tk := theme.TokensOf()
			if checked.Get() {
				return tk.Primary
			}
			if p.Invalid {
				return tk.Destructive
			}
			return tk.Input
		}),
		ui.Animate(transition),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else {
		focusBorder := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if p.Invalid {
				return t.Destructive
			}
			return t.Ring
		})
		focusRing := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if p.Invalid {
				if t.Dark {
					return t.Destructive.Alpha(0.4)
				}
				return t.Destructive.Alpha(0.2)
			}
			return t.Ring.Alpha(0.5)
		})
		attrs = append(attrs, s.FocusVisible(
			s.BorderWidth(1),
			s.BorderColor(focusBorder),
			s.Shadow(s.BoxShadow{Spread: 3, Color: focusRing}),
		))
	}

	e := ui.CheckboxBase(checked).Style(attrs...).FocusRing(false)
	if p.Title != "" {
		e.Label(p.Title)
	}
	if p.Disabled {
		e.Disabled(true)
	}
	e.Children(func() {
		ui.Show(checked, func() {
			ui.Icon(check).Style(s.FontSize(14), s.TextColor(fg))
		})
	})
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
// label wrapping its input: clicking the text toggles checked too.
func WithLabel(checked *ui.Signal[bool], label string, p Props) ui.Element {
	return With(checked, LabelProps{Label: label}, p)
}

// With draws the box beside a label and optional description; the label
// click toggles as htmlFor does, and Card makes the whole frame clickable.
func With(checked *ui.Signal[bool], lp LabelProps, p Props) ui.Element {
	if lp.Card {
		return labelCard(checked, lp, p)
	}
	rowAttrs := []s.Attr{s.Gap(8), s.NoShrink(true)}
	if lp.Description != "" {
		rowAttrs = append(rowAttrs, s.Align(s.Start))
	}
	row := ui.Row().Style(rowAttrs...)
	row.Children(func() {
		box := Checkbox(checked, p)
		if lp.Description != "" {
			box.Style(s.Margin(1, 0, 0, 0))
		}
		colAttrs := []s.Attr{s.Gap(2)}
		if p.Disabled {
			colAttrs = append(colAttrs, s.Opacity(0.5))
		}
		ui.Column().Style(colAttrs...).Children(func() {
			weight := s.Weight(500)
			if lp.Normal {
				weight = 400
			}
			color := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					return t.Destructive
				}
				return t.Foreground
			})
			tAttrs := []s.Attr{s.FontSize(14), s.FontWeight(weight), s.LineHeight(1.375), s.TextColor(color)}
			if !p.Disabled {
				tAttrs = append(tAttrs, s.Cursor(s.CursorPointer))
			}
			t := ui.Text(lp.Label).Style(tAttrs...)
			if !p.Disabled {
				t.OnClick(func() { checked.Set(!checked.Peek()) })
			}
			if lp.Description != "" {
				ui.Text(lp.Description).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
			}
		})
	})
	return row
}

// labelCard frames the field as the docs' clickable FieldLabel: rounded
// border, hover wash, and a primary tint once checked.
func labelCard(checked *ui.Signal[bool], lp LabelProps, p Props) ui.Element {
	tk := theme.TokensOf()
	hovered := ui.NewSignal(false)
	cursor := s.CursorPointer
	if p.Disabled {
		cursor = s.CursorDefault
	}
	card := ui.Column().Style(
		s.Padding(10),
		s.Radius(tk.Radius),
		s.BorderWidth(1),
		s.Cursor(cursor),
		s.Background(func() s.Color {
			t := theme.TokensOf()
			if checked.Get() {
				tint := float32(0.05)
				if t.Dark {
					tint = 0.1
				}
				return theme.Over(t.Background, t.Primary.Alpha(tint))
			}
			if !p.Disabled && hovered.Get() {
				return theme.Over(t.Background, t.Muted.Alpha(0.5))
			}
			return t.Background
		}),
		s.BorderColor(func() s.Color {
			t := theme.TokensOf()
			if checked.Get() {
				edge := float32(0.3)
				if t.Dark {
					edge = 0.2
				}
				return theme.Over(t.Background, t.Primary.Alpha(edge))
			}
			return t.Border
		}),
	)
	if !p.Disabled {
		card.OnHover(hovered.Set)
		card.OnClick(func() { checked.Set(!checked.Peek()) })
	}
	card.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Start), s.NoShrink(true)).Children(func() {
			Checkbox(checked, p).Style(s.Margin(1, 0, 0, 0))
			colAttrs := []s.Attr{s.Gap(2)}
			if p.Disabled {
				colAttrs = append(colAttrs, s.Opacity(0.5))
			}
			ui.Column().Style(colAttrs...).Children(func() {
				ui.Text(lp.Label).Style(s.FontSize(14), s.FontWeight(500), s.LineHeight(1.375), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
				if lp.Description != "" {
					ui.Text(lp.Description).Style(s.FontSize(14), s.LineHeight(1.5), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
				}
			})
		})
	})
	return card
}
