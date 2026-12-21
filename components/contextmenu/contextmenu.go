// Package contextmenu is the shadcn/ui Context Menu for MyGo: a menu at the
// pointer, opened by right-clicking its target.
package contextmenu

import (
	"github.com/egoist/mygo/ui"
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

// panelAnchor is the preferred corner of the panel that meets the pointer.
func (s Side) panelAnchor() ui.Anchor {
	switch s {
	case SideTop:
		return ui.AnchorBottomLeft
	case SideLeft:
		return ui.AnchorTopRight
	default:
		// SideRight, SideBottom and SidePointer all prefer below-right.
		return ui.AnchorTopLeft
	}
}

// Area opens a menu at the pointer on a right-click over target, moving it
// there while it is already open. Build the items with Item, CheckItem,
// RadioItem, Label and Separator inside content.
func Area(c *ui.Context, target ui.Element, open *bool, p Props, content func()) ui.Element {
	opened := target.RightClicked()
	if !opened && !*open {
		return ui.Element{}
	}
	spot := ui.Local(target, "contextMenuSpot", func() ui.Point { return ui.Point{} })
	if opened {
		x, y, _ := target.PointerPosition()
		spot.X, spot.Y = target.LocalToWindow(x, y)
		*open = true
	}
	// Absolute offsets are parent-relative. Put the point in the window
	// overlay so nested layouts don't add their own origin to the press.
	var anchor ui.Element
	ui.Overlay(c, func() {
		anchor = ui.Box(c).Key(target.ID()).Absolute().Left(spot.X).Top(spot.Y).Size(0, 0)
	})
	tk := theme.TokensOf(c)
	_, wh := c.Size()
	el := ui.PopoverBase(c, anchor, open, func(panel ui.Element) {
		if p.Width > 0 {
			panel.Width(p.Width)
		} else {
			panel.MinWidth(128)
		}
		panel.Padding(4).Radius(tk.Radius).
			Background(tk.Popover).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1))
		// Attaching to the center of a point lets MyGo flip and shift the
		// full panel in one layout pass, without capping it to one side.
		panel.AttachTo(anchor, ui.AnchorCenter, p.Side.panelAnchor()).AttachEdgeMargin(8)
		// The cap is the whole window less its margins and the panel's own
		// padding and border: a menu the window cannot hold at all scrolls.
		list := ui.Scroll(c).MaxHeight(max(96, wh-26)).FillWidth().Shrink(0).Scrollbars(false)
		st := ui.Local(list, "menuScroll", func() ui.ScrollState { return ui.ScrollState{} })
		list.TrackScroll(st)
		list.Children(func() {
			ui.Column(c).Gap(2).FillWidth().Children(content)
		})
	})
	// PopoverBase can see the opening press as an outside press.
	if opened {
		*open = true
	}
	return el
}

// RadioItem draws an exclusive choice with a trailing checkmark when selected.
// The caller manages the group's selection.
func RadioItem(c *ui.Context, label string, selected bool) (ui.Element, bool) {
	return dropdownmenu.RadioItem(c, label, selected, dropdownmenu.ItemProps{})
}

// Re-export the item builders so a page imports one package.
var (
	Item      = dropdownmenu.Item
	CheckItem = dropdownmenu.CheckItem
	SubMenu   = dropdownmenu.SubMenu
	Separator = dropdownmenu.Separator
	Label     = dropdownmenu.Label
)

// ItemProps configures an item row: its icon, shortcut and colors.
type ItemProps = dropdownmenu.ItemProps
