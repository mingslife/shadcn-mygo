// Package dropdownmenu is the shadcn/ui Dropdown Menu for MyGo: a menu opened
// by a trigger button, with items, shortcuts, checkable items, labels,
// separators and submenus.
package dropdownmenu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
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

// SubMenu draws the row that opens content in a panel to its right, while
// *open: on hover, as shadcn's menus, and on a click, which toggles it. It
// stays open until the row is clicked again, a press lands elsewhere, or
// Escape closes it, so that the pointer can cross the gap into the panel.
func SubMenu(c *ui.Context, label string, open *bool, content func()) ui.Element {
	tk := theme.TokensOf(c)
	row := ui.Row(c).AlignItems(ui.Center).Gap(6).Padding(4, 6).Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Shrink(0).FillWidth()
	// The click decides first: a hover on the frame of the click must not
	// reopen what the click just closed.
	clicked := row.Clicked()
	switch {
	case clicked:
		*open = !*open
	case row.Hovered():
		*open = true
	}
	fg := tk.Foreground
	if *open {
		row.Background(tk.Accent)
		fg = tk.AccentForeground
	}
	row.Children(func() {
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
		ui.Icon(c, chevronRight).FontSize(16).TextColor(fg)
	})
	ui.PopoverBase(c, row, open, func(panel ui.Element) {
		panel.AttachTo(row, ui.AnchorRight, ui.AnchorLeft).MinWidth(128)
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
