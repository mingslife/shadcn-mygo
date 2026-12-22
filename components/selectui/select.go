// Package selectui is the shadcn/ui Select for MyGo: a trigger opening a
// popup of options that choose the selected signal. (Named selectui because
// select is a Go keyword.)
package selectui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one choice: Label shows in the popup and, once chosen, in the
// trigger; Value is what selected holds ("" is the null placeholder choice).
// Disabled fades it and leaves it out of the keys' and pointer's way, as
// SelectItem disabled.
type Item struct {
	Label    string
	Value    string
	Disabled bool
}

// Group is a labelled run of items, as SelectGroup with SelectLabel.
// SeparatorBefore draws a SelectSeparator above the group (ignored on the
// first).
type Group struct {
	Label           string
	Items           []Item
	SeparatorBefore bool
}

type Props struct {
	// Options lists the choices in order, each its own value; the legacy
	// flat form. Groups, when set, takes precedence.
	Options []string
	// Labels, parallel to Options, adds a muted trailing label to each
	// choice in the popup, as "$ US Dollar"; the trigger keeps the option.
	Labels []string
	// Groups lists labelled runs of items with optional separators, as
	// SelectGroup/SelectLabel/SelectSeparator.
	Groups []Group
	// Placeholder shows when the selection is empty.
	Placeholder string
	// Width sets the trigger width; 0 fits the content, at least 160.
	Width float32
	// Disabled fades the trigger and stops it responding.
	Disabled bool
	// Invalid rings the trigger with the destructive color, as aria-invalid
	// on SelectTrigger with data-invalid on the field.
	Invalid bool
	// Title names the select for assistive technology.
	Title string
	// AlignItemWithTrigger is kept for API compatibility; the 1.0 select
	// places its popup below the trigger.
	AlignItemWithTrigger *bool
}

var (
	chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	check   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
)

// rowKind tags a popup row: a choice, a group label, or a separator.
type rowKind int

const (
	rowItem rowKind = iota
	rowLabel
	rowSeparator
)

type row struct {
	kind     rowKind
	label    string
	value    string
	trailing string
	disabled bool
}

// rows flattens Groups (or the legacy Options) into the popup's rows in
// order, and maps each value to the label the trigger shows.
func (p Props) rows() ([]row, map[string]string) {
	labels := map[string]string{}
	var rows []row
	if len(p.Groups) > 0 {
		for gi, g := range p.Groups {
			if g.SeparatorBefore && gi > 0 {
				rows = append(rows, row{kind: rowSeparator})
			}
			if g.Label != "" {
				rows = append(rows, row{kind: rowLabel, label: g.Label})
			}
			for _, it := range g.Items {
				rows = append(rows, row{kind: rowItem, label: it.Label, value: it.Value, disabled: it.Disabled})
				labels[it.Value] = it.Label
			}
		}
		return rows, labels
	}
	for i, opt := range p.Options {
		r := row{kind: rowItem, label: opt, value: opt}
		if i < len(p.Labels) {
			r.trailing = p.Labels[i]
		}
		rows = append(rows, r)
		labels[opt] = opt
	}
	return rows, labels
}

// Fixed popup metrics (nova): items are 28px rows, group labels 24px,
// separators 9px.
const (
	itemHeight    = float32(28)
	triggerHeight = float32(32)
)

