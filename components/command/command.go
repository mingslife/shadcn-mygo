// Package command is the shadcn/ui Command for MyGo: a searchable menu of
// actions, inline or in a dialog. The query filters items, the arrow keys
// walk the highlight across groups and Enter chooses it, as cmdk does.
package command

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the palette's own state: the query and the highlighted item.
type State struct {
	// Query filters the list.
	Query *ui.Signal[string]
	// Highlighted is the index (across all matching items, in build order)
	// that Enter chooses; -1 for none.
	Highlighted *ui.Signal[int]
	// Chosen is the item last chosen, or -1; the caller reads it and sets
	// it back to -1 once handled.
	Chosen *ui.Signal[int]
}

// NewState initializes a State with reactive signals.
func NewState() *State {
	return &State{
		Query:       ui.NewSignal(""),
		Highlighted: ui.NewSignal(-1),
		Chosen:      ui.NewSignal(-1),
	}
}

func (s *State) init() {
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
	// MaxHeight caps the list; it scrolls past it. 0 uses 288, as max-h-72.
	MaxHeight float32
	// Bordered draws the 1px border around the palette, as the demo's
	// className border; the dialog leaves it off.
	Bordered bool
	// Dialog rounds items to rounded-lg (10), as in-data-[slot=dialog-content].
	Dialog bool
}

// ItemProps configures one action row.
type ItemProps struct {
	// Icon draws before the label.
	Icon *ui.SVG
	// Shortcut trails the label, as CommandShortcut.
	Shortcut string
	// Disabled fades the row and skips it in the arrow walk.
	Disabled bool
	// OnSelect runs when the item is clicked or activated with Enter.
	OnSelect func()
}

