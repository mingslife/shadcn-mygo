// Package combobox is the shadcn/ui Combobox for MyGo: a text field that
// filters its options as the user types, choosing one into the caller's
// string. Typing and searching happen in place, as in the base UI version,
// and the list opens below the field. Groups, custom item rows, multiple
// selection with chips, a clear button and a button-triggered popup
// compose through Props.
package combobox

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the combobox's own: what its field holds and the option under the
// highlight.
type State struct {
	// Query is the field's text, which filters the options.
	Query string
	// Highlighted is the index, among the options shown, that Enter chooses;
	// -1 for none.
	Highlighted int
}

// Group is one labelled run of options, as ComboboxGroup with ComboboxLabel;
// a separator divides it from the next.
type Group struct {
	Label   string
	Options []string
}

// Props configures the field and its list.
type Props struct {
	// Options lists the choices; the field's text filters them by substring.
	Options []string
	// Groups lists labelled runs instead of Options, as ComboboxGroup.
	Groups []Group
	// Placeholder shows in the field while its text is empty.
	Placeholder string
	// Empty shows when no option matches; "No items found." by default.
	Empty string
	// Width sets the field and the list's width; 0 uses 224.
	Width float32
	// Title names the field for assistive technology.
	Title string
	// ShowClear adds an × that empties the choice when one is made.
	ShowClear bool
	// Invalid rings the field with the destructive color, as aria-invalid.
	Invalid bool
	// Disabled fades the field and stops it responding.
	Disabled bool
	// AutoHighlight highlights the first match as the query filters, so
	// Enter takes it at once.
	AutoHighlight bool
	// Item, when set, draws one option's row content (the row's padding and
	// highlight stay the combobox's), as a custom ComboboxItem child; the
	// option string is the itemToStringValue label.
	Item func(c *ui.Context, opt string)
	// Addon draws a leading glyph inside the field, as InputGroupAddon.
	Addon *ui.SVG
	// Popup moves the field into the list below a button trigger showing
	// the choice, as ComboboxTrigger with ComboboxInput inside the content.
	Popup bool
}

var (
	chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))
	clearIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
	checkIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
)

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// life is what a combobox did last frame: opening clears the field so that
// every option shows, and closing puts the chosen one back.
type life struct{ open bool }

var lives = map[*bool]*life{}

// flat returns the options in list order, groups flattened, so the highlight
// index walks across group boundaries.
func flat(p Props) []string {
	if len(p.Groups) == 0 {
		return p.Options
	}
	var out []string
	for _, g := range p.Groups {
		out = append(out, g.Options...)
	}
	return out
}

