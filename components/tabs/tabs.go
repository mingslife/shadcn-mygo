// Package tabs implements the shadcn/ui tab list for MyGo.
package tabs

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var transition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     ui.CubicBezier(0.4, 0, 0.2, 1),
	Colors:   true,
	Shadows:  true,
}

// Item is a tab's label, optional leading icon, and availability.
type Item struct {
	Label    string
	Icon     *ui.SVG
	Disabled bool
}

// Props controls the list's appearance and orientation.
type Props struct {
	Line     bool
	Vertical bool
}

// Tabs draws the default horizontal list. Changed on the returned list
// reports a user choice.
func Tabs(c *ui.Context, selected *int, labels []string) ui.Element {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return WithProps(c, selected, items, Props{})
}

// WithProps draws a tab list bound to selected. The pointer must be non-nil.
// An out-of-range index is clamped for a non-empty list, as in TabsBase;
// a selected disabled tab is left selected until the user chooses another.
// Empty lists leave selected unchanged. Panels are the caller's responsibility.
func WithProps(c *ui.Context, selected *int, items []Item, p Props) ui.Element {
	tk := theme.TokensOf(c)
	if len(items) > 0 {
		*selected = max(0, min(*selected, len(items)-1))
	}
	orientation := ui.Horizontal
	list := ui.Row(c)
	if p.Vertical {
		orientation = ui.Vertical
		list.Column()
	}
	list.Role(ui.RoleTabList).Orientation(orientation).FocusGroup(orientation).
		Gap(2).Padding(3).Shrink(0).AlignSelf(ui.Start)
	if p.Vertical {
		list.AlignItems(ui.Stretch)
	} else {
		list.Height(32)
	}
	if p.Line {
		list.Gap(4)
		if p.Vertical {
			list.PaddingEnd(7)
		} else {
			list.PaddingBottom(7)
		}
	} else {
		list.Radius(tk.Radius).Background(tk.Muted)
	}
	follow := ui.Local(list, "follow", func() int { return -1 })
	rtl := c.Direction() == ui.RightToLeft
	list.Children(func() {
		for i, item := range items {
			tab := ui.ButtonBase(c).Role(ui.RoleTab).Label(item.Label).
				Padding(2, 6).Radius(tk.Radius - 2).Gap(6).
				Cursor(ui.CursorPointer).Transition(transition).FocusRing(false)
			if p.Vertical {
				tab.FillWidth().Justify(ui.Start)
			} else {
				tab.Height(25)
			}
			if item.Disabled {
				tab.Disabled(true).Cursor(ui.CursorDefault)
			}
			choose := func(next int, focus bool) {
				if next != *selected {
					*selected = next
					list.SetChanged()
				}
				if focus {
					*follow = next
					if next < i {
						c.Invalidate()
					}
				}
			}
			navigate := func(start, step int) {
				for n := 0; n < len(items); n++ {
					next := (start + n*step + len(items)*2) % len(items)
					if !items[next].Disabled {
						choose(next, true)
						return
					}
				}
			}
			back, forward := ui.KeyLeft, ui.KeyRight
			if p.Vertical {
				back, forward = ui.KeyUp, ui.KeyDown
			} else if rtl {
				back, forward = forward, back
			}
			if !item.Disabled {
				if tab.Clicked() {
					choose(i, false)
				}
				switch {
				case tab.Shortcut(0, back):
					navigate(i-1, -1)
				case tab.Shortcut(0, forward):
					navigate(i+1, 1)
				case tab.Shortcut(0, ui.KeyHome):
					navigate(0, 1)
				case tab.Shortcut(0, ui.KeyEnd):
					navigate(len(items)-1, -1)
				}
				if *follow == i {
					tab.Focus()
					*follow = -1
				}
			}
			tab.Checked(i == *selected).AccessSelected(i == *selected)
			fg := tk.MutedForeground
			if i == *selected {
				fg = tk.Foreground
				if p.Line {
					tab.Draw(func(pt *ui.Painter, r ui.Rect) {
						if p.Vertical {
							x := r.X + r.W + 3
							if rtl {
								x = r.X - 5
							}
							pt.Fill(ui.Rect{X: x, Y: r.Y, W: 2, H: r.H}, tk.Foreground, 0)
						} else {
							pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H + 3, W: r.W, H: 2}, tk.Foreground, 0)
						}
					})
				} else {
					tab.Background(tk.Background).
						Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.1)).
						Shadow(0, 1, 2, -1, ui.RGBA(0, 0, 0, 0.1))
				}
			} else if !item.Disabled && tab.Hovered() {
				fg = tk.Foreground
			}
			if !item.Disabled && tab.FocusVisible() {
				tab.Border(1, tk.Ring).Shadow(0, 0, 0, 3, tk.Ring.Alpha(0.5))
			}
			tab.Children(func() {
				if item.Icon != nil {
					ui.Icon(c, item.Icon).FontSize(16).TextColor(fg).Shrink(0)
				}
				ui.Text(c, item.Label).SingleLine().FontSize(14).FontWeight(500).TextColor(fg)
			})
		}
	})
	return list
}
