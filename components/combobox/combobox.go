// Package combobox is the shadcn/ui Combobox for MyGo: a text field that
// filters its options as the user types, choosing one into the caller's
// string signal. Typing and searching happen in place, as in the base UI
// version, and the list opens below the field.
package combobox

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the combobox's own: what its field holds and the option under the
// highlight.
type State struct {
	// Query is the field's text, which filters the options.
	Query *ui.Signal[string]
	// Highlighted is the index, among the options shown, that Enter chooses;
	// -1 for none.
	Highlighted *ui.Signal[int]
}

// NewState creates an initialized combobox State.
func NewState() *State {
	return &State{
		Query:       ui.NewSignal(""),
		Highlighted: ui.NewSignal(-1),
	}
}

func (s *State) ensure() {
	if s.Query == nil {
		s.Query = ui.NewSignal("")
	}
	if s.Highlighted == nil {
		s.Highlighted = ui.NewSignal(-1)
	}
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

var colorTransition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
}

type shownOpt struct {
	index int
	label string
}

// Combobox draws the field and the list under it while open is true, choosing
// into selected. Pressing the field, typing in it, or pressing the chevron
// opens the list.
func Combobox(selected *ui.Signal[string], open *ui.Signal[bool], st *State, p Props) ui.Element {
	tk := theme.TokensOf()
	st.ensure()
	w := p.Width
	if w == 0 {
		w = 224
	}

	// Opening clears the field so every option shows; closing restores selected.
	ui.Watch(open.Get, func(isOpen, wasOpen bool) {
		if isOpen && !wasOpen {
			st.Query.Set("")
			st.Highlighted.Set(-1)
		} else if !isOpen && wasOpen {
			st.Query.Set(selected.Peek())
		}
	})

	shown := func() []shownOpt {
		q := st.Query.Get()
		out := make([]shownOpt, 0, len(p.Options))
		for _, opt := range p.Options {
			if containsFold(opt, q) {
				out = append(out, shownOpt{index: len(out), label: opt})
			}
		}
		return out
	}

	shownPeek := func() []string {
		q := st.Query.Peek()
		out := make([]string, 0, len(p.Options))
		for _, opt := range p.Options {
			if containsFold(opt, q) {
				out = append(out, opt)
			}
		}
		return out
	}

	choose := func(opt string) {
		selected.Set(opt)
		st.Query.Set(opt)
		st.Highlighted.Set(-1)
		open.Set(false)
	}

	row := ui.Row().Style(
		style.Align(style.Center), style.Height(32), style.Width(w),
		style.Padding(0, 10, 0, 10), style.Gap(6), style.Radius(tk.Radius),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return style.Transparent
		})),
		style.BorderWidth(1),
		style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })),
		style.FocusWithin(
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })),
			style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}),
		),
		ui.Animate(colorTransition),
	).FocusRing(false)

	var field ui.Element
	row.Children(func() {
		ti := ui.TextInputBase(st.Query)
		if p.Placeholder != "" {
			ti.Placeholder(p.Placeholder)
		}
		ti.OnSubmit(func() {
			if !open.Peek() {
				return
			}
			list := shownPeek()
			hi := st.Highlighted.Peek()
			if hi >= 0 && hi < len(list) {
				choose(list[hi])
			}
		})
		field = ti.Style(
			style.Height(30), style.Grow(1), style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			style.BorderWidth(0), style.BorderColor(style.Transparent), style.Background(style.Transparent),
		).FocusRing(false)
		if p.Title != "" {
			field.Label(p.Title)
		}
		field.OnPressInside(func() {
			if !open.Peek() {
				open.Set(true)
			}
		})
		field.OnChange(func() {
			if !open.Peek() {
				open.Set(true)
			}
		})
		field.OnShortcut(0, ui.KeyDown, func() {
			if !open.Peek() {
				return
			}
			list := shownPeek()
			if len(list) == 0 {
				return
			}
			st.Highlighted.Set((st.Highlighted.Peek() + 1) % len(list))
		})
		field.OnShortcut(0, ui.KeyUp, func() {
			if !open.Peek() {
				return
			}
			list := shownPeek()
			if len(list) == 0 {
				return
			}
			hi := st.Highlighted.Peek()
			if hi <= 0 {
				st.Highlighted.Set(len(list) - 1)
			} else {
				st.Highlighted.Set(hi - 1)
			}
		})

		chevron := ui.ButtonBase().Style(
			style.Width(16), style.Height(16), style.Radius(tk.Radius-4),
			style.Cursor(style.CursorPointer), style.Background(style.Transparent),
		).FocusRing(false).TabStop(false)
		chevron.OnClick(func() {
			next := !open.Peek()
			open.Set(next)
			if next {
				field.Focus()
			}
		})
		chevron.Children(func() {
			ui.Icon(chevronDown).Style(
				style.FontSize(16),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
			)
		})
	})

	ui.PopoverBase(row, open, func(panel ui.Element) {
		panel.Style(
			style.Width(w), style.Padding(4), style.Gap(2), style.Radius(tk.Radius+2),
			style.Overflow(style.Clip), style.Margin(4, 0, 0, 0),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
			style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })),
			style.Shadow(
				style.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: style.RGBA(0, 0, 0, 0.1)},
				style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: style.RGBA(0, 0, 0, 0.1)},
			),
		)
		panel.Children(func() {
			ui.Show(func() bool { return len(shown()) == 0 }, func() {
				empty := p.Empty
				if empty == "" {
					empty = "No items found."
				}
				ui.Text(empty).Style(
					style.FontSize(14), style.Padding(6, 8),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			}, func() {
				ui.For(shown, func(o shownOpt) string { return o.label }, func(o shownOpt) {
					item := ui.Row().Style(
						style.Align(style.Center), style.Padding(6, 8), style.Radius(tk.Radius-4),
						style.Cursor(style.CursorPointer), style.Width(style.Fill),
						style.Background(func() style.Color {
							if st.Highlighted.Get() == o.index {
								return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent })
							}
							return style.Transparent
						}),
						style.TextColor(func() style.Color {
							if st.Highlighted.Get() == o.index {
								return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.AccentForeground })
							}
							return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
						}),
					)
					item.OnHover(func(in bool) {
						if in {
							st.Highlighted.Set(o.index)
						}
					})
					item.OnClick(func() {
						choose(o.label)
					})
					item.Children(func() {
						ui.Text(o.label).Style(style.SingleLine(true), style.FontSize(14))
					})
				})
			})
		})
	})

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
