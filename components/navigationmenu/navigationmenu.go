// Package navigationmenu is the shadcn/ui Navigation Menu for MyGo: a row of
// site links, some of which open a panel of grouped links under them.
package navigationmenu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one entry of the menu bar.
type Item struct {
	// Label is the entry's text; link entries draw no chevron.
	Label string
	// Open is the flag of the panel an entry with a Panel opens. A nil Open
	// uses state local to the trigger.
	Open *bool
	// Panel builds that panel's content; nil makes a plain link.
	Panel func()
	// Active marks the entry as the page shown.
	Active bool
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

type hoverState struct {
	entered, left time.Time
	trigger       int
	suppressed    bool
}

// Menu draws the bar and reports the link clicked, or -1. An entry with a panel
// opens it on hover or click, and leaving it, clicking elsewhere or Escape
// closes it.
func Menu(c *ui.Context, items []Item) (ui.Element, int) {
	tk := theme.TokensOf(c)
	items = append([]Item(nil), items...)
	chosen := -1
	root := ui.Row(c).Center().Gap(0).Role(ui.RoleNavigation)
	root.Label("Main")
	root.Children(func() {
		state := ui.Local(root, "navigationMenuHover", func() hoverState { return hoverState{} })
		internal := ui.Local(root, "navigationMenuOpen", func() []bool { return nil })
		if len(*internal) < len(items) {
			*internal = append(*internal, make([]bool, len(items)-len(*internal))...)
		}
		for i := range items {
			if items[i].Panel != nil && items[i].Open == nil {
				items[i].Open = &(*internal)[i]
			}
		}
		anyOpen := false
		for _, it := range items {
			if it.Panel != nil && it.Open != nil && *it.Open {
				anyOpen = true
			}
		}
		overPanel := false
		keyboardFocus := false
		for i, it := range items {
			i, it := i, it
			trigger := ui.Row(c).Center().Gap(4).Height(36).PaddingX(10).
				Radius(tk.Radius).Shrink(0).Cursor(ui.CursorPointer).Focusable().Label(it.Label)
			if it.Panel != nil {
				trigger.Role(ui.RoleButton)
				trigger.Expanded(*it.Open)
			} else {
				trigger.Role(ui.RoleLink)
			}
			if trigger.FocusVisible() {
				keyboardFocus = true
			}
			if trigger.Hovered() && state.suppressed && state.trigger != i+1 {
				state.suppressed = false
			}
			if it.Active {
				trigger.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
			} else if trigger.Hovered() || trigger.Focused() {
				trigger.Background(tk.Muted)
			} else if it.Open != nil && *it.Open {
				trigger.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
			}
			trigger.Children(func() {
				ui.Text(c, it.Label).SingleLine().FontSize(14).FontWeight(500).
					TextColor(tk.Foreground)
				if it.Panel != nil {
					icon := ui.Icon(c, chevron).FontSize(12).TextColor(tk.MutedForeground)
					if *it.Open {
						icon.Rotate(180)
					}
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
						if items[j].Panel != nil && items[j].Open != nil {
							*items[j].Open = j == i && want
						}
					}
					state.suppressed = !want
					state.trigger = i + 1
					state.entered = time.Time{}
					// An entry earlier in the bar built its panel already this
					// frame; without another frame the closed one stays shown.
					c.Invalidate()
				} else {
					chosen = i
					for j := range items {
						if items[j].Panel != nil && items[j].Open != nil {
							*items[j].Open = false
						}
					}
				}
			case it.Panel != nil && !*it.Open && trigger.Hovered() && !state.suppressed && !trigger.Pressed():
				if !anyOpen {
					if state.entered.IsZero() || state.trigger != i+1 {
						state.entered = c.Now()
						state.trigger = i + 1
					}
					if left := 200*time.Millisecond - c.Now().Sub(state.entered); left > 0 {
						c.After(left)
						break
					}
				}
				for j := range items {
					if items[j].Panel != nil && items[j].Open != nil {
						*items[j].Open = j == i
					}
				}
				state.entered = time.Time{}
				// The pointer may rest here: ask for the frame that drops the
				// panels built before this flip, or they linger.
				c.Invalidate()
			}
			if it.Panel == nil {
				continue
			}
			panel := ui.PopoverBase(c, trigger, it.Open, func(panel ui.Element) {
				panel.MinWidth(200).Gap(2).Padding(4).Radius(tk.Radius+2).
					AttachTo(trigger, ui.AnchorBottomStart, ui.AnchorTopStart).MarginTop(8).
					Background(tk.Background).TextColor(tk.Foreground).FontSize(14).
					Border(1, tk.Foreground.Alpha(0.1)).
					Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1))
				panel.Children(func() {
					ui.Scroll(c).Children(it.Panel)
				})
			})
			if panel.Hovered() {
				overPanel = true
			}
			if panel.FocusWithin() {
				keyboardFocus = true
			}
			if panel.Dismissed() && trigger.Hovered() {
				state.suppressed = true
				state.trigger = i + 1
			}
		}
		if !root.Hovered() && !overPanel && !keyboardFocus {
			state.entered = time.Time{}
			state.suppressed = false
			if anyOpen {
				if state.left.IsZero() {
					state.left = c.Now()
				}
				if left := 300*time.Millisecond - c.Now().Sub(state.left); left > 0 {
					c.After(left)
				} else {
					for i := range items {
						if items[i].Panel != nil && items[i].Open != nil {
							*items[i].Open = false
						}
					}
					state.left = time.Time{}
					c.Invalidate()
				}
			}
		} else {
			state.left = time.Time{}
		}
	})
	return root, chosen
}

// Link draws one entry of a panel: an icon, a title and a muted line under it,
// as shadcn's navigation menu link.
func Link(c *ui.Context, icon *ui.SVG, title, description string) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8).Radius(tk.Radius - 4).
		FillWidth().Cursor(ui.CursorPointer).Role(ui.RoleLink).Focusable().Label(title)
	fg := tk.Foreground
	if e.Hovered() || e.Focused() {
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
				ui.Text(c, description).MaxLines(2).FontSize(14).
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
