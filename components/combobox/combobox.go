// Package combobox is the shadcn/ui Combobox for MyGo: a text field that
// filters its options as the user types, choosing one into the caller's
// string. Typing and searching happen in place, as in the base UI version, and
// the list opens below the field.
package combobox

import (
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

type Props struct {
	// Options lists the choices; the field's text filters them by substring.
	Options []string
	// Placeholder shows in the field while its text is empty.
	Placeholder string
	// Empty shows when no option matches; "No items found." by default.
	Empty string
	// Width sets the field and the list's width; 0 uses 224.
	Width float32
	// Title names the field for assistive technology.
	Title string
}

var chevronDown = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
}

// life is what a combobox did last frame: opening clears the field so that
// every option shows, and closing puts the chosen one back.
type life struct{ open bool }

var lives = map[*bool]*life{}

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
	if !*open && l.open {
		s.Query = *selected
	}
	l.open = *open

	// The options the field's text leaves, which the list shows and the arrow
	// keys walk.
	shown := make([]string, 0, len(p.Options))
	for _, opt := range p.Options {
		if containsFold(opt, s.Query) {
			shown = append(shown, opt)
		}
	}

	choose := func(opt string) {
		*selected = opt
		s.Query = opt
		s.Highlighted = -1
		*open = false
		l.open = false
	}

	// The field: shadcn's input with the chevron inside its right edge.
	row := ui.Row(c).AlignItems(ui.Center).Height(32).Width(w).PaddingX(10).Gap(6).
		Radius(tk.Radius).FocusRing(false).Transition(transition)
	bg := ui.Transparent
	if tk.Dark {
		bg = theme.Over(tk.Background, tk.Input.Alpha(0.3))
	}
	row.Background(bg)
	var field, chevron ui.Element
	row.Children(func() {
		field = ui.TextInputBase(c, &s.Query).Height(30).Grow(1).FontSize(14).
			TextColor(tk.Foreground).FocusRing(false).
			Border(0, ui.Transparent).Background(ui.Transparent)
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		if p.Title != "" {
			field.Label(p.Title)
		}
		chevron = ui.ButtonBase(c).Size(16, 16).Radius(tk.Radius - 4).
			FocusRing(false).TabStop(false).Cursor(ui.CursorPointer).
			Background(ui.Transparent)
		chevron.Children(func() {
			ui.Icon(c, chevronDown).FontSize(16).TextColor(tk.MutedForeground)
		})
	})

	switch {
	case field.PressedInside():
		// Pressing the field shows every option, ready to type over.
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
	// Typing with the list shut opens it, over what was typed.
	if field.Changed() && !*open {
		*open = true
	}

	if row.FocusWithin() {
		row.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
	} else {
		row.Border(1, tk.Input)
	}

	ui.PopoverBase(c, row, open, func(panel ui.Element) {
		panel.Width(w).Padding(4).Gap(2).Radius(tk.Radius+2).Clip().Margin(4, 0, 0, 0).Background(tk.Background).Border(1, tk.Foreground.Alpha(0.1)).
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
			for i, opt := range shown {
				i, opt := i, opt
				item := ui.Row(c).AlignItems(ui.Center).Padding(6, 8).
					Radius(tk.Radius - 4).Cursor(ui.CursorPointer).FillWidth()
				fg := tk.Foreground
				if s.Highlighted == i {
					item.Background(tk.Accent)
					fg = tk.AccentForeground
				}
				item.Children(func() {
					ui.Text(c, opt).SingleLine().FontSize(14).TextColor(fg)
				})
				if item.Hovered() {
					s.Highlighted = i
				}
				if item.Clicked() {
					choose(opt)
				}
			}
		})
	})

	// The arrow keys walk the list and Enter chooses, while the field has the
	// focus and the list shows. A single-line input keeps Enter for itself, as
	// Submitted reports.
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
				choose(shown[s.Highlighted])
			}
		}
	}
	return row
}

func containsFold(s, sub string) bool {
	n := len(sub)
	if n == 0 {
		return true
	}
	for i := 0; i+n <= len(s); i++ {
		if equalFold(s[i:i+n], sub) {
			return true
		}
	}
	return false
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
