// Package menubar is the shadcn/ui Menubar for MyGo: a row of menus across a
// window's top, each opening its items below it, one at a time.
package menubar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/dropdownmenu"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Menu is one titled menu of the bar: its title, the flag that opens it, and
// the items its content builds.
type Menu struct {
	Title   string
	Open    *bool
	Content func()
	// Width sets its panel's width; 0 fits the content.
	Width float32
}

// Bar draws the menus on a row; opening one closes the others, as a menu bar
// shows one at a time. Items are the Dropdown Menu's.
func Bar(c *ui.Context, menus []Menu) ui.Element {
	return BarWidth(c, 0, menus)
}

// BarWidth is Bar with a fixed width, as the docs' w-72 bar; 0 fits the
// titles.
func BarWidth(c *ui.Context, width float32, menus []Menu) ui.Element {
	tk := theme.TokensOf(c)
	bar := ui.Row(c).AlignItems(ui.Center).Gap(2).Height(32).Padding(3).Radius(tk.Radius).
		Border(1, tk.Border).Shrink(0)
	if width > 0 {
		bar.Width(width)
	}
	bar.Children(func() {
		// Whether the bar shows a menu now: while it does, the pointer over
		// another title opens that one, as a menu bar follows the pointer
		// across its titles.
		anyOpen := false
		for _, m := range menus {
			anyOpen = anyOpen || *m.Open
		}
		for _, m := range menus {
			m := m
			trigger := ui.ButtonBase(c).Padding(2, 6).Radius(tk.Radius - 4).
				FocusRing(false).Cursor(ui.CursorPointer).Shrink(0)
			// An open menu keeps its muted fill, as aria-expanded does.
			if *m.Open || trigger.Hovered() {
				trigger.Background(tk.Muted)
			}
			trigger.Children(func() {
				ui.Text(c, m.Title).SingleLine().FontSize(14).FontWeight(500).
					TextColor(tk.Foreground)
			})
			// The pointer down already hovers, and the hover below may open this
			// menu before the release clicks: the click toggles what was open
			// when the press began, not what the hover made of it. Keyboard
			// activation has no press, so the snapshot follows the flag then.
			openAtPress := ui.Local(trigger, "openAtPress", func() bool { return false })
			if !trigger.Pressed() && !trigger.Clicked() {
				*openAtPress = *m.Open
			}
			// The click decides first: a hover on the frame of the click must
			// not reopen what the click just closed. Opening this one closes
			// the rest, which dropdownmenu.Menu cannot do as it toggles its own.
			switch {
			case trigger.Clicked():
				want := !*openAtPress
				for j := range menus {
					*menus[j].Open = false
				}
				*m.Open = want
				// A menu earlier in the bar built its panel already this frame;
				// without another frame the closed one stays on screen.
				c.Invalidate()
			case anyOpen && !*m.Open && trigger.Hovered():
				for j := range menus {
					*menus[j].Open = false
				}
				*m.Open = true
				// The pointer may rest here: ask for the frame that drops the
				// panels built before this flip, or they linger.
				c.Invalidate()
			}
			ui.PopoverBase(c, trigger, m.Open, func(panel ui.Element) {
				if m.Width > 0 {
					panel.Width(m.Width)
				} else {
					panel.MinWidth(144)
				}
				panel.Gap(2).Padding(4).Radius(tk.Radius).
					Background(tk.Popover).TextColor(tk.Foreground).FontSize(14).
					Border(1, tk.Foreground.Alpha(0.1)).
					Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1))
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
	CheckItem = dropdownmenu.CheckItem
	RadioItem = dropdownmenu.RadioItem
	SubMenu   = dropdownmenu.SubMenu
	Separator = dropdownmenu.Separator
	Label     = dropdownmenu.Label
)

// ItemProps configures an item row.
type ItemProps = dropdownmenu.ItemProps
