// Package combobox is the shadcn/ui Combobox for MyGo: a text field that
// filters its options as the user types, choosing one into the caller's
// string signal. Typing and searching happen in place, as in the base UI version,
// and the list opens below the field. Groups, custom item rows, multiple
// selection with chips, a clear button and a button-triggered popup
// compose through Props.
package combobox

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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

// NewState initializes a State with reactive signals.
func NewState() *State {
	return &State{
		Query:       ui.NewSignal(""),
		Highlighted: ui.NewSignal(-1),
	}
}

func (s *State) init() {
	if s.Query == nil {
		s.Query = ui.NewSignal("")
	}
	if s.Highlighted == nil {
		s.Highlighted = ui.NewSignal(-1)
	}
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
	Item func(opt string)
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

var transition = ui.Transition{
	Animation: ui.Animation{
		Duration: 150 * time.Millisecond,
		Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	},
	Colors: true,
}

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

// Combobox draws the field and the list under it while open is true, choosing into
// selected. Pressing the field, typing in it, or pressing the chevron opens the list.
func Combobox(selected *ui.Signal[string], open *ui.Signal[bool], s *State, p Props) ui.Element {
	rtl := direction.RTL()
	if s == nil {
		s = NewState()
	} else {
		s.init()
	}
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 215
	}
	options := flat(p)
	shownOptions := func(q string) []string {
		out := make([]string, 0, len(options))
		for _, opt := range options {
			if containsFold(opt, q) {
				out = append(out, opt)
			}
		}
		return out
	}

	ui.Watch(open.Get, func(isOpen, _ bool) {
		if isOpen {
			s.Query.Set("")
			if p.AutoHighlight && len(options) > 0 {
				s.Highlighted.Set(0)
			} else {
				s.Highlighted.Set(-1)
			}
		} else if !p.Popup {
			s.Query.Set(selected.Peek())
		}
	})

	choose := func(opt string) {
		selected.Set(opt)
		s.Query.Set(opt)
		s.Highlighted.Set(-1)
		open.Set(false)
	}

	bindFieldKeys := func(field *ui.TextInputElement) {
		field.OnChange(func() {
			if !p.Disabled && !open.Peek() {
				open.Set(true)
			}
			if p.AutoHighlight {
				sh := shownOptions(s.Query.Peek())
				if len(sh) > 0 {
					s.Highlighted.Set(0)
				} else {
					s.Highlighted.Set(-1)
				}
			}
		})
		field.OnShortcut(0, ui.KeyDown, func() {
			if p.Disabled || !open.Peek() {
				return
			}
			sh := shownOptions(s.Query.Peek())
			if len(sh) > 0 {
				s.Highlighted.Set((s.Highlighted.Peek() + 1) % len(sh))
			}
		})
		field.OnShortcut(0, ui.KeyUp, func() {
			if p.Disabled || !open.Peek() {
				return
			}
			sh := shownOptions(s.Query.Peek())
			if len(sh) > 0 {
				hi := s.Highlighted.Peek()
				if hi <= 0 {
					s.Highlighted.Set(len(sh) - 1)
				} else {
					s.Highlighted.Set(hi - 1)
				}
			}
		})
		field.OnSubmit(func() {
			if p.Disabled || !open.Peek() {
				return
			}
			sh := shownOptions(s.Query.Peek())
			hi := s.Highlighted.Peek()
			if hi >= 0 && hi < len(sh) {
				choose(sh[hi])
			}
		})
	}

	buildField := func(insidePanel bool) *ui.TextInputElement {
		field := ui.TextInputBase(s.Query)
		field.Style(
			style.Height(30),
			style.Grow(1),
			style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			style.BorderWidth(0),
			style.BorderColor(style.Transparent),
			style.Background(style.Transparent),
		).FocusRing(false)
		if p.Placeholder != "" {
			field.Placeholder(p.Placeholder)
		}
		if p.Title != "" {
			field.Label(p.Title)
		}
		if p.Disabled {
			field.Disabled(true)
		} else {
			bindFieldKeys(field)
			if !insidePanel {
				field.OnPressInside(func() {
					if !open.Peek() {
						open.Set(true)
					}
				})
			}
		}
		if !insidePanel {
			chevron := ui.ButtonBase().Style(
				style.Width(16),
				style.Height(16),
				style.Radius(tk.Radius-4),
				style.Cursor(style.CursorPointer),
				style.Background(style.Transparent),
			).FocusRing(false).TabStop(false)
			chevron.Children(func() {
				ui.Icon(chevronDown).Style(
					style.FontSize(16),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
				)
			})
			if !p.Disabled {
				chevron.OnClick(func() {
					next := !open.Peek()
					open.Set(next)
					if next {
						field.Focus()
					}
				})
			}
		}
		if p.ShowClear && !p.Disabled {
			ui.Show(func() bool { return selected.Get() != "" }, func() {
				x := ui.ButtonBase().Style(
					style.Width(16),
					style.Height(16),
					style.Radius(tk.Radius-4),
					style.Cursor(style.CursorPointer),
					style.Background(style.Transparent),
				).FocusRing(false).TabStop(false).Label("Clear")
				x.Children(func() {
					ui.Icon(clearIcon).Style(
						style.FontSize(14),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
					)
				})
				x.OnClick(func() {
					selected.Set("")
					s.Query.Set("")
					s.Highlighted.Set(-1)
				})
			})
		}
		return field
	}

	var anchor ui.Element
	if p.Popup {
		btn := ui.Row().Style(
			style.Align(style.Center),
			style.Height(32),
			style.Width(w),
			style.Padding(0, 10, 0, 10),
			style.Gap(6),
			style.Radius(tk.Radius),
			style.Cursor(style.CursorPointer),
			style.BorderWidth(1),
			style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.3))
				}
				return t.Background
			})),
			style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.5))
				}
				return t.Muted
			}))),
			ui.Animate(&transition),
		).FocusRing(false)
		if p.Title != "" {
			btn.Label(p.Title)
		}
		btn.Children(func() {
			ui.Text(func() string {
				if v := selected.Get(); v != "" {
					return v
				}
				return p.Placeholder
			}).Style(
				style.SingleLine(true),
				style.Grow(1),
				style.FontSize(14),
				style.TextColor(func() style.Color {
					if selected.Get() != "" {
						return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
					}
					return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })
				}),
			)
			ui.Icon(chevronDown).Style(
				style.FontSize(16),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
			)
		})
		if !p.Disabled {
			btn.OnClick(func() {
				open.Set(!open.Peek())
			})
		}
		anchor = btn
	} else {
		rowAttrs := []style.Attr{
			style.Align(style.Center),
			style.Height(32),
			style.Width(w),
			style.Padding(0, 10, 0, 10),
			style.Gap(6),
			style.Radius(tk.Radius),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
				if t.Dark {
					return theme.Over(t.Background, t.Input.Alpha(0.3))
				}
				return style.Transparent
			})),
			style.BorderWidth(1),
			ui.Animate(&transition),
		}
		if p.Disabled {
			rowAttrs = append(rowAttrs, style.Opacity(0.5))
		}
		if p.Invalid {
			border := theme.Adaptive(func(t *theme.Tokens) style.Color {
				if t.Dark {
					return t.Destructive.Alpha(0.5)
				}
				return t.Destructive
			})
			ring := theme.Adaptive(func(t *theme.Tokens) style.Color {
				if t.Dark {
					return t.Destructive.Alpha(0.4)
				}
				return t.Destructive.Alpha(0.2)
			})
			rowAttrs = append(rowAttrs,
				style.BorderColor(border),
				style.FocusWithin(style.Shadow(style.BoxShadow{Spread: 3, Color: ring})),
			)
		} else {
			rowAttrs = append(rowAttrs,
				style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input })),
				style.FocusWithin(
					style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })),
					style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}),
				),
			)
		}
		row := ui.Row().Style(rowAttrs...).FocusRing(false)
		row.Children(func() {
			if p.Addon != nil {
				ui.Icon(p.Addon).Style(
					style.FontSize(16),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
					style.NoShrink(true),
				)
			}
			buildField(false)
		})
		anchor = row
	}

	scroll := ui.NewScrollState()
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		panel.Style(
			style.Width(w+28),
			style.Padding(0),
			style.Gap(0),
			style.Radius(tk.Radius),
			style.Overflow(style.Clip),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
			style.Shadow(
				style.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })},
				style.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)},
				style.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: style.RGBA(0, 0, 0, 0.1)},
			),
		)
		panel.Children(func() {
			if p.Popup {
				ui.Column().Style(style.Padding(4, 4, 0, 4), style.Width(style.Fill), style.NoShrink(true)).Children(func() {
					search := ui.Row().Style(
						style.Align(style.Center),
						style.Height(32),
						style.PaddingStart(8),
						style.Width(style.Fill),
						style.NoShrink(true),
						style.Radius(tk.Radius),
						style.BorderWidth(1),
						style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Input.Alpha(0.3) })),
						style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return theme.Over(t.Popover, t.Input.Alpha(0.3)) })),
						style.FocusWithin(
							style.BorderColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring })),
							style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}),
						),
					)
					search.Children(func() {
						f := buildField(true)
						f.Style(style.PaddingStart(6))
						f.AutoFocus()
					})
				})
			}

			ui.Dynamic(func() {
				q := s.Query.Get()
				shown := shownOptions(q)
				if len(shown) == 0 {
					empty := p.Empty
					if empty == "" {
						empty = "No items found."
					}
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(8, 0, 8, 0)).Children(func() {
						ui.Text(empty).Style(style.FontSize(14), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })))
					})
					return
				}

				idx := 0
				drawItem := func(opt string) {
					i := idx
					idx++
					fg := func() style.Color {
						if s.Highlighted.Get() == i {
							return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.AccentForeground })
						}
						return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
					}
					item := ui.Row().Style(
						style.Align(style.Center),
						style.Gap(8),
						style.Padding(4, 32, 4, 6),
						style.Radius(tk.Radius-2),
						style.Cursor(style.CursorPointer),
						style.Width(style.Fill),
						style.Background(func() style.Color {
							if s.Highlighted.Get() == i {
								return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent })
							}
							return style.Transparent
						}),
					)
					ui.Watch(func() bool { return s.Highlighted.Get() == i }, func(hi, _ bool) {
						if hi {
							item.ScrollIntoView(ui.ScrollIntoViewOptions{})
						}
					})
					item.Children(func() {
						if p.Item != nil {
							p.Item(opt)
						} else {
							ui.Text(opt).Style(style.SingleLine(true), style.Grow(1), style.FontSize(14), style.FixedLineHeight(20), style.TextColor(fg))
						}
						ui.Show(func() bool { return selected.Get() == opt }, func() {
							ui.Box().Style(style.Position(style.Absolute), style.Right(8), style.Width(16), style.Height(16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
								ui.Icon(checkIcon).Style(style.FontSize(16), style.TextColor(fg), style.NoShrink(true))
							})
						})
					})
					item.OnHover(func(in bool) {
						if in && s.Highlighted.Peek() != i {
							s.Highlighted.Set(i)
						}
					})
					item.OnClick(func() {
						choose(opt)
					})
				}

				list := ui.ScrollView().Style(style.MaxHeight(252), style.Width(style.Fill), style.Padding(4), style.NoShrink(true)).Scrollbars(false).TrackScroll(scroll)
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
								if containsFold(opt, q) {
									matches = append(matches, opt)
								}
							}
							if len(matches) == 0 {
								continue
							}
							if !first {
								ui.Box().Style(
									style.Height(1),
									style.Width(style.Fill),
									style.Margin(4, -4, 4, -4),
									style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Border })),
								)
							}
							first = false
							ui.Text(g.Label).Style(
								style.FontSize(12),
								style.FixedLineHeight(16),
								style.Padding(6, 8),
								style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })),
							)
							for _, opt := range matches {
								drawItem(opt)
							}
						}
					}
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 4})

	return anchor
}

