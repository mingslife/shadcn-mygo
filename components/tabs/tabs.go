// Package tabs implements the shadcn/ui tab list for MyGo.
package tabs

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

var transition = &ui.Transition{
	Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)},
	Colors:    true,
	Shadow:    true,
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

// Tabs draws the default horizontal list bound to selected.
func Tabs(selected *ui.Signal[int], labels []string) ui.Element {
	items := make([]Item, len(labels))
	for i, label := range labels {
		items[i].Label = label
	}
	return WithProps(selected, items, Props{})
}

// WithProps draws a tab list bound to selected. An out-of-range index is
// clamped for a non-empty list; a selected disabled tab is left selected
// until the user chooses another. Panels are the caller's responsibility.
func WithProps(selected *ui.Signal[int], items []Item, p Props) ui.Element {
	tk := theme.TokensOf()
	if len(items) > 0 {
		cur := selected.Peek()
		if cur < 0 || cur > len(items)-1 {
			selected.Set(max(0, min(cur, len(items)-1)))
		}
	}
	orientation := ui.Horizontal
	var list ui.Element
	if p.Vertical {
		orientation = ui.Vertical
		list = ui.Column()
	} else {
		list = ui.Row()
	}
	listAttrs := []s.Attr{
		s.Gap(2), s.Padding(3), s.NoShrink(true), s.AlignSelf(s.Start),
	}
	if p.Vertical {
		listAttrs = append(listAttrs, s.Align(s.Stretch))
	} else {
		listAttrs = append(listAttrs, s.Height(32))
	}
	if p.Line {
		listAttrs = append(listAttrs, s.Gap(4))
		if p.Vertical {
			listAttrs = append(listAttrs, s.PaddingEnd(7))
		} else {
			listAttrs = append(listAttrs, s.Padding(3, 3, 7, 3))
		}
	} else {
		listAttrs = append(listAttrs,
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
		)
	}
	list.Role(ui.RoleTabList).Orientation(orientation).FocusGroup(orientation).Style(listAttrs...)
	rtl := direction.RTL()
	elements := make([]ui.Element, len(items))
	list.Children(func() {
		for i, item := range items {
			i, item := i, item
			tabAttrs := []s.Attr{
				s.Padding(2, 6), s.Radius(tk.Radius - 2), s.Gap(6),
				s.Cursor(s.CursorPointer),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.Animate(transition),
				s.Hover(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))),
				s.Checked(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))),
				s.FocusVisible(
					s.BorderWidth(1),
					s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring })),
					s.Shadow(s.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Ring.Alpha(0.5) })}),
				),
			}
			if p.Vertical {
				tabAttrs = append(tabAttrs, s.Width(s.Fill), s.Justify(s.Start))
			} else {
				tabAttrs = append(tabAttrs, s.Height(25))
			}
			if !p.Line {
				tabAttrs = append(tabAttrs,
					s.Checked(
						s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
						s.Shadow(
							s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.1)},
							s.BoxShadow{Y: 1, Blur: 2, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
						),
					),
				)
			}
			if item.Disabled {
				tabAttrs = append(tabAttrs, s.Cursor(s.CursorDefault))
			}
			tab := ui.ButtonBase().Role(ui.RoleTab).Label(item.Label).Style(tabAttrs...).FocusRing(false)
			tab.Children(func() {
				if item.Icon != nil {
					ui.Icon(item.Icon).Style(s.FontSize(16), s.NoShrink(true))
				}
				ui.Text(item.Label).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500))
			})
			tab.Checked(func() bool { return selected.Get() == i })
			tab.AccessSelected(func() bool { return selected.Get() == i })
			if p.Line {
				// The active tab carries a 2px indicator under (or beside) it.
				tab.DrawOver(func(pt *ui.Painter, r ui.Rect) {
					if selected.Peek() != i {
						return
					}
					fg := tk.Foreground
					if p.Vertical {
						x := r.X + r.W + 3
						if rtl {
							x = r.X - 5
						}
						pt.Fill(ui.Rect{X: x, Y: r.Y, W: 2, H: r.H}, fg, 0)
					} else {
						pt.Fill(ui.Rect{X: r.X, Y: r.Y + r.H + 3, W: r.W, H: 2}, fg, 0)
					}
				})
				ui.Effect(func() {
					selected.Get()
					tab.Repaint()
				})
			}
			if item.Disabled {
				tab.Disabled(true)
			} else {
				choose := func(next int) {
					if next != selected.Peek() {
						selected.Set(next)
					}
				}
				navigate := func(start, step int) {
					for n := 0; n < len(items); n++ {
						next := (start + n*step + len(items)*2) % len(items)
						if !items[next].Disabled {
							choose(next)
							if next >= 0 && next < len(elements) {
								elements[next].Focus()
							}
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
				tab.OnClick(func() {
					choose(i)
				})
				tab.OnKey(func(ev ui.KeyEvent) bool {
					switch ev.Key {
					case back:
						navigate(i-1, -1)
					case forward:
						navigate(i+1, 1)
					case ui.KeyHome:
						navigate(0, 1)
					case ui.KeyEnd:
						navigate(len(items)-1, -1)
					default:
						return false
					}
					return true
				})
			}
			elements[i] = tab
		}
	})
	return list
}