// Combobox draws the field and the list under it while *open, choosing into
// selected. The caller's open flag is honoured but not required: pressing the
// field, typing in it, or pressing the chevron opens the list.
func Combobox(c *ui.Context, selected *string, open *bool, s *State, p Props) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 224
	}
	l := lives[open]
	if l == nil {
		l = &life{open: *open}
		lives[open] = l
	}
	if *open && !l.open {
		s.Query, s.Highlighted = "", -1
	}
	if !*open && l.open && !p.Popup {
		s.Query = *selected
	}
	l.open = *open

	options := flat(p)
	shown := make([]string, 0, len(options))
	for _, opt := range options {
		if containsFold(opt, s.Query) {
			shown = append(shown, opt)
		}
	}
	if p.AutoHighlight && len(shown) > 0 && s.Highlighted < 0 {
		s.Highlighted = 0
	}

	choose := func(opt string) {
		*selected = opt
		s.Query = opt
		s.Highlighted = -1
		*open = false
		l.open = false
	}

	var field, chevron ui.Element
	buildField := func(insidePanel bool) {
		field = ui.TextInputBase(c, &s.Query).Height(30).Grow(1).FontSize(14).
			TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		if p.Title != "" {
			field.Label(p.Title)
		}
		if p.Disabled {
			// The shell fades the whole field at 0.5; the input must not
			// dim again inside it.
			field.Disabled(true).DimDisabled(false)
		}
		if !insidePanel {
			chevron = ui.ButtonBase(c).Size(16, 16).Radius(tk.Radius - 4).
				FocusRing(false).TabStop(false).Cursor(ui.CursorPointer).
				Background(ui.Transparent)
			chevron.Children(func() {
				ui.Icon(c, chevronDown).FontSize(16).TextColor(tk.MutedForeground)
			})
		}
		if p.ShowClear && *selected != "" && !p.Disabled {
			x := ui.ButtonBase(c).Size(16, 16).Radius(tk.Radius - 4).
				FocusRing(false).TabStop(false).Cursor(ui.CursorPointer).
				Background(ui.Transparent).Label("Clear")
			x.Children(func() {
				ui.Icon(c, clearIcon).FontSize(14).TextColor(tk.MutedForeground)
			})
			if x.Clicked() {
				*selected, s.Query = "", ""
				s.Highlighted = -1
			}
		}
	}

	shell := func() ui.Element {
		row := ui.Row(c).AlignItems(ui.Center).Height(32).Width(w).PaddingX(10).Gap(6).
			Radius(tk.Radius).FocusRing(false).Transition(transition)
		bg := ui.Transparent
		if tk.Dark {
			bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
		}
		row.Background(bg)
		row.Children(func() {
			if p.Addon != nil {
				ui.Icon(c, p.Addon).FontSize(16).TextColor(tk.MutedForeground).Shrink(0)
			}
			buildField(false)
		})
		if p.Disabled {
			row.Opacity(0.5)
		} else {
			switch {
			case field.PressedInside():
				if !*open {
					*open = true
					s.Query, s.Highlighted = "", -1
				}
			case chevron.Clicked():
				*open = !*open
				if *open {
					s.Query, s.Highlighted = "", -1
					field.Focus()
				}
			}
			if field.Changed() && !*open {
				*open = true
			}
		}
		switch {
		case p.Invalid:
			ring := tk.Destructive.Alpha(0.2)
			border := tk.Destructive
			if tk.Dark {
				ring = tk.Destructive.Alpha(0.4)
				border = tk.Destructive.Alpha(0.5)
			}
			row.Border(1, border)
			if row.FocusWithin() {
				row.Shadow(0, 0, 0, 3, ring)
			}
		case row.FocusWithin():
			row.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
		default:
			row.Border(1, tk.Input)
		}
		return row
	}

	var anchor ui.Element
	if p.Popup {
		// The button trigger shows the choice; the field lives in the panel.
		label := *selected
		if label == "" {
			label = p.Placeholder
		}
		btn := ui.Row(c).AlignItems(ui.Center).Height(32).Width(w).PaddingX(10).Gap(6).
			Radius(tk.Radius).FocusRing(false).Cursor(ui.CursorPointer).
			Border(1, tk.Input).Background(tk.Background).Transition(transition)
		if p.Title != "" {
			btn.Label(p.Title)
		}
		btn.Children(func() {
			color := tk.Foreground
			if *selected == "" {
				color = tk.MutedForeground
			}
			ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(color)
			ui.Icon(c, chevronDown).FontSize(16).TextColor(tk.MutedForeground)
		})
		if btn.Clicked() {
			*open = !*open
			s.Query, s.Highlighted = "", -1
			c.Invalidate()
		}
		anchor = btn
	} else {
		anchor = shell()
	}

	// The highlight moved since the last frame: bring it into view once,
	// as the arrow keys walk past the scrolled edge.
	prevHi := ui.Local(anchor, "prevHi", func() int { return -1 })
	moved := *prevHi != s.Highlighted
	*prevHi = s.Highlighted

	ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		panel.Width(w).Padding(4).Gap(2).Radius(tk.Radius+2).Clip().Margin(4, 0, 0, 0).Background(tk.Background).Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		panel.Children(func() {
			if p.Popup {
				// The search field wears the input-group look: a bordered
				// input/30 box inset by 4, as ComboboxInput in the content.
				search := ui.Row(c).AlignItems(ui.Center).Height(32).PaddingX(8).Gap(6).
					FillWidth().Shrink(0).Radius(tk.Radius).
					Border(1, tk.Input.Alpha(0.3)).
					Background(theme.Over(tk.Background, tk.Input.Alpha(0.3)))
				search.Children(func() { buildField(true) })
				if search.FocusWithin() {
					search.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
				}
			}
			if len(shown) == 0 {
				empty := p.Empty
				if empty == "" {
					empty = "No items found."
				}
				ui.Text(c, empty).FontSize(14).Padding(6, 8).
					TextColor(tk.MutedForeground)
				return
			}
			idx := 0
			drawItem := func(opt string) {
				i := idx
				idx++
				item := ui.Row(c).AlignItems(ui.Center).Padding(6, 8).
					Radius(tk.Radius - 4).Cursor(ui.CursorPointer).FillWidth()
				fg := tk.Foreground
				if s.Highlighted == i {
					item.Background(tk.Accent)
					fg = tk.AccentForeground
					if moved {
						item.ScrollIntoView()
					}
				}
				item.Children(func() {
					if p.Item != nil {
						p.Item(c, opt)
					} else {
						ui.Text(c, opt).SingleLine().Grow(1).FontSize(14).TextColor(fg)
					}
					// The chosen item carries a check, as ComboboxItemIndicator.
					if p.Item == nil && opt == *selected {
						ui.Icon(c, checkIcon).FontSize(14).TextColor(fg).Shrink(0)
					}
				})
				// The flip lands after this row was built with the old
				// highlight: request the next frame at once, or the wash
				// trails the pointer until another event arrives.
				if item.Hovered() && s.Highlighted != i {
					s.Highlighted = i
					c.Invalidate()
				}
				if item.Clicked() {
					choose(opt)
				}
			}
			// The list scrolls past max-h-72 less the search row, with no
			// scrollbar, as cn-combobox-list.
			list := ui.Scroll(c).MaxHeight(252).FillWidth().Shrink(0).Scrollbars(false)
			st := ui.Local(list, "listScroll", func() ui.ScrollState { return ui.ScrollState{} })
			list.TrackScroll(st)
			list.Children(func() {
				if len(p.Groups) == 0 {
					for _, opt := range shown {
						drawItem(opt)
					}
				} else {
					first := true
					for _, g := range p.Groups {
						var matches []string
						for _, opt := range g.Options {
							if containsFold(opt, s.Query) {
								matches = append(matches, opt)
							}
						}
						if len(matches) == 0 {
							continue
						}
						if !first {
							ui.Box(c).Height(1).FillWidth().MarginY(4).
								Background(tk.Border)
						}
						first = false
						ui.Text(c, g.Label).FontSize(12).FontWeight(500).
							Padding(6, 8).TextColor(tk.MutedForeground)
						for _, opt := range matches {
							drawItem(opt)
						}
					}
				}
			})
		})
	})

	if !p.Disabled && *open && len(shown) > 0 {
		switch {
		case field.Shortcut(0, ui.KeyDown):
			s.Highlighted = (s.Highlighted + 1) % len(shown)
		case field.Shortcut(0, ui.KeyUp):
			if s.Highlighted <= 0 {
				s.Highlighted = len(shown) - 1
			} else {
				s.Highlighted--
			}
		case field.Submitted():
			if s.Highlighted >= 0 && s.Highlighted < len(shown) {
				choose(shown[s.Highlighted])
			}
		}
	}
	return anchor
}

