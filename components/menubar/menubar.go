// Package menubar is the shadcn/ui Menubar for MyGo: a row of menus across a
// window's top, each opening its items below it, one at a time.
package menubar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Menu is one titled menu of the bar: its title, the signal that opens it, and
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
func Bar(menus []Menu) ui.Element {
	return BarWidth(0, menus)
}

// BarWidth is Bar with a fixed width, as the docs' w-72 bar; 0 fits the
// titles.
func BarWidth(width float32, menus []Menu) ui.Element {
	tk := theme.TokensOf()
	rtl := direction.RTL()
	attrs := []s.Attr{
		s.Align(s.Center),
		s.Gap(2),
		s.Height(32),
		s.Padding(3),
		s.Radius(tk.Radius),
		s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.NoShrink(true),
	}
	if width > 0 {
		attrs = append(attrs, s.Width(width))
	}
	bar := ui.Row().Style(attrs...)
	bar.Children(func() {
		anyOpen := func() bool {
			for _, m := range menus {
				if m.Open.Peek() {
					return true
				}
			}
			return false
		}
		for _, m := range menus {
			m := m
			var openAtPress bool
			trigger := ui.ButtonBase().Style(
				s.Padding(2, 6),
				s.Radius(tk.Radius-4),
				s.Cursor(s.CursorPointer),
				s.NoShrink(true),
				s.Background(func() s.Color {
					if m.Open.Get() {
						return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })
					}
					return s.Transparent
				}),
				s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
			).FocusRing(false)
			trigger.Children(func() {
				ui.Text(m.Title).Style(
					s.SingleLine(true),
					s.FontSize(14),
					s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				)
			})
			trigger.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					openAtPress = m.Open.Peek()
				}
			})
			trigger.OnClick(func() {
				want := !openAtPress
				for j := range menus {
					menus[j].Open.Set(false)
				}
				m.Open.Set(want)
			})
			trigger.OnHover(func(in bool) {
				if in && anyOpen() && !m.Open.Peek() {
					for j := range menus {
						menus[j].Open.Set(false)
					}
					m.Open.Set(true)
				}
			})
			ui.PopoverBase(trigger, m.Open, func(panel ui.Element) {
				if rtl {
					panel.Direction(ui.RightToLeft)
				}
				pAttrs := []s.Attr{
					s.Gap(2),
					s.Padding(4),
					s.Radius(tk.Radius),
					s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
					s.FontSize(14),
					s.BorderWidth(1),
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
					s.Shadow(s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)}),
				}
				if m.Width > 0 {
					pAttrs = append(pAttrs, s.Width(m.Width))
				} else {
					pAttrs = append(pAttrs, s.MinWidth(144))
				}
				panel.Style(pAttrs...)
				// The menubar's checks and dots sit before their labels.
				panel.Children(func() { dropdownmenu.LeadingChoice(m.Content) })
			})
		}
	})
	return bar
}

// Re-export the item builders so a page imports one package.
var (
	Item      = dropdownmenu.Item
	SubMenu   = dropdownmenu.SubMenu
	Separator = dropdownmenu.Separator
	Label     = dropdownmenu.Label
)

// CheckItem draws a checkable menu item.
func CheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return dropdownmenu.CheckItem(label, checked)
}

// CheckItemWith is CheckItem with extra props.
func CheckItemWith[V ui.BoolValue](label string, checked V, p ItemProps) ui.Element {
	return dropdownmenu.CheckItemWith(label, checked, p)
}

// RadioItem draws a mutually exclusive radio menu item.
func RadioItem[V ui.BoolValue](label string, selected V, p ItemProps) ui.Element {
	return dropdownmenu.RadioItem(label, selected, p)
}

// ItemProps configures an item row.
type ItemProps = dropdownmenu.ItemProps
