// Package dropdownmenu is the shadcn/ui Dropdown Menu for MyGo: a menu opened
// by a trigger button, with items, shortcuts, checkable items, labels,
// separators and submenus.
package dropdownmenu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// themeRTL reports whether the subtree being built goes right to left.
func themeRTL(c *ui.Context) bool { return direction.RTL(c) }

type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
	// AlignEnd anchors the panel's end edge to the trigger's end edge, as
	// DropdownMenuContent align="end"; the default aligns the start edges.
	AlignEnd bool
}

var entrance = ui.ElementTransition{
	Duration:     100 * time.Millisecond,
	Ease:         ui.CubicBezier(0.16, 1, 0.3, 1),
	Enter:        &ui.Motion{Y: -4, Opacity: 0, Scale: 0.95, Flip: true},
	Exit:         &ui.Motion{Y: -4, Opacity: 0, Scale: 0.95, Flip: true},
	ExitDuration: 80 * time.Millisecond,
}

var (
	check        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Menu anchors a panel of items to trigger while *open; build items with
// Item, CheckItem, Label, Separator and SubMenu inside content.
func Menu(c *ui.Context, trigger ui.Element, open *bool, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	if trigger.Clicked() {
		*open = !*open
	}
	return ui.PopoverBase(c, trigger, open, func(panel ui.Element) {
		if p.Width > 0 {
			panel.Width(p.Width)
		} else {
			panel.MinWidth(128)
		}
		panel.Role(ui.RoleMenu).Padding(4).MarginY(4).Radius(tk.Radius).
			Background(tk.Popover).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1)).
			Transition(entrance)
		if p.AlignEnd {
			panel.AttachTo(trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		}
		// Cap the scroll region to the room on the side where the popup
		// can fit. AttachTo flips upward when there is more room there.
		_, height := c.Size()
		r := trigger.Bounds()
		room := max(r.Y, height-r.Y-r.H)
		panel.Children(func() {
			ui.Scroll(c).FillWidth().MaxHeight(max(24, room-14)).Scrollbars(false).Children(content)
		})
	})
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
	// Inset indents the label to line up under checkable rows, as the inset
	// prop (pl-7).
	Inset bool
}

// Item draws one action row; chosen reports the click.
func Item(c *ui.Context, label string, p ItemProps) (ui.Element, bool) {
	return item(c, label, p, ui.RoleMenuItem, false)
}

// leadingChoice puts the check or dot before the label, as the Menubar's
// items do; the Dropdown and Context menus keep theirs trailing. Set around
// the content closure of a menu whose items want it.
var leadingChoice bool

// LeadingChoice builds content with the choice indicator before the label,
// as MenubarCheckboxItem / MenubarRadioItem.
func LeadingChoice(content func()) {
	prev := leadingChoice
	leadingChoice = true
	content()
	leadingChoice = prev
}

func item(c *ui.Context, label string, p ItemProps, role ui.Role, checked bool) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	pl := float32(6)
	if p.Inset {
		pl = 28
	}
	row := ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6, 4, pl).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Shrink(0).FillWidth().Role(role).Disabled(p.Disabled)
	choice := role == ui.RoleMenuItemCheckBox || role == ui.RoleMenuItemRadio
	if choice {
		row.Checked(checked)
		if !leadingChoice {
			row.PaddingStart(6).PaddingEnd(8)
		}
	}
	fg := tk.Foreground
	shortcutFG := tk.MutedForeground
	switch {
	case p.Disabled:
		row.Opacity(0.5).DimDisabled(false)
	case p.Destructive && row.Hovered():
		bg := theme.Over(tk.Background, tk.Destructive.Alpha(0.1))
		if tk.Dark {
			bg = theme.Over(tk.Background, tk.Destructive.Alpha(0.2))
		}
		row.Background(bg)
	case row.Hovered():
		row.Background(tk.Accent)
		fg = tk.AccentForeground
		shortcutFG = tk.AccentForeground
	}
	if p.Destructive {
		fg = tk.Destructive
		shortcutFG = tk.Destructive
	}
	row.Children(func() {
		if choice && leadingChoice {
			// The indicator sits in the indent, before the label; radio
			// items carry the same check as toggles.
			box := ui.Box(c).Size(16, 16).Shrink(0).Center()
			if checked {
				box.Children(func() { ui.Icon(c, check).FontSize(16).TextColor(fg) })
			}
		}
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16).TextColor(fg)
		}
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		if p.Shortcut != "" {
			ui.Text(c, p.Shortcut).SingleLine().FontSize(12).TextColor(shortcutFG)
		}
		if choice && !leadingChoice {
			// Reserve the same trailing space when the check is hidden.
			box := ui.Box(c).Size(18, 16).Shrink(0).Center()
			if checked {
				box.Children(func() { ui.Icon(c, check).FontSize(16).TextColor(fg) })
			}
		}
	})
	if p.Disabled {
		return row, false
	}
	return row, row.Clicked()
}

