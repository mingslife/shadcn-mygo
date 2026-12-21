// Package command is the shadcn/ui Command for MyGo: a searchable menu of
// actions, inline or in a dialog. The query filters items, the arrow keys
// walk the highlight across groups and Enter chooses it, as cmdk does.
package command

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the palette's own state: the query and the highlighted item.
type State struct {
	// Query filters the list.
	Query string
	// Highlighted is the index (across all matching items, in build order)
	// that Enter chooses; -1 for none.
	Highlighted int
	// Chosen is the item last chosen, or -1; the caller reads it and sets
	// it back to -1 once handled.
	Chosen int
}

// Props configures the palette.
type Props struct {
	// Placeholder shows in the search field.
	Placeholder string
	// Width sets the palette width; 0 fills the parent.
	Width float32
	// MaxHeight caps the list; it scrolls past it. 0 uses 288, as max-h-72.
	MaxHeight float32
}

// ItemProps configures one action row.
type ItemProps struct {
	// Icon draws before the label.
	Icon *ui.SVG
	// Shortcut trails the label, as CommandShortcut.
	Shortcut string
	// Disabled fades the row and skips it in the arrow walk.
	Disabled bool
}

var search = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// menu is the build-time context of the Command being drawn: its state,
// query, running item index and the walkable indices, so Item registers
// itself and the arrow keys know the order.
type menu struct {
	s        *State
	field    ui.Element
	list     ui.Element
	matches  []int // item indices that pass the filter, in build order
	enabled  []int // subset that is not disabled
	idx      int   // next item index
	prevHi   int
	shown    bool // a visible group since the last separator
	empty    string
	hasEmpty bool
}

var menus []*menu

func current() *menu {
	if len(menus) == 0 {
		return nil
	}
	return menus[len(menus)-1]
}

func matches(query, label string) bool {
	return strings.Contains(strings.ToLower(label), strings.ToLower(query))
}

// Command draws the palette; groups builds the sections with Group and
// Item. The first matching item starts highlighted; Up and Down walk the
// enabled items and Enter chooses the highlight.
func Command(c *ui.Context, s *State, p Props, groups func()) ui.Element {
	tk := theme.TokensOf(c)
	cap := p.MaxHeight
	if cap == 0 {
		cap = 288
	}
	// The inline palette carries only a border, as the docs' Command
	// (rounded-lg border); the shadow belongs to the dialog wrapper.
	box := ui.Column(c).Shrink(0).Radius(tk.Radius+2).Clip().Padding(4).
		Background(tk.Popover).Border(1, tk.Foreground.Alpha(0.1))
	if p.Width > 0 {
		box.Width(p.Width)
	}
	m := &menu{s: s, prevHi: s.Highlighted}
	menus = append(menus, m)
	box.Children(func() {
		// The search field: an input/30 box with its dimmed icon, as
		// cn-command-input-group, wrapped in cn-command-input-wrapper's
		// p-1 pb-0 — 8 from the box's edges on top and sides.
		wrap := ui.Column(c).Padding(4, 4, 0, 4).FillWidth().Shrink(0)
		wrap.Children(func() {
			row := ui.Row(c).AlignItems(ui.Center).Gap(8).Height(32).PaddingX(10).
				FillWidth().Shrink(0).Radius(tk.Radius).
				Border(1, tk.Input.Alpha(0.3)).
				Background(theme.Over(tk.Popover, tk.Input.Alpha(0.3)))
			row.Children(func() {
				ui.Icon(c, search).FontSize(16).TextColor(tk.MutedForeground).Opacity(0.5).Shrink(0)
				m.field = ui.TextInputBase(c, &s.Query).Height(30).Grow(1).
					FontSize(14).TextColor(tk.Foreground).FocusRing(false).
					Border(0, ui.Transparent).Background(ui.Transparent)
				if p.Placeholder != "" {
					m.field.Placeholder(p.Placeholder)
					// The placeholder names the field for assistive technology,
					// as cmdk's input aria-label falls back to it.
					m.field.Label(p.Placeholder)
				}
			})
		})
		// No focus ring: cn-command-input-group keeps shadow-none and the
		// input's outline-hidden, the field reads calm inside the palette.
		// Grow-and-shrink so a capped dialog panel pulls the list in to
		// scroll rather than letting its tail spill past the panel.
		m.list = ui.Scroll(c).MaxHeight(cap).FillWidth().Grow(1).MinHeight(0).Scrollbars(false)
		st := ui.Local(m.list, "listScroll", func() ui.ScrollState { return ui.ScrollState{} })
		m.list.TrackScroll(st)
		m.list.Children(groups)
		// The empty note draws only when nothing matched, appended after
		// the groups so the count is known.
		if m.hasEmpty && len(m.matches) == 0 {
			m.list.Children(func() {
				ui.Row(c).Justify(ui.Center).PaddingY(24).FillWidth().Children(func() {
					ui.Text(c, m.empty).FontSize(14).TextColor(tk.Foreground)
				})
			})
		}
	})
	// Items registered during the build; now wire the keys. Typing resets
	// the highlight to the first match, as cmdk's auto first-item selection.
	queried := m.field.Valid() && m.field.Changed()
	if queried || s.Highlighted < 0 || !contains(m.matches, s.Highlighted) {
		if len(m.enabled) > 0 {
			s.Highlighted = m.enabled[0]
		} else {
			s.Highlighted = -1
		}
		// The rows were built with the old highlight; redraw at once so the
		// first item shows selected from the start, as cmdk does.
		if s.Highlighted != m.prevHi {
			c.Invalidate()
		}
	}
	walk := func(dir int) {
		if len(m.enabled) == 0 {
			return
		}
		at := 0
		for i, idx := range m.enabled {
			if idx == s.Highlighted {
				at = i
				break
			}
		}
		at = (at + dir + len(m.enabled)) % len(m.enabled)
		s.Highlighted = m.enabled[at]
		c.Invalidate()
	}
	if m.field.Valid() {
		switch {
		case m.field.Shortcut(0, ui.KeyDown):
			walk(1)
		case m.field.Shortcut(0, ui.KeyUp):
			walk(-1)
		case m.field.Submitted():
			if s.Highlighted >= 0 {
				s.Chosen = s.Highlighted
			}
		}
	}
	menus = menus[:len(menus)-1]
	return box
}

