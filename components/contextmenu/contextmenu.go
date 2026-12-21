// Package contextmenu is the shadcn/ui Context Menu for MyGo: a menu at the
// pointer, opened by right-clicking its target.
package contextmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the menu.
type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
}

// Area opens a menu at the pointer on a right-click over target, moving it
// there while it is already open. Build the items with Item, CheckItem, Label
// and Separator inside content.
func CheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return dropdownmenu.CheckItem(label, checked)
}

func Area(target ui.Element, open *ui.Signal[bool], p Props, content func()) {
	tk := theme.TokensOf()
	spot := ui.NewSignal(ui.Point{})

	target.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress && ev.Button == 1 {
			spot.Set(ev.Window)
			open.Set(true)
		}
	})

	var anchor ui.Element
	ui.Overlay(func() {
		anchor = ui.Box().Style(
			s.Position(s.Absolute),
			s.Left(func() s.Length { return s.Px(spot.Get().X) }),
			s.Top(func() s.Length { return s.Px(spot.Get().Y) }),
			s.Width(1), s.Height(1),
		)
	})

	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		attrs := []s.Attr{
			s.Gap(2), s.Padding(4), s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)}),
		}
		if p.Width > 0 {
			attrs = append(attrs, s.Width(p.Width))
		} else {
			attrs = append(attrs, s.MinWidth(128))
		}
		panel.Style(attrs...).Children(content)
	})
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