// Multiple is the chips combobox: chosen options sit as removable chips in
// the field, the query filters beside them, and choosing toggles membership
// without closing the list.
func Multiple(c *ui.Context, selected *[]string, open *bool, s *State, p Props) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 320
	}
	has := func(opt string) bool {
		for _, v := range *selected {
			if v == opt {
				return true
			}
		}
		return false
	}
	shown := make([]string, 0, len(p.Options))
	for _, opt := range p.Options {
		if containsFold(opt, s.Query) {
			shown = append(shown, opt)
		}
	}
	if p.AutoHighlight && len(shown) > 0 && s.Highlighted < 0 {
		s.Highlighted = 0
	}
	toggle := func(opt string) {
		if has(opt) {
			out := (*selected)[:0]
			for _, v := range *selected {
				if v != opt {
					out = append(out, v)
				}
			}
			*selected = out
		} else {
			*selected = append(*selected, opt)
		}
		s.Query, s.Highlighted = "", -1
	}

	row := ui.Row(c).AlignItems(ui.Center).Wrap().MinHeight(32).Width(w).
		Padding(4, 4).Gap(4).Radius(tk.Radius).FocusRing(false).Transition(transition)
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	row.Background(bg)
	var field ui.Element
	row.Children(func() {
		for _, v := range *selected {
			v := v
			chip := ui.Row(c).AlignItems(ui.Center).Height(21).PaddingX(6).Gap(4).
				Radius(4).Background(tk.Muted).Shrink(0)
			chip.Children(func() {
				ui.Text(c, v).SingleLine().FontSize(12).FontWeight(500).TextColor(tk.Foreground)
				x := ui.ButtonBase(c).Size(14, 14).Center().Radius(2).
					FocusRing(false).TabStop(false).Cursor(ui.CursorPointer).
					Background(ui.Transparent).Opacity(0.5).Label("Remove " + v)
				if x.Hovered() {
					x.Opacity(1)
				}
				x.Children(func() {
					ui.Icon(c, clearIcon).FontSize(10).TextColor(tk.Foreground)
				})
				if x.Clicked() {
					toggle(v)
					c.Invalidate()
				}
			})
		}
		field = ui.TextInputBase(c, &s.Query).Height(24).Grow(1).MinWidth(60).FontSize(14).
			TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
		// With chips already chosen the placeholder would repeat the field's
		// purpose beside them; show it only while nothing is chosen.
		if p.Placeholder != "" && len(*selected) == 0 {
			field.Placeholder(p.Placeholder)
		}
		if p.Title != "" {
			field.Label(p.Title)
		}
	})
	if field.PressedInside() && !*open {
		*open = true
		s.Highlighted = -1
	}
	if field.Changed() && !*open {
		*open = true
	}
	if row.FocusWithin() {
		row.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	} else {
		row.Border(1, tk.Input)
	}

	prevHi := ui.Local(row, "prevHi", func() int { return -1 })
	moved := *prevHi != s.Highlighted
	*prevHi = s.Highlighted

	ui.PopoverBase(c, row, open, func(panel ui.Element) {
		panel.Width(w).Padding(4).Gap(2).Radius(tk.Radius+2).Clip().Margin(4, 0, 0, 0).
			Background(tk.Background).Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		panel.Children(func() {
			if len(shown) == 0 {
				empty := p.Empty
				if empty == "" {
					empty = "No items found."
				}
				ui.Text(c, empty).FontSize(14).Padding(6, 8).
					TextColor(tk.MutedForeground)
				return
			}
			list := ui.Scroll(c).MaxHeight(252).FillWidth().Shrink(0).Scrollbars(false)
			st := ui.Local(list, "listScroll", func() ui.ScrollState { return ui.ScrollState{} })
			list.TrackScroll(st)
			list.Children(func() {
				for i, opt := range shown {
					i, opt := i, opt
					item := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(6, 8).
						Radius(tk.Radius - 4).Cursor(ui.CursorPointer).FillWidth()
					fg := tk.Foreground
					if s.Highlighted == i {
						item.Background(tk.Accent)
						fg = tk.AccentForeground
						if moved {
							item.ScrollIntoView()
						}
					}
					item.Children(func() {
						ui.Text(c, opt).SingleLine().Grow(1).FontSize(14).TextColor(fg)
						if has(opt) {
							ui.Icon(c, checkIcon).FontSize(14).TextColor(fg)
						}
					})
					if item.Hovered() && s.Highlighted != i {
						s.Highlighted = i
						c.Invalidate()
					}
					if item.Clicked() {
						toggle(opt)
						c.Invalidate()
					}
				}
			})
		})
	})

	if *open && len(shown) > 0 {
		switch {
		case field.Shortcut(0, ui.KeyDown):
			s.Highlighted = (s.Highlighted + 1) % len(shown)
		case field.Shortcut(0, ui.KeyUp):
			if s.Highlighted <= 0 {
				s.Highlighted = len(shown) - 1
			} else {
				s.Highlighted--
			}
		case field.Submitted():
			if s.Highlighted >= 0 && s.Highlighted < len(shown) {
				toggle(shown[s.Highlighted])
			}
		}
	}
	return row
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}
