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
		panel.Gap(2).Padding(4).Radius(tk.Radius).
			Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1)).
			Transition(entrance)
		if p.AlignEnd {
			panel.AttachTo(trigger, ui.AnchorBottomRight, ui.AnchorTopRight)
		}
		panel.Children(content)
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
}

// Item draws one action row; chosen reports the click.
func Item(c *ui.Context, label string, p ItemProps) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Shrink(0).FillWidth()
	fg := tk.Foreground
	shortcutFG := tk.MutedForeground
	switch {
	case p.Disabled:
		row.Opacity(0.5)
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
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16).TextColor(fg)
		}
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		if p.Shortcut != "" {
			ui.Text(c, p.Shortcut).SingleLine().FontSize(12).TextColor(shortcutFG)
		}
	})
	if p.Disabled {
		return row, false
	}
	return row, row.Clicked()
}

// CheckItem draws a checkable row, its check at the right while checked.
func CheckItem(c *ui.Context, label string, checked bool) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Shrink(0).FillWidth()
	fg := tk.Foreground
	if row.Hovered() {
		row.Background(tk.Accent)
		fg = tk.AccentForeground
	}
	row.Children(func() {
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		// The check keeps its room while unchecked, so the labels line up.
		box := ui.Box(c).Size(16, 16)
		if checked {
			box.Children(func() {
				ui.Icon(c, check).FontSize(16).TextColor(fg)
			})
		}
	})
	return row, row.Clicked()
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

var subs = map[*bool]*subState{}

// SubMenu draws the row that opens content in a panel to its right, while
// *open: on hover, as shadcn's menus, and on a click, which toggles it. The
// panel closes again a grace after the pointer leaves both the row and the
// panel, or at once on a press elsewhere or Escape.
func SubMenu(c *ui.Context, label string, open *bool, content func()) ui.Element {
	tk := theme.TokensOf(c)
	st := subs[open]
	if st == nil {
		st = &subState{}
		subs[open] = st
	}
	row := ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Shrink(0).FillWidth()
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
	case row.Hovered() || st.panelHovered:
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
	default:
		if !st.suppress {
			delete(subs, open)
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
	rtl := themeRTL(c)
	row.Children(func() {
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		chev := ui.Icon(c, chevronRight).FontSize(16).TextColor(fg)
		if rtl {
			chev.Rotate(180)
		}
	})
	ui.PopoverBase(c, row, open, func(panel ui.Element) {
		st.panelHovered = panel.Hovered()
		if rtl {
			panel.AttachTo(row, ui.AnchorLeft, ui.AnchorRight)
		} else {
			panel.AttachTo(row, ui.AnchorRight, ui.AnchorLeft)
		}
		panel.MinWidth(128)
		panel.Gap(2).Padding(4).Radius(tk.Radius).
			Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
			Border(1, tk.Foreground.Alpha(0.1)).
			Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
			Transition(entrance)
		panel.Children(content)
	})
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
	e := ui.Row(c).Padding(6, 6)
	e.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(12).FontWeight(500).TextColor(tk.MutedForeground)
	})
	return e
}
