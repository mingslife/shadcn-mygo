// Package command is the shadcn/ui Command for MyGo: a searchable list of
// actions, in a dialog or a popover. Groups label items; the item under the
// highlight responds to Enter.
package command

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the palette's own state: the query, the highlighted item, and the
// chosen item.
type State struct {
	// Query filters the list.
	Query *ui.Signal[string]
	// Highlighted is the index (across all items, in build order) that
	// Enter chooses; -1 for none.
	Highlighted *ui.Signal[int]
	// Chosen is the item chosen, or -1.
	Chosen *ui.Signal[int]
}

// NewState creates an initialized command State with Query="", Highlighted=-1,
// and Chosen=-1.
func NewState() *State {
	return &State{
		Query:       ui.NewSignal(""),
		Highlighted: ui.NewSignal(-1),
		Chosen:      ui.NewSignal(-1),
	}
}

func (s *State) ensure() {
	if s.Query == nil {
		s.Query = ui.NewSignal("")
	}
	if s.Highlighted == nil {
		s.Highlighted = ui.NewSignal(-1)
	}
	if s.Chosen == nil {
		s.Chosen = ui.NewSignal(-1)
	}
}

// Props configures the palette.
type Props struct {
	// Placeholder shows in the search field.
	Placeholder string
	// Width sets the palette width; 0 fills the parent.
	Width float32
}

var search = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// Command draws the palette; groups builds the sections with Group/Item.
func Command(st *State, p Props, groups func()) ui.Element {
	tk := theme.TokensOf()
	st.ensure()

	attrs := []style.Attr{
		style.NoShrink(true), style.Radius(tk.Radius + 2), style.Overflow(style.Clip),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		style.BorderWidth(1),
		style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })),
		style.Shadow(
			style.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, 0.1)},
			style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, 0.1)},
		),
	}
	if p.Width > 0 {
		attrs = append(attrs, style.Width(p.Width))
	}

	box := ui.Column().Style(attrs...)
	box.Children(func() {
		// The search row, as cmdk's input with its icon.
		row := ui.Row().Style(
			style.Align(style.Center), style.Justify(style.Center), style.Gap(8),
			style.Padding(3, 12),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
			style.BorderWidth(0, 0, 1, 0),
		)
		row.Children(func() {
			ui.Icon(search).Style(
				style.FontSize(16),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
			)
			field := ui.TextInputBase(st.Query)
			if p.Placeholder != "" {
				field.Placeholder(p.Placeholder)
			}
			field.Style(
				style.Height(36), style.Grow(1), style.FontSize(14),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
				style.BorderWidth(0), style.BorderColor(style.Transparent), style.Background(style.Transparent),
			).FocusRing(false)
		})
		ui.Column().Style(style.Padding(4), style.Gap(2), style.Width(style.Fill)).Children(groups)
	})
	return box
}

// Group draws a labeled section of items.
func Group(label string, content func()) ui.Element {
	e := ui.Column().Style(style.Gap(2), style.Width(style.Fill))
	e.Children(func() {
		if label != "" {
			ui.Row().Style(style.Padding(6, 8), style.Width(style.Fill)).Children(func() {
				ui.Text(label).Style(
					style.SingleLine(true), style.FontSize(12), style.FontWeight(500),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			})
		}
		ui.Column().Style(style.Gap(2), style.Width(style.Fill)).Children(content)
	})
	return e
}

// Item draws one action row; index is its place among all items, matched
// against State.Highlighted.
func Item(st *State, index int, label string, icon *ui.SVG) ui.Element {
	tk := theme.TokensOf()
	st.ensure()

	row := ui.Row().Style(
		style.Align(style.Center), style.Gap(8), style.Padding(6, 8),
		style.Radius(tk.Radius-4), style.Cursor(style.CursorPointer), style.Width(style.Fill),
		style.Background(func() style.Color {
			if st.Highlighted.Get() == index {
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent })
			}
			return style.Transparent
		}),
		style.TextColor(func() style.Color {
			if st.Highlighted.Get() == index {
				return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.AccentForeground })
			}
			return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
		}),
	)
	row.OnHover(func(in bool) {
		if in {
			st.Highlighted.Set(index)
		}
	})
	row.OnClick(func() {
		st.Chosen.Set(index)
	})
	row.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(style.FontSize(16))
		}
		ui.Text(label).Style(style.SingleLine(true), style.FontSize(14))
	})
	return row
}