var search = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>`))

// menu is the build-time context of the Command being drawn: its state,
// query, running item index and the walkable indices, so Item registers
// itself and the arrow keys know the order.
type menu struct {
	s        *State
	query    string
	matches  []int // item indices that pass the filter, in build order
	enabled  []int // subset that is not disabled
	actions  map[int]func()
	idx      int  // next item index
	shown    bool // a visible group since the last separator
	empty    string
	hasEmpty bool
	dialog   bool // round items to rounded-lg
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
func Command(s *State, p Props, groups func()) ui.Element {
	if s == nil {
		s = NewState()
	} else {
		s.init()
	}
	tk := theme.TokensOf()
	capH := p.MaxHeight
	if capH == 0 {
		capH = 288
	}

	boxAttrs := []style.Attr{
		style.NoShrink(true),
		// cn-command's rounded-xl! (14) is important: the demo's
		// rounded-lg class does not override it.
		style.Radius(tk.Radius + 4),
		style.Overflow(style.Clip),
		style.Padding(4),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
	}
	if p.Bordered {
		boxAttrs = append(boxAttrs,
			style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
		)
	}
	if p.Width > 0 {
		boxAttrs = append(boxAttrs, style.Width(p.Width))
	}
	box := ui.Column().Style(boxAttrs...)

	var activeMenu *menu
	walk := func(dir int) {
		if activeMenu == nil || len(activeMenu.enabled) == 0 {
			return
		}
		cur := s.Highlighted.Peek()
		at := 0
		for i, idx := range activeMenu.enabled {
			if idx == cur {
				at = i
				break
			}
		}
		at = (at + dir + len(activeMenu.enabled)) % len(activeMenu.enabled)
		s.Highlighted.Set(activeMenu.enabled[at])
	}

	scroll := ui.NewScrollState()
	box.Children(func() {
		// The search field: an input/30 box with its dimmed icon.
		ui.Column().Style(style.Padding(4, 4, 0, 4), style.Width(style.Fill), style.NoShrink(true)).Children(func() {
			ui.Row().Style(
				style.Align(style.Center),
				style.Height(32),
				style.PaddingStart(8),
				style.Width(style.Fill),
				style.NoShrink(true),
				style.Radius(tk.Radius),
				style.BorderWidth(1),
				style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input.Alpha(0.3) })),
				style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return theme.Over(t.Popover, t.Input.Alpha(0.3)) })),
			).Children(func() {
				ui.Icon(search).Style(
					style.FontSize(16),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
					style.Opacity(0.5),
					style.NoShrink(true),
				)
				field := ui.TextInputBase(s.Query)
				field.Style(
					style.Height(20),
					style.PaddingStart(6),
					style.Grow(1),
					style.FontSize(14),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
					style.BorderWidth(0),
					style.BorderColor(style.Transparent),
					style.Background(style.Transparent),
				).FocusRing(false)
				if p.Placeholder != "" {
					field.Placeholder(p.Placeholder)
					field.Label(p.Placeholder)
				}
				field.OnShortcut(0, ui.KeyDown, func() { walk(1) })
				field.OnShortcut(0, ui.KeyUp, func() { walk(-1) })
				field.OnSubmit(func() {
					if hi := s.Highlighted.Peek(); hi >= 0 {
						s.Chosen.Set(hi)
						if activeMenu != nil {
							if fn := activeMenu.actions[hi]; fn != nil {
								fn()
							}
						}
					}
				})
			})
		})

		list := ui.ScrollView().Style(
			style.MaxHeight(capH),
			style.Width(style.Fill),
			style.Grow(1),
			style.MinHeight(0),
		).Scrollbars(false).TrackScroll(scroll)
		list.Children(func() {
			ui.Dynamic(func() {
				q := s.Query.Get()
				m := &menu{s: s, query: q, actions: map[int]func(){}, dialog: p.Dialog}
				activeMenu = m
				menus = append(menus, m)
				groups()
				menus = menus[:len(menus)-1]

				// Highlight sync is applied outside ui.Dynamic via syncHighlight.

				if m.hasEmpty && len(m.matches) == 0 {
					ui.Row().Style(style.Justify(style.Center), style.Padding(24, 0, 24, 0), style.Width(style.Fill)).Children(func() {
						ui.Text(m.empty).Style(
							style.FontSize(14),
							style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
						)
					})
				}
			})
			syncHighlight := func() {
				if activeMenu == nil {
					return
				}
				hi := s.Highlighted.Peek()
				if hi < 0 || !contains(activeMenu.matches, hi) {
					if len(activeMenu.enabled) > 0 {
						s.Highlighted.Set(activeMenu.enabled[0])
					} else {
						s.Highlighted.Set(-1)
					}
				}
			}
			ui.Current().After(0, syncHighlight)
			ui.Watch(s.Query.Get, func(_, _ string) { syncHighlight() })
		})
	})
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
func Group(label string, content func()) ui.Element {
	m := current()
	start := 0
	if m != nil {
		start = len(m.matches)
	}
	e := ui.Column().Style(style.Gap(0), style.Width(style.Fill), style.Padding(4))
	e.Children(func() {
		if label != "" {
			ui.Row().Style(style.Padding(6, 8), style.Width(style.Fill)).Children(func() {
				ui.Text(label).Style(
					style.SingleLine(true),
					style.FontSize(12),
					style.FontWeight(500),
					style.FixedLineHeight(16),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			})
		}
		ui.Column().Style(style.Gap(0), style.Width(style.Fill)).Children(content)
	})
	if m != nil {
		if len(m.matches) == start {
			e.Style(style.Height(0), style.Padding(0), style.Overflow(style.Clip))
		} else {
			m.shown = true
		}
	}
	return e
}

// Empty registers the note shown while nothing matches, as CommandEmpty;
// Command draws it after the groups, only when the list is empty.
func Empty(text string) ui.Element {
	if m := current(); m != nil {
		m.empty, m.hasEmpty = text, true
	}
	return ui.Element{}
}

// Separator draws the hairline between groups; it hides while the groups
// around it are filtered away.
func Separator() ui.Element {
	m := current()
	if m != nil {
		shown := m.shown
		m.shown = false
		if !shown {
			return ui.Box().Style(style.Height(0), style.Margin(0))
		}
	}
	return ui.Box().Style(
		style.Height(1),
		style.Width(style.Fill),
		style.Margin(0, -4, 0, -4),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
	)
}

// Item draws one action row inside a Command; its index registers itself in
// build order.
func Item(label string, p ItemProps) ui.Element {
	tk := theme.TokensOf()
	m := current()
	idx := 0
	show := true
	if m != nil {
		idx = m.idx
		m.idx++
		show = matches(m.query, label)
		if show {
			m.matches = append(m.matches, idx)
			if !p.Disabled {
				m.enabled = append(m.enabled, idx)
				if p.OnSelect != nil {
					m.actions[idx] = p.OnSelect
				}
			}
		}
	}
	if !show {
		return ui.Element{}
	}

	radius := tk.Radius - 4
	if m != nil && m.dialog {
		radius = tk.Radius
	}
	attrs := []style.Attr{
		style.Align(style.Center),
		style.Gap(8),
		style.Padding(6, 8),
		style.Radius(radius),
		style.Width(style.Fill),
	}
	if p.Disabled {
		attrs = append(attrs, style.Opacity(0.5))
	} else {
		attrs = append(attrs, style.Cursor(style.CursorPointer))
		if m != nil {
			attrs = append(attrs, style.Background(func() style.Color {
				if m.s.Highlighted.Get() == idx {
					return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })
				}
				return style.Transparent
			}))
		}
	}
	row := ui.Row().Style(attrs...)
	if m != nil && !p.Disabled {
		ui.Watch(func() bool { return m.s.Highlighted.Get() == idx }, func(selected, _ bool) {
			if selected {
				row.ScrollIntoView(ui.ScrollIntoViewOptions{})
			}
		})
	}
	fg := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
	row.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(style.FontSize(16), style.TextColor(fg), style.NoShrink(true))
		}
		ui.Text(label).Style(style.SingleLine(true), style.FontSize(14), style.FixedLineHeight(20), style.TextColor(fg))
		if p.Shortcut != "" {
			ui.Row().Style(style.Grow(1), style.Justify(style.End)).Children(func() {
				ui.Text(p.Shortcut).Style(
					style.SingleLine(true),
					style.FontSize(12),
					style.LetterSpacing(1.2),
					style.FixedLineHeight(16),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			})
		}
	})
	if !p.Disabled && m != nil {
		row.OnHover(func(in bool) {
			if in && m.s.Highlighted.Peek() != idx {
				m.s.Highlighted.Set(idx)
			}
		})
		row.OnClick(func() {
			m.s.Chosen.Set(idx)
			if p.OnSelect != nil {
				p.OnSelect()
			}
		})
	}
	return row
}

// Dialog shows the palette in a modal, as CommandDialog: a rounded panel
// with no padding of its own around the Command.
func Dialog(open *ui.Signal[bool], s *State, p Props, groups func()) {
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 448
	}
	p.Width = w
	p.Dialog = true
	modal.Show(open, 100*time.Millisecond, func(panel ui.Element, away func() float32) {
		panel.Style(
			style.Width(w),
			style.MaxWidth(style.Percent(90)),
			style.MaxHeight(style.Percent(90)),
			style.Padding(0),
			style.Radius(tk.Radius+4),
			style.Overflow(style.Clip),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
			style.Shadow(
				style.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, 0.1)},
				style.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, 0.1)},
			),
		)
		modal.SetOpacity(panel, away)
		modal.SetZoom(panel, away)
		panel.Children(func() {
			box := Command(s, p, groups)
			box.Style(style.BorderWidth(0), style.BorderColor(style.Transparent), style.Radius(0), style.Grow(1), style.MinHeight(0))
		})
	})
}