// CheckItem draws a toggle with a trailing check when selected.
func CheckItem(c *ui.Context, label string, checked bool) (ui.Element, bool) {
	return CheckItemWith(c, label, checked, ItemProps{})
}

// CheckItemWith is CheckItem with optional item styling, icons and disabled state.
func CheckItemWith(c *ui.Context, label string, checked bool, p ItemProps) (ui.Element, bool) {
	return item(c, label, p, ui.RoleMenuItemCheckBox, checked)
}

// RadioItem draws an exclusive choice using the same trailing check as a toggle.
// The caller owns the selected value.
func RadioItem(c *ui.Context, label string, selected bool, p ItemProps) (ui.Element, bool) {
	return item(c, label, p, ui.RoleMenuItemRadio, selected)
}

// subGrace is the hover-intent grace after the pointer leaves the row and
// the panel, so it can cross the gap between them without the panel closing.
const subGrace = 300 * time.Millisecond

// subState holds one SubMenu's hover intent, keyed by its *open so each
// caller's state variable keeps its own.
type subState struct {
	leave        time.Time
	panelHovered bool
	// suppress holds a click-closed panel shut while the pointer stays on
	// the row, until it leaves and comes back.
	suppress bool
}

type SubMenuProps struct {
	Icon *ui.SVG
	// ChildOpen keeps this panel visible while an attached descendant is open.
	ChildOpen *bool
}

// SubMenu draws the row that opens content in a panel to its right, while
// *open: on hover, as shadcn's menus, and on a click, which toggles it. The
// panel closes again a grace after the pointer leaves both the row and the
// panel, or at once on a press elsewhere or Escape.
func SubMenu(c *ui.Context, label string, open *bool, content func()) ui.Element {
	return SubMenuWith(c, label, open, SubMenuProps{}, content)
}

// SubMenuWith configures the submenu's trigger and optional nested state.
func SubMenuWith(c *ui.Context, label string, open *bool, p SubMenuProps, content func()) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Shrink(0).FillWidth().Role(ui.RoleMenuItem).HasPopup(ui.PopupMenu)
	st := ui.Local(row, "submenu", func() subState { return subState{} })
	// The click decides first: a hover on the frame of the click must not
	// reopen what the click just closed. The panel's hover is the previous
	// frame's, read while it builds below; a frame of lag is well inside the
	// grace.
	clicked := row.Clicked()
	switch {
	case clicked:
		*open = !*open
		st.suppress = !*open
		st.leave = time.Time{}
	case row.Hovered() || st.panelHovered || (*open && p.ChildOpen != nil && *p.ChildOpen):
		if !st.suppress {
			*open = true
			st.leave = time.Time{}
		}
	case *open:
		if st.leave.IsZero() {
			st.leave = c.Now().Add(subGrace)
		}
		if !c.Now().Before(st.leave) {
			*open = false
			st.leave = time.Time{}
		} else {
			// Keep frames coming until the grace decides, on demand-driven
			// surfaces too.
			c.Invalidate()
		}
	}
	if !row.Hovered() {
		st.suppress = false
	}
	fg := tk.Foreground
	if *open {
		row.Background(tk.Accent)
		fg = tk.AccentForeground
	}
	row.Expanded(*open)
	rtl := themeRTL(c)
	row.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16).TextColor(fg)
		}
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		chev := ui.Icon(c, chevronRight).FontSize(16).TextColor(fg)
		if rtl {
			chev.Rotate(180)
		}
	})
	panel := ui.PopoverBase(c, row, open, func(panel ui.Element) {
		st.panelHovered = panel.Hovered()
		if rtl {
			panel.AttachTo(row, ui.AnchorLeft, ui.AnchorRight)
		} else {
			panel.AttachTo(row, ui.AnchorRight, ui.AnchorLeft)
		}
		panel.Role(ui.RoleMenu).MinWidth(96)
		panel.Padding(4).Radius(tk.Radius).
			Background(tk.Popover).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Transition(entrance)
		panel.Children(content)
	})
	if !*open {
		st.panelHovered = false
		if panel.Valid() && panel.Dismissed() {
			// A dismissed submenu must not reopen from the same hover.
			st.suppress = row.Hovered()
		}
	}
	return row
}

// Separator draws a 1px rule between items.
func Separator(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Box(c).Height(1).FillWidth().Background(tk.Border).MarginY(4)
}

// Label draws a muted section heading.
func Label(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Padding(4, 6)
	e.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(12).FontWeight(500).TextColor(tk.MutedForeground)
	})
	return e
}
