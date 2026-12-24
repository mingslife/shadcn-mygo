// Package contextmenu is the shadcn/ui Context Menu for MyGo: a menu at the
// pointer, opened by right-clicking its target.
package contextmenu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Side places the panel on that side of the pointer, as ContextMenuContent's
// side prop: the anchor stays where the right-click landed.
type Side int

const (
	// SidePointer opens below-right of the pointer, as a web contextmenu event.
	SidePointer Side = iota
	SideTop
	SideRight
	SideBottom
	SideLeft
)

// Props configures the menu.
type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
	// Side places a panel corner at the pointer. Top and bottom extend
	// rightward, left and right downward. Each axis flips if needed.
	Side Side
}

func (sd Side) placement() ui.Placement {
	switch sd {
	case SideTop:
		return ui.Placement{Side: ui.SideTop, Align: s.Start, EdgeMargin: 8}
	case SideLeft:
		return ui.Placement{Side: ui.SideLeft, Align: s.Start, EdgeMargin: 8}
	case SideRight:
		return ui.Placement{Side: ui.SideRight, Align: s.Start, EdgeMargin: 8}
	default:
		return ui.Placement{Side: ui.SideBottom, Align: s.Start, EdgeMargin: 8}
	}
}

// Area opens a menu at the pointer on a right-click over target, moving it
// there while it is already open. Build the items with Item, CheckItem,
// RadioItem, Label and Separator inside content.
func Area(target ui.Element, open *ui.Signal[bool], p Props, content func()) {
	c := ui.Current()
	tk := theme.TokensOf()
	rtl := direction.RTL()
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
			s.Width(1),
			s.Height(1),
		)
	})

	winSize := c.Size()
	scroll := ui.NewScrollState()
	// room is the space the placement gives the panel: the layer flips to the
	// side with more room (8 DIPs clear of the window's edge), so cap the list
	// to that side and let it scroll inside the panel instead of overflowing.
	room := func() float32 {
		win, pt := winSize.Get(), spot.Get()
		switch p.Side {
		case SideLeft, SideRight:
			return win.Height - 16
		default:
			return max(win.Height-8-(pt.Y+1), pt.Y-8)
		}
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		// cn-context-menu-content: min-w-36 (144), rounded-lg, p-1, ring-1
		// foreground/10 and shadow-md (the ring is a spread shadow, so it takes
		// no layout).
		attrs := []s.Attr{
			s.Padding(4),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.Shadow(
				s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.1)},
			),
		}
		if p.Width > 0 {
			attrs = append(attrs, s.Width(p.Width))
		} else {
			attrs = append(attrs, s.MinWidth(144))
		}
		panel.Style(attrs...).Children(func() {
			ui.ScrollView().Style(
				s.MaxHeight(func() s.Length { return s.Px(max(24, room()-8)) }),
				s.Width(s.Fill),
				s.NoShrink(true),
			).Scrollbars(false).TrackScroll(scroll).Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(content)
			})
		})
	}, p.Side.placement())
}

// CheckItem draws a toggle with a trailing checkmark when selected.
func CheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return dropdownmenu.CheckItem(label, checked)
}

// RadioItem draws an exclusive choice with a trailing checkmark when selected.
func RadioItem[V ui.BoolValue](label string, selected V) ui.Element {
	return dropdownmenu.RadioItem(label, selected, dropdownmenu.ItemProps{})
}

// SubMenu draws a row that opens a nested menu beside it, as shadcn's
// ContextMenuSub: the panel is at least 128 wide (min-w-32).
func SubMenu(label string, open *ui.Signal[bool], content func()) ui.Element {
	return dropdownmenu.SubMenuWith(label, open, dropdownmenu.SubMenuProps{MinWidth: 128}, content)
}

// Re-export the item builders so a page imports one package.
var (
	Item      = dropdownmenu.Item
	Separator = dropdownmenu.Separator
	Label     = dropdownmenu.Label
)

// ItemProps configures an item row: its icon, shortcut and colors.
type ItemProps = dropdownmenu.ItemProps
