// Package navigationmenu is the shadcn/ui Navigation Menu for MyGo: a row of
// site links, some of which open a panel of grouped links under them.
package navigationmenu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one entry of the menu bar.
type Item struct {
	// Label is the entry's text; link entries draw no chevron.
	Label string
	// Open is the flag of the panel an entry with a Panel opens.
	Open *bool
	// Panel builds that panel's content; nil makes a plain link.
	Panel func()
	// Active marks the entry as the page shown.
	Active bool
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Menu draws the bar and reports the link clicked, or -1. An entry with a panel
// opens it below on a click, and a click elsewhere or Escape closes it.
func Menu(c *ui.Context, items []Item) (ui.Element, int) {
	tk := theme.TokensOf(c)
	chosen := -1
	root := ui.Row(c).Center().Gap(0).Role(ui.RoleNavigation)
	root.Label("Main")
	root.Children(func() {
		// While a panel shows, the pointer over another entry with one opens
		// that one, as shadcn's navigation menu follows the pointer.
		anyOpen := false
		for _, it := range items {
			if it.Panel != nil && *it.Open {
				anyOpen = true
			}
		}
		for i, it := range items {
			i, it := i, it
			trigger := ui.Row(c).Center().Gap(4).Height(32).PaddingX(10).
				Radius(tk.Radius).Shrink(0).Cursor(ui.CursorPointer)
			if it.Active {
				trigger.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
			} else if trigger.Hovered() || (it.Open != nil && *it.Open) {
				trigger.Background(tk.Muted)
			}
			trigger.Children(func() {
				ui.Text(c, it.Label).SingleLine().FontSize(14).FontWeight(500).
					TextColor(tk.Foreground)
				if it.Panel != nil {
					ui.Icon(c, chevron).FontSize(12).TextColor(tk.MutedForeground)
				}
			})
			// The click toggles what was open when the press began: the pointer
			// down already hovers, and the hover below may open this panel
			// before the release clicks. Without a press (keyboard) the
			// snapshot follows the flag.
			openAtPress := ui.Local(trigger, "openAtPress", func() bool { return false })
			if it.Open != nil && !trigger.Pressed() && !trigger.Clicked() {
				*openAtPress = *it.Open
			}
			// The click decides first, as the hover on the frame of a closing
			// click must not reopen the panel.
			switch {
			case trigger.Clicked():
				if it.Panel != nil {
					want := !*openAtPress
					for j := range items {
						if items[j].Panel != nil {
							*items[j].Open = j == i && want
						}
					}
					// An entry earlier in the bar built its panel already this
					// frame; without another frame the closed one stays shown.
					c.Invalidate()
				} else {
					chosen = i
				}
			case anyOpen && it.Panel != nil && !*it.Open && trigger.Hovered():
				for j := range items {
					if items[j].Panel != nil {
						*items[j].Open = j == i
					}
				}
				// The pointer may rest here: ask for the frame that drops the
				// panels built before this flip, or they linger.
				c.Invalidate()
			}
			if it.Panel == nil {
				continue
			}
			ui.PopoverBase(c, trigger, it.Open, func(panel ui.Element) {
				panel.MinWidth(200).Gap(2).Padding(4).Radius(tk.Radius+2).
					Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
					Border(1, tk.Foreground.Alpha(0.1)).
					Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1))
				panel.Children(it.Panel)
			})
		}
	})
	return root, chosen
}

// Link draws one entry of a panel: an icon, a title and a muted line under it,
// as shadcn's navigation menu link.
func Link(c *ui.Context, icon *ui.SVG, title, description string) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8).Radius(tk.Radius - 4).
		FillWidth().Cursor(ui.CursorPointer)
	fg := tk.Foreground
	if e.Hovered() {
		e.Background(tk.Muted)
	}
	e.Children(func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(16).TextColor(fg)
		}
		col := ui.Column(c).Gap(2).Grow(1)
		col.Children(func() {
			ui.Text(c, title).SingleLine().FontSize(14).FontWeight(500).TextColor(fg)
			if description != "" {
				ui.Text(c, description).SingleLine().FontSize(12).
					TextColor(tk.MutedForeground)
			}
		})
	})
	return e, e.Clicked()
}

// Column draws a titled group of links inside a panel, as shadcn's row of
// columns of links.
func Column(c *ui.Context, title string, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Gap(2).Grow(1).Shrink(0)
	e.Children(func() {
		if title != "" {
			row := ui.Row(c).Padding(8, 8)
			row.Children(func() {
				ui.Text(c, title).SingleLine().FontSize(12).FontWeight(500).
					TextColor(tk.MutedForeground)
			})
		}
		content()
	})
	return e
}
