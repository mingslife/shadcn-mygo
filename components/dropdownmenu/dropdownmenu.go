// Package dropdownmenu is the shadcn/ui Dropdown Menu for MyGo: a menu opened
// by a trigger button, with items, shortcuts, checkable items, labels,
// separators and submenus.
package dropdownmenu

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// themeRTL reports whether the subtree being built goes right to left.
func themeRTL() bool { return direction.RTL() }

type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
	// AlignEnd anchors the panel's end edge to the trigger's end edge, as
	// DropdownMenuContent align="end"; the default aligns the start edges.
	AlignEnd bool
}

var entranceAnim = &ui.Transition{
	Animation:    ui.Animation{Duration: 100 * time.Millisecond, Ease: ui.CubicBezier(0.16, 1, 0.3, 1)},
	ExitDuration: 80 * time.Millisecond,
	Opacity:      true,
	Pose:         true,
}

var (
	check        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Menu anchors a panel of items to trigger while open is true; build items
// with Item, CheckItem, Label, Separator and SubMenu inside content.
func Menu(trigger ui.Element, open *ui.Signal[bool], p Props, content func()) {
	tk := theme.TokensOf()
	trigger.OnClick(func() {
		open.Set(!open.Peek())
	})
	var place []ui.Placement
	if p.AlignEnd {
		place = []ui.Placement{{Side: ui.SideBottom, Align: s.End}}
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		attrs := []s.Attr{
			s.Gap(2), s.Padding(4), s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.Shadow(
				s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
			s.Enter(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			ui.Animate(entranceAnim),
		}
		if p.Width > 0 {
			attrs = append(attrs, s.Width(p.Width))
		} else {
			attrs = append(attrs, s.MinWidth(128))
		}
		panel.Style(attrs...).Children(content)
	}, place...)
}

// ItemProps configures an item row.
type ItemProps struct {
	// Icon draws a leading glyph at 16px.
	Icon *ui.SVG
	// Shortcut shows at the right, as "⌘R": the keys the app binds itself,
	// which the menu only reports.
	Shortcut string
	// Destructive colors the row with the destructive color, its hover a
	// tenth of it.
	Destructive bool
	// Disabled fades the row to half and stops it responding.
	Disabled bool
}

// Item draws one action row; attach OnClick on the returned element to handle
// selection.
func Item(label string, p ItemProps) ui.Element {
	tk := theme.TokensOf()
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	shortcutFG := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
	if p.Destructive {
		fg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
		shortcutFG = fg
	}

	attrs := []s.Attr{
		s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(tk.Radius - 4),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Width(s.Fill),
		s.TextColor(fg),
	}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else if p.Destructive {
		hoverBG := theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Destructive.Alpha(0.2))
			}
			return theme.Over(t.Background, t.Destructive.Alpha(0.1))
		})
		attrs = append(attrs, s.Hover(s.Background(hoverBG)))
	} else {
		attrs = append(attrs, s.Hover(
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
		))
	}

	row := ui.Row().Style(attrs...)
	if p.Disabled {
		row.Disabled(true)
	}
	row.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.FontSize(16))
		}
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14))
		if p.Shortcut != "" {
			ui.Text(p.Shortcut).Style(s.SingleLine(true), s.FontSize(12), s.TextColor(shortcutFG))
		}
	})
	return row
}

// CheckItem draws a checkable row, toggling checked on click and showing a
// check at the right while checked is true.
func CheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	tk := theme.TokensOf()
	row := ui.Row().Style(
		s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(tk.Radius-4),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Width(s.Fill),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.Hover(
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
		),
	)
	row.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14))
		// The check keeps its room while unchecked, so the labels line up.
		ui.Box().Style(s.Width(16), s.Height(16)).Children(func() {
			ui.Show(checked, func() {
				ui.Icon(check).Style(s.FontSize(16))
			})
		})
	})
	return row
}

// subGrace is the hover-intent grace after the pointer leaves the row and
// the panel, so it can cross the gap between them without the panel closing.
const subGrace = 300 * time.Millisecond

// SubMenu draws the row that opens content in a panel to its right while open
// is true: on hover, as shadcn's menus, and on a click, which toggles it. The
// panel closes again a grace after the pointer leaves both the row and the
// panel, or at once on a press elsewhere or Escape.
func SubMenu(label string, open *ui.Signal[bool], content func()) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	rtl := themeRTL()

	var rowHovered, panelHovered, suppress bool
	var cancelClose func()

	cancelTimer := func() {
		if cancelClose != nil {
			cancelClose()
			cancelClose = nil
		}
	}
	scheduleClose := func() {
		cancelTimer()
		cancelClose = c.After(subGrace, func() {
			if !rowHovered && !panelHovered {
				open.Set(false)
			}
		})
	}
	ui.OnCleanup(cancelTimer)

	row := ui.Row().Style(
		s.Align(s.Center), s.Gap(6), s.Padding(4, 6), s.Radius(tk.Radius-4),
		s.Cursor(s.CursorPointer), s.NoShrink(true), s.Width(s.Fill),
		s.Background(func() s.Color {
			if open.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })
			}
			return s.Transparent
		}),
		s.TextColor(func() s.Color {
			if open.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })
			}
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
		}),
	)
	row.OnClick(func() {
		cancelTimer()
		next := !open.Peek()
		suppress = !next
		open.Set(next)
	})
	row.OnHover(func(in bool) {
		rowHovered = in
		if in {
			cancelTimer()
			shouldOpen := !suppress
			if shouldOpen {
				open.Set(true)
			}
			return
		}
		suppress = false
		if open.Peek() && !panelHovered {
			scheduleClose()
		}
	})

	row.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14))
		chevAttrs := []s.Attr{s.FontSize(16)}
		if rtl {
			chevAttrs = append(chevAttrs, s.Rotate(180))
		}
		ui.Icon(chevronRight).Style(chevAttrs...)
	})

	side := ui.SideRight
	if rtl {
		side = ui.SideLeft
	}
	ui.PopoverBase(row, open, func(panel ui.Element) {
		panel.Style(
			s.MinWidth(128), s.Gap(2), s.Padding(4), s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)}),
			s.Enter(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			ui.Animate(entranceAnim),
		).OnHover(func(in bool) {
			panelHovered = in
			if in {
				cancelTimer()
			} else if open.Peek() && !rowHovered {
				scheduleClose()
			}
		}).Children(content)
	}, ui.Placement{Side: side})
	return row
}

// Separator draws a 1px rule between items.
func Separator() ui.Element {
	return ui.Box().Style(
		s.Height(1), s.Width(s.Fill),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Margin(4, 0, 4, 0),
	)
}

// Label draws a muted section heading.
func Label(text string) ui.Element {
	e := ui.Row().Style(s.Padding(6, 6))
	e.Children(func() {
		ui.Text(text).Style(
			s.SingleLine(true), s.FontSize(12), s.FontWeight(500),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	})
	return e
}
