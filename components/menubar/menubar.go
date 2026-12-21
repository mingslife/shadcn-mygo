// Package menubar is the shadcn/ui Menubar for MyGo: a row of menus across a
// window's top, each opening its items below it, one at a time.
package menubar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Menu is one titled menu of the bar: its title, the flag that opens it, and
// the items its content builds.
type Menu struct {
	Title   string
	Open    *ui.Signal[bool]
	Content func()
	// Width sets its panel's width; 0 fits the content.
	Width float32
}

// Bar draws the menus on a row; opening one closes the others, as a menu bar
// shows one at a time. Items are the Dropdown Menu's.
func CheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return dropdownmenu.CheckItem(label, checked)
}

func Bar(menus []Menu) ui.Element {
	tk := theme.TokensOf()
	anyOpen := func() bool {
		for _, m := range menus {
			if m.Open != nil && m.Open.Peek() {
				return true
			}
		}
		return false
	}

	bar := ui.Row().Style(
		s.Align(s.Center), s.Justify(s.Center), s.Gap(0), s.Height(32),
		s.Padding(3), s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.NoShrink(true),
	)
	bar.Children(func() {
		for _, m := range menus {
			m := m
			openAtPress := false
			trigger := ui.ButtonBase().Style(
				s.Padding(2, 6), s.Radius(tk.Radius-4),
				s.Cursor(s.CursorPointer), s.NoShrink(true),
				s.Background(func() s.Color {
					if m.Open != nil && m.Open.Get() {
						return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })
					}
					return s.Transparent
				}),
				s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
			).FocusRing(false)

			trigger.OnPress(func(down bool) {
				if down && m.Open != nil {
					openAtPress = m.Open.Peek()
				}
			})
			trigger.OnClick(func() {
				if m.Open == nil {
					return
				}
				want := !openAtPress
				for j := range menus {
					if menus[j].Open != nil {
						menus[j].Open.Set(false)
					}
				}
				m.Open.Set(want)
			})
			trigger.OnHover(func(in bool) {
				if in && m.Open != nil && anyOpen() && !m.Open.Peek() {
					for j := range menus {
						if menus[j].Open != nil {
							menus[j].Open.Set(false)
						}
					}
					m.Open.Set(true)
				}
			})

			trigger.Children(func() {
				ui.Text(m.Title).Style(
					s.SingleLine(true), s.FontSize(14), s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				)
			})

			ui.PopoverBase(trigger, m.Open, func(panel ui.Element) {
				attrs := []s.Attr{
					s.Gap(2), s.Padding(4), s.Radius(tk.Radius),
					s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
					s.FontSize(14),
					s.BorderWidth(1),
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
					s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)}),
				}
				if m.Width > 0 {
					attrs = append(attrs, s.Width(m.Width))
				} else {
					attrs = append(attrs, s.MinWidth(128))
				}
				panel.Style(attrs...).Children(m.Content)
			})
		}
	})
	return bar
}

// Re-export the item builders so a page imports one package.
var (
	Item = dropdownmenu.Item

	SubMenu   = dropdownmenu.SubMenu
	Separator = dropdownmenu.Separator
	Label     = dropdownmenu.Label
)

// ItemProps configures an item row: its icon, shortcut and colors.
type ItemProps = dropdownmenu.ItemProps