// Multiple is the chips combobox: chosen options sit as removable chips in
// the field, the query filters beside them, and choosing toggles membership
// without closing the list.
func Multiple(selected *ui.Signal[[]string], open *ui.Signal[bool], s *State, p Props) ui.Element {
	rtl := direction.RTL()
	if s == nil {
		s = NewState()
	} else {
		s.init()
	}
	tk := theme.TokensOf()
	w := p.Width
	if w == 0 {
		w = 320
	}
	has := func(opt string) bool {
		return slices.Contains(selected.Get(), opt)
	}
	shownOptions := func(q string) []string {
		out := make([]string, 0, len(p.Options))
		for _, opt := range p.Options {
			if containsFold(opt, q) {
				out = append(out, opt)
			}
		}
		return out
	}
	toggle := func(opt string) {
		cur := selected.Peek()
		if slices.Contains(cur, opt) {
			out := make([]string, 0, len(cur))
			for _, v := range cur {
				if v != opt {
					out = append(out, v)
				}
			}
			selected.Set(out)
		} else {
			out := append(slices.Clone(cur), opt)
			selected.Set(out)
		}
		s.Query.Set("")
		s.Highlighted.Set(-1)
	}

	row := ui.Row().Style(
		style.Align(style.Center),
		style.Wrap(true),
		style.MinHeight(32),
		style.Width(w),
		style.Padding(4, 4),
		style.Gap(4),
		style.Radius(tk.Radius),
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
			style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Ring.Alpha(0.5) })}),
		),
		ui.Animate(&transition),
	).FocusRing(false)

	row.Children(func() {
		ui.Dynamic(func() {
			for _, v := range selected.Get() {
				v := v
				chip := ui.Row().Style(
					style.Align(style.Center),
					style.Height(21),
					style.Padding(0, 0, 0, 6),
					style.Gap(4),
					style.Radius(tk.Radius-4),
					style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
					style.NoShrink(true),
				)
				chip.Children(func() {
					ui.Text(v).Style(
						style.SingleLine(true),
						style.FontSize(12),
						style.FontWeight(500),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
					)
					x := ui.ButtonBase().Style(
						style.Width(14),
						style.Height(14),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Radius(2),
						style.Cursor(style.CursorPointer),
						style.Background(style.Transparent),
						style.Opacity(0.5),
						style.Hover(style.Opacity(1)),
					).FocusRing(false).TabStop(false).Label("Remove " + v)
					x.Children(func() {
						ui.Icon(clearIcon).Style(
							style.FontSize(10),
							style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
						)
					})
					x.OnClick(func() {
						toggle(v)
					})
				})
			}
		})

		field := ui.TextInputBase(s.Query)
		field.Style(
			style.Height(24),
			style.Grow(1),
			style.MinWidth(60),
			style.FontSize(14),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			style.BorderWidth(0),
			style.BorderColor(style.Transparent),
			style.Background(style.Transparent),
		).FocusRing(false)
		if p.Placeholder != "" {
			field.Placeholder(func() string {
				if len(selected.Get()) == 0 {
					return p.Placeholder
				}
				return ""
			})
		}
		if p.Title != "" {
			field.Label(p.Title)
		}
		field.OnPressInside(func() {
			if !open.Peek() {
				open.Set(true)
				s.Highlighted.Set(-1)
			}
		})
		field.OnChange(func() {
			if !open.Peek() {
				open.Set(true)
			}
			if p.AutoHighlight {
				sh := shownOptions(s.Query.Peek())
				if len(sh) > 0 {
					s.Highlighted.Set(0)
				} else {
					s.Highlighted.Set(-1)
				}
			}
		})
		field.OnShortcut(0, ui.KeyDown, func() {
			if !open.Peek() {
				return
			}
			sh := shownOptions(s.Query.Peek())
			if len(sh) > 0 {
				s.Highlighted.Set((s.Highlighted.Peek() + 1) % len(sh))
			}
		})
		field.OnShortcut(0, ui.KeyUp, func() {
			if !open.Peek() {
				return
			}
			sh := shownOptions(s.Query.Peek())
			if len(sh) > 0 {
				hi := s.Highlighted.Peek()
				if hi <= 0 {
					s.Highlighted.Set(len(sh) - 1)
				} else {
					s.Highlighted.Set(hi - 1)
				}
			}
		})
		field.OnSubmit(func() {
			if !open.Peek() {
				return
			}
			sh := shownOptions(s.Query.Peek())
			hi := s.Highlighted.Peek()
			if hi >= 0 && hi < len(sh) {
				toggle(sh[hi])
			}
		})
	})

	scroll := ui.NewScrollState()
	ui.PopoverBase(row, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		panel.Style(
			style.Width(w),
			style.Padding(0),
			style.Gap(0),
			style.Radius(tk.Radius),
			style.Overflow(style.Clip),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Popover })),
			style.Shadow(
				style.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground.Alpha(0.1) })},
				style.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: style.RGBA(0, 0, 0, 0.1)},
				style.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: style.RGBA(0, 0, 0, 0.1)},
			),
		)
		panel.Children(func() {
			ui.Dynamic(func() {
				shown := shownOptions(s.Query.Get())
				if len(shown) == 0 {
					empty := p.Empty
					if empty == "" {
						empty = "No items found."
					}
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.Center), style.Padding(8, 0, 8, 0)).Children(func() {
						ui.Text(empty).Style(style.FontSize(14), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.MutedForeground })))
					})
					return
				}
				list := ui.ScrollView().Style(style.MaxHeight(252), style.Width(style.Fill), style.Padding(4), style.NoShrink(true)).Scrollbars(false).TrackScroll(scroll)
				list.Children(func() {
					for i, opt := range shown {
						i, opt := i, opt
						fg := func() style.Color {
							if s.Highlighted.Get() == i {
								return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.AccentForeground })
							}
							return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
						}
						item := ui.Row().Style(
							style.Align(style.Center),
							style.Gap(8),
							style.Padding(4, 32, 4, 6),
							style.Radius(tk.Radius-2),
							style.Cursor(style.CursorPointer),
							style.Width(style.Fill),
							style.Background(func() style.Color {
								if s.Highlighted.Get() == i {
									return theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Accent })
								}
								return style.Transparent
							}),
						)
						ui.Watch(func() bool { return s.Highlighted.Get() == i }, func(hi, _ bool) {
							if hi {
								item.ScrollIntoView(ui.ScrollIntoViewOptions{})
							}
						})
						item.Children(func() {
							ui.Text(opt).Style(style.SingleLine(true), style.Grow(1), style.FontSize(14), style.FixedLineHeight(20), style.TextColor(fg))
							ui.Show(func() bool { return has(opt) }, func() {
								ui.Box().Style(style.Position(style.Absolute), style.Right(8), style.Width(16), style.Height(16), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
									ui.Icon(checkIcon).Style(style.FontSize(16), style.TextColor(fg))
								})
							})
						})
						item.OnHover(func(in bool) {
							if in && s.Highlighted.Peek() != i {
								s.Highlighted.Set(i)
							}
						})
						item.OnClick(func() {
							toggle(opt)
						})
					}
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 4})

	return row
}

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}
