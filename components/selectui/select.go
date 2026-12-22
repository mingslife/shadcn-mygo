// Package selectui is the shadcn/ui Select for MyGo: a trigger opening a
// popup of options that choose *selected. (Named selectui because select
// is a Go keyword.)
package selectui

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one choice: Label shows in the popup and, once chosen, in the
// trigger; Value is what *selected holds ("" is the null placeholder
// choice). Disabled fades it and leaves it out of the keys' and pointer's
// way, as SelectItem disabled.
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
	// Placeholder shows when *selected is empty.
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
	// AlignItemWithTrigger positions the popup so the chosen item appears
	// over the trigger (true, the Base UI default) rather than below its
	// edge (false). nil keeps the edge-aligned form.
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
// separators 9px, and the panel's border plus padding inset the first by 5.
const (
	itemHeight    = float32(28)
	labelHeight   = float32(24)
	sepHeight     = float32(9)
	panelInset    = float32(5)
	triggerHeight = float32(32)
)

// Select draws the trigger and popup choosing *selected.
func Select(c *ui.Context, selected *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	sel := ui.SelectBase(c, selected)
	rows, labels := p.rows()

	trigger := sel.Trigger.Height(triggerHeight).PaddingStart(10).PaddingEnd(8).Gap(6).
		Radius(tk.Radius).Border(1, tk.Input).
		Cursor(ui.CursorPointer).FocusRing(false).FontSize(14)
	if p.Width > 0 {
		trigger.Width(p.Width)
	} else {
		trigger.MinWidth(160)
	}
	if p.Title != "" {
		trigger.Label(p.Title)
	}
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
		if trigger.Hovered() {
			bg = theme.Over(tk.Background, tk.Input.Alpha(0.5))
		}
	}
	if p.Disabled {
		trigger.Disabled(true).DimDisabled(false).Opacity(0.5).Cursor(ui.CursorNotAllowed)
	}
	trigger.Background(bg)
	switch {
	case p.Invalid:
		// aria-invalid wins over focus-visible: the destructive border and
		// ring stay even while focused (dark border /50, ring /40).
		border, ring := tk.Destructive, tk.Destructive.Alpha(0.2)
		if tk.Dark {
			border, ring = tk.Destructive.Alpha(0.5), tk.Destructive.Alpha(0.4)
		}
		trigger.Border(1, border).Shadow(0, 0, 0, 3, ring)
		if !p.Disabled {
			trigger.Invalid(true)
		}
	case !p.Disabled && trigger.FocusVisible():
		trigger.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	}
	trigger.Children(func() {
		label := labels[*selected]
		if *selected == "" || label == "" {
			ui.Text(c, p.Placeholder).SingleLine().Grow(1).TextColor(tk.MutedForeground)
		} else {
			// A selected value inherits the field's text color, including
			// its destructive color when the enclosing field is invalid.
			ui.Text(c, label).SingleLine().Grow(1)
		}
		ui.Icon(c, chevron).FontSize(16).TextColor(tk.MutedForeground)
	})

	align := p.AlignItemWithTrigger != nil && *p.AlignItemWithTrigger
	sel.Popup(func(panel ui.Element) {
		panel.Padding(4).Radius(tk.Radius).Clip().
			Background(tk.Popover).Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 4, 6, -1, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 2, 4, -2, ui.RGBA(0, 0, 0, 0.1))
		// offset tracks the chosen row's distance from the panel's top edge
		// so AlignItemWithTrigger can lay it over the trigger.
		offset, chosen := panelInset, float32(0)
		panel.Children(func() {
			// A long list scrolls within the panel, as shadcn's
			// max-h-(--available-height) overflow-y-auto.
			list := ui.Scroll(c).MinWidth(136).MaxHeight(280).Scrollbars(false)
			list.Children(func() {
				for _, r := range rows {
					switch r.kind {
					case rowSeparator:
						ui.Box(c).Height(1).FillWidth().MarginX(-4).MarginY(4).Background(tk.Border)
						offset += sepHeight
					case rowLabel:
						ui.Text(c, r.label).FontSize(12).FixedLineHeight(16).
							Padding(4, 6).TextColor(tk.MutedForeground)
						offset += labelHeight
					case rowItem:
						if r.value == *selected {
							chosen = offset
						}
						drawItem(c, sel, r, tk, selected)
						offset += itemHeight
					}
				}
			})
		})
		if align {
			// Lay the chosen row over the trigger: center its 28px on the
			// trigger's 32px. Use a margin so collision placement considers
			// the offset before deciding whether to flip the panel.
			panel.AttachTo(trigger, ui.AnchorTopStart, ui.AnchorTopStart).
				MarginTop((triggerHeight-itemHeight)/2 - chosen)
		}
	})
	return trigger
}

// drawItem builds one option row: a 28px line with the label leading and,
// for the choice, a check at the trailing edge, as SelectItemIndicator.
func drawItem(c *ui.Context, sel ui.SelectParts[string], r row, tk *theme.Tokens, selected *string) {
	item := sel.Item(r.value).Height(itemHeight).PaddingY(4).PaddingStart(6).PaddingEnd(32).
		Gap(6).AlignItems(ui.Center).Radius(tk.Radius - 2).Cursor(ui.CursorPointer)
	fg := tk.Foreground
	if item.Highlighted() {
		item.Background(tk.Accent)
		fg = tk.AccentForeground
	}
	if r.disabled {
		item.Disabled(true).DimDisabled(false).Opacity(0.5)
	}
	item.Children(func() {
		ui.Text(c, r.label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		if r.trailing != "" {
			ui.Text(c, r.trailing).SingleLine().FontSize(14).TextColor(tk.MutedForeground)
		}
		if r.value == *selected {
			ui.Icon(c, check).FontSize(16).TextColor(fg).Absolute().End(8).Top(6)
		}
	})
}
