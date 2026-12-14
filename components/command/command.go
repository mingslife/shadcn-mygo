// Package command is the shadcn/ui Command for MyGo: a searchable list of
// actions, in a dialog or a popover. Groups label items; the item under the
// highlight responds to Enter.
package command

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the palette's own state: the query and the highlighted item.
type State struct {
	// Query filters the list.
	Query string
	// Highlighted is the index (across all items, in build order) that
	// Enter chooses; -1 for none.
	Highlighted int
	// Chosen is the item chosen this frame, or -1.
	Chosen int
}

// Props configures the palette.
type Props struct {
	// Placeholder shows in the search field.
	Placeholder string
	// Width sets the palette width; 0 fills the parent.
	Width float32
	// OnQuery sets whether the search field shows at all.
}

var search = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// Command draws the palette; groups builds the sections with Group/Item.
func Command(c *ui.Context, s *State, p Props, groups func()) ui.Element {
	tk := theme.TokensOf(c)
	box := ui.Column(c).Shrink(0).Radius(tk.Radius+2).Clip().
		Background(tk.Background).Border(1, tk.Foreground.Alpha(0.1)).
		Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
		Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
	if p.Width > 0 {
		box.Width(p.Width)
	}
	box.Children(func() {
		// The search row, as cmdk's input with its icon.
		row := ui.Row(c).Center().Gap(8).Padding(3, 12).
			BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
		row.Children(func() {
			ui.Icon(c, search).FontSize(16).TextColor(tk.MutedForeground)
			field := ui.TextInputBase(c, &s.Query).Height(36).Grow(1).
				FontSize(14).TextColor(tk.Foreground).FocusRing(false).
				Border(0, ui.Transparent).Background(ui.Transparent)
			if p.Placeholder != "" {
				field.Placeholder(p.Placeholder)
			}
		})
		ui.Column(c).Padding(4).Gap(2).FillWidth().Children(groups)
	})
	return box
}

// Group draws a labeled section of items.
func Group(c *ui.Context, label string, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(2).FillWidth()
	e.Children(func() {
		if label != "" {
			ui.Row(c).Padding(6, 8).FillWidth().Children(func() {
				ui.Text(c, label).SingleLine().FontSize(12).FontWeight(500).
					TextColor(tk.MutedForeground)
			})
		}
		ui.Column(c).Gap(2).FillWidth().Children(content)
	})
	return e
}

// Item draws one action row; index is its place among all items, matched
// against State.Highlighted, and chosen reports whether it was picked.
func Item(c *ui.Context, s *State, index int, label string, icon *ui.SVG) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(6, 8).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).FillWidth()
	fg := tk.Foreground
	if s.Highlighted == index {
		row.Background(tk.Accent)
		fg = tk.AccentForeground
	}
	row.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(16).TextColor(fg)
		}
		ui.Text(c, label).SingleLine().FontSize(14).TextColor(fg)
	})
	if row.Hovered() {
		s.Highlighted = index
	}
	if row.Clicked() {
		s.Chosen = index
	}
	return row
}