// Select draws the trigger and popup choosing the selected signal.
func Select(selected *ui.Signal[string], p Props) ui.Element {
	rtl := direction.RTL()
	tk := theme.TokensOf()
	sel := ui.SelectBase(selected)
	rows, labels := p.rows()

	invalid := p.Invalid
	border := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if invalid {
			if t.Dark {
				return t.Destructive.Alpha(0.5)
			}
			return t.Destructive
		}
		return t.Input
	})
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.3))
		}
		return s.Transparent
	})
	hoverBg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return theme.Over(t.Background, t.Input.Alpha(0.5))
		}
		return s.Transparent
	})
	ring := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if invalid {
			if t.Dark {
				return t.Destructive.Alpha(0.4)
			}
			return t.Destructive.Alpha(0.2)
		}
		return t.Ring.Alpha(0.5)
	})

	trigger := sel.Trigger
	attrs := []s.Attr{
		s.Height(triggerHeight),
		s.PaddingStart(10),
		s.PaddingEnd(8),
		s.Gap(6),
		s.Radius(tk.Radius),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Cursor(s.CursorPointer),
		s.FontSize(14),
		s.Background(bg),
	}
	if p.Width > 0 {
		attrs = append(attrs, s.Width(p.Width))
	} else {
		attrs = append(attrs, s.MinWidth(160))
	}
	if p.Title != "" {
		trigger.Label(p.Title)
	}
	if p.Disabled {
		trigger.Disabled(true).DimDisabled(false)
		attrs = append(attrs, s.Opacity(0.5), s.Cursor(s.CursorNotAllowed))
	} else {
		if p.Invalid {
			trigger.Invalid(true)
			attrs = append(attrs, s.Shadow(s.BoxShadow{Spread: 3, Color: ring}))
		} else {
			attrs = append(attrs,
				s.Hover(s.Background(hoverBg)),
				s.FocusVisible(
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
					s.Shadow(s.BoxShadow{Spread: 3, Color: ring}),
				),
			)
		}
	}
	trigger.Style(attrs...).FocusRing(false)
	trigger.Children(func() {
		ui.Text(func() string {
			v := selected.Get()
			if v == "" {
				return p.Placeholder
			}
			if l, ok := labels[v]; ok && l != "" {
				return l
			}
			return p.Placeholder
		}).Style(
			s.SingleLine(true), s.Grow(1),
			s.TextColor(func() s.Color {
				v := selected.Get()
				if v == "" || labels[v] == "" {
					return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
				}
				if invalid {
					return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
				}
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
			}),
		)
		ui.Icon(chevron).Style(s.FontSize(16), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
	})

	sel.Popup(func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		panel.Style(
			s.Padding(4),
			s.Radius(tk.Radius),
			s.Overflow(s.Clip),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.Shadow(
				s.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.1)},
			),
		)
		panel.Children(func() {
			// A long list scrolls within the panel, as shadcn's
			// max-h-(--available-height) overflow-y-auto.
			list := ui.ScrollView().Style(s.MinWidth(136), s.MaxHeight(280)).Scrollbars(false)
			list.Children(func() {
				for _, r := range rows {
					switch r.kind {
					case rowSeparator:
						ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Margin(4, -4, 4, -4),
							s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
					case rowLabel:
						ui.Text(r.label).Style(
							s.FontSize(12), s.FixedLineHeight(16), s.Padding(4, 6),
							s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
						)
					case rowItem:
						drawItem(sel, selected, r, tk)
					}
				}
			})
		})
	})
	return trigger
}

// drawItem builds one option row: a 28px line with the label leading and,
// for the choice, a check at the trailing edge, as SelectItemIndicator.
func drawItem(sel *ui.SelectParts[string], selected *ui.Signal[string], r row, tk *theme.Tokens) {
	item := sel.Item(r.value)
	item.Style(
		s.Height(itemHeight),
		s.Padding(4, 32, 4, 6),
		s.Gap(6),
		s.Align(s.Center),
		s.Radius(tk.Radius-2),
		s.Cursor(s.CursorPointer),
		s.Focused(
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
		),
	)
	if r.disabled {
		item.Disabled(true).DimDisabled(false).Style(s.Opacity(0.5))
	}
	if r.label != "" {
		item.Label(r.label)
	}
	item.Children(func() {
		ui.Text(r.label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14))
		if r.trailing != "" {
			ui.Text(r.trailing).Style(
				s.SingleLine(true), s.FontSize(14),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		}
		ui.Show(func() bool { return selected.Get() == r.value }, func() {
			ui.Icon(check).Style(s.FontSize(16), s.Position(s.Absolute), s.InsetEnd(8), s.Top(6))
		})
	})
}