func contains(xs []int, x int) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// Group draws a labeled section of items; the whole group collapses while
// the query filters every one of its items away, as cmdk hides it.
func Group(c *ui.Context, label string, content func()) ui.Element {
	tk := theme.TokensOf(c)
	m := current()
	start := 0
	if m != nil {
		start = len(m.matches)
	}
	e := ui.Column(c).Gap(2).FillWidth().Padding(4)
	e.Children(func() {
		if label != "" {
			ui.Row(c).Padding(6, 8).FillWidth().Children(func() {
				ui.Text(c, label).SingleLine().FontSize(12).FontWeight(500).
					FixedLineHeight(16).TextColor(tk.MutedForeground)
			})
		}
		ui.Column(c).Gap(2).FillWidth().Children(content)
	})
	if m != nil {
		if len(m.matches) == start {
			e.Height(0).Padding(0).Clip()
		} else {
			m.shown = true
		}
	}
	return e
}

// Empty registers the note shown while nothing matches, as CommandEmpty;
// Command draws it after the groups, only when the list is empty.
func Empty(c *ui.Context, text string) ui.Element {
	if m := current(); m != nil {
		m.empty, m.hasEmpty = text, true
	}
	return ui.Element{}
}

// Separator draws the hairline between groups; it hides while the groups
// around it are filtered away.
func Separator(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Height(1).FillWidth().MarginY(4).Background(tk.Border)
	if m := current(); m != nil {
		if !m.shown {
			e.Height(0).MarginY(0)
		}
		m.shown = false
	}
	return e
}

// Item draws one action row inside a Command; its index registers itself in
// build order. It returns the row and whether it was chosen this frame.
func Item(c *ui.Context, label string, p ItemProps) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	m := current()
	idx := 0
	show := true
	if m != nil {
		idx = m.idx
		m.idx++
		show = matches(m.s.Query, label)
		if show {
			m.matches = append(m.matches, idx)
			if !p.Disabled {
				m.enabled = append(m.enabled, idx)
			}
		}
	}
	if !show {
		return ui.Element{}, false
	}
	row := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(6, 8).Radius(tk.Radius - 4).
		FillWidth()
	fg := tk.Foreground
	selected := m != nil && m.s.Highlighted == idx
	if selected {
		row.Background(tk.Muted)
		if m.prevHi != idx {
			row.ScrollIntoView()
		}
	}
	if p.Disabled {
		row.Opacity(0.5)
	} else {
		row.Cursor(ui.CursorPointer)
	}
	row.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16).TextColor(fg).Shrink(0)
		}
		ui.Text(c, label).SingleLine().FontSize(14).FixedLineHeight(20).TextColor(fg)
		if p.Shortcut != "" {
			ui.Row(c).Grow(1).Justify(ui.End).Children(func() {
				ui.Text(c, p.Shortcut).SingleLine().FontSize(12).LetterSpacing(1.2).
					FixedLineHeight(16).TextColor(tk.MutedForeground)
			})
		}
	})
	chosen := false
	if !p.Disabled && m != nil {
		if row.Hovered() && m.s.Highlighted != idx {
			m.s.Highlighted = idx
			c.Invalidate()
		}
		if row.Clicked() {
			m.s.Chosen = idx
			chosen = true
		}
	}
	return row, chosen
}

// Dialog shows the palette in a modal, as CommandDialog: a rounded panel
// with no padding of its own around the Command.
func Dialog(c *ui.Context, open *bool, s *State, p Props, groups func()) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 448
	}
	p.Width = w
	return modal.Show(c, open, 100*time.Millisecond, func(panel ui.Element, away float32) {
		panel.Width(w).MaxWidthPercent(90).MaxHeightPercent(90).Padding(0).
			Radius(tk.Radius+2).Clip().
			Background(tk.Popover).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		panel.Children(func() {
			// Inside the dialog the Command loses its border and fills the
			// capped panel; its list shrinks and scrolls. The panel keeps
			// the shadow-md the dialog wrapper carries.
			box := Command(c, s, p, groups)
			box.Border(0, ui.Transparent).Radius(0).Grow(1).MinHeight(0)
		})
	})
}
