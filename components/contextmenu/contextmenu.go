// Package contextmenu is the shadcn/ui Context Menu for MyGo: a menu at the
// pointer, opened by right-clicking its target.
package contextmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the menu.
type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
}

// spots are where each menu opens: the window point of the last press, which
// its panel hangs from. A context menu opens at the pointer rather than at a
// corner of its target, so the target cannot anchor it.
var spots = map[*bool]ui.Point{}

// spotAt draws the invisible point the panel attaches to.
func spotAt(c *ui.Context, spot ui.Point) ui.Element {
	return ui.Box(c).Absolute().Left(spot.X).Top(spot.Y).Size(1, 1)
}

// Area opens a menu at the pointer on a right-click over target, moving it
// there while it is already open. Build the items with Item, CheckItem, Label
// and Separator inside content.
func Area(c *ui.Context, target ui.Element, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	// A right press opens the menu where it landed, as the web's contextmenu
	// event. That press is no dismissal: PopoverBase asks to close as the
	// panel appears, since the press fell outside it, so opening puts the flag
	// back for the next frame.
	opened := false
	if target.RightClicked() {
		x, y, _ := target.PointerPosition()
		b := target.Bounds()
		spots[open], *open, opened = ui.Point{X: b.X + x, Y: b.Y + y}, true, true
	}
	spot, ok := spots[open]
	if !ok {
		spot = ui.Point{}
	}
	el := ui.PopoverBase(c, spotAt(c, spot), open, func(panel ui.Element) {
		if p.Width > 0 {
			panel.Width(p.Width)
		} else {
			panel.MinWidth(128)
		}
		panel.Gap(2).Padding(4).Radius(tk.Radius).
			Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1))
		panel.Children(content)
	})
	if opened {
		*open = true
	}
	return el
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
