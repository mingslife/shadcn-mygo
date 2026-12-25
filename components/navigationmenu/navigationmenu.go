// Package navigationmenu is the shadcn/ui Navigation Menu for MyGo: a row of
// site links, some of which open a panel of grouped links under them.
package navigationmenu

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one entry of the menu bar.
type Item struct {
	// Label is the entry's text; link entries draw no chevron.
	Label string
	// Open is the flag of the panel an entry with a Panel opens.
	Open *ui.Signal[bool]
	// Panel builds that panel's content; nil makes a plain link.
	Panel func()
	// Active marks the entry as the page shown.
	Active bool
	// OnClick runs when a plain link entry (Panel == nil) is clicked.
	OnClick func()
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

// Menu draws the navigation bar. Hover or click a panel entry to open it;
// leaving the menu, clicking elsewhere or Escape closes it.
func Menu(items []Item) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	rtl := direction.RTL()
	var cancelOpen, cancelClose func()
	clearOpen := func() {
		if cancelOpen != nil {
			cancelOpen()
			cancelOpen = nil
		}
	}
	clearClose := func() {
		if cancelClose != nil {
			cancelClose()
			cancelClose = nil
		}
	}
	ui.OnCleanup(func() {
		clearOpen()
		clearClose()
	})
	show := func(index int) {
		for j := range items {
			if items[j].Panel != nil && items[j].Open != nil {
				items[j].Open.Set(j == index)
			}
		}
	}
	scheduleClose := func() {
		clearClose()
		cancelClose = c.After(50*time.Millisecond, func() {
			cancelClose = nil
			show(-1)
		})
	}

	root := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(0)).Role(ui.RoleNavigation)
	root.Label("Main")
	root.Children(func() {
		for i, it := range items {
			i, it := i, it

			attrs := []s.Attr{
				s.Align(s.Center), s.Justify(s.Center), s.Gap(4), s.Height(36),
				s.Padding(0, 10, 0, 10), s.Radius(tk.Radius), s.NoShrink(true),
				s.Cursor(s.CursorPointer),
			}
			if it.Active {
				attrs = append(attrs, s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
					return theme.Over(t.Background, t.Muted.Alpha(0.5))
				})))
			} else {
				attrs = append(attrs,
					s.Background(func() s.Color {
						if it.Open != nil && it.Open.Get() {
							return theme.Adaptive(func(t *theme.Tokens) s.Color { return theme.Over(t.Background, t.Muted.Alpha(0.5)) })
						}
						return s.Transparent
					}),
					s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
				)
			}

			trigger := ui.Row().Style(attrs...).Focusable().Label(it.Label)
			trigger.Role(ui.RoleLink)
			if it.Panel != nil {
				trigger.Role(ui.RoleButton)
				if it.Open != nil {
					trigger.Expanded(it.Open)
				}
			}
			trigger.Children(func() {
				ui.Text(it.Label).Style(
					s.SingleLine(true), s.FontSize(14), s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				)
				if it.Panel != nil {
					rotate := ui.AnimateTo(func() float32 {
						if it.Open != nil && it.Open.Get() {
							return 180
						}
						return 0
					}, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)})
					ui.Icon(chevron).Style(
						s.FontSize(12),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
						s.Rotate(rotate.Get),
					)
				}
			})

			trigger.OnPress(func(down bool) {
				if down && it.Open != nil {
					clearOpen()
					clearClose()
				}
			})
			trigger.OnClick(func() {
				if it.Panel != nil && it.Open != nil {
					clearOpen()
					clearClose()
					if it.Open.Peek() {
						show(-1)
					} else {
						show(i)
					}
				} else if it.OnClick != nil {
					it.OnClick()
				}
			})
			if it.Panel != nil && it.Open != nil {
				trigger.OnHover(func(in bool) {
					if !in {
						clearOpen()
						scheduleClose()
						return
					}
					clearClose()
					if !it.Open.Peek() {
						clearOpen()
						cancelOpen = c.After(50*time.Millisecond, func() {
							cancelOpen = nil
							show(i)
						})
					}
				})
				ui.PopoverBase(trigger, it.Open, func(panel ui.Element) {
					panel.OnHover(func(in bool) {
						if in {
							clearClose()
						} else {
							scheduleClose()
						}
					})
					if rtl {
						panel.Direction(ui.RightToLeft)
					}
					panel.Style(
						s.MinWidth(200), s.Padding(4), s.Radius(tk.Radius),
						s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
						s.FontSize(14),
						s.Shadow(
							s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })},
							s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.1)},
							s.BoxShadow{Y: 1, Blur: 2, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
						),
					).Children(func() {
						ui.ScrollView().Style(s.Width(s.Fill)).Scrollbars(false).Children(it.Panel)
					})
				}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 8})
			}
		}
	})
	return root
}

// Link draws one entry of a panel: an icon, a title and a muted line under it,
// as shadcn's navigation menu link. Attach OnClick on the returned element.
func Link(icon *ui.SVG, title, description string) ui.Element {
	tk := theme.TokensOf()
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	e := ui.Row().Style(
		s.Align(s.Center), s.Gap(8), s.Padding(8), s.Radius(tk.Radius-4),
		s.Width(s.Fill), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
	)
	e.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(16), s.TextColor(fg))
		}
		col := ui.Column().Style(s.Gap(4), s.Grow(1))
		col.Children(func() {
			ui.Text(title).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(fg))
			if description != "" {
				ui.Text(description).Style(
					s.MaxLines(2), s.FontSize(14),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
		})
	})
	return e
}

// Column draws a titled group of links inside a panel, as shadcn's row of
// columns of links.
func Column(title string, content func()) ui.Element {
	e := ui.Column().Style(s.Gap(2), s.Grow(1), s.NoShrink(true))
	e.Children(func() {
		if title != "" {
			row := ui.Row().Style(s.Padding(8, 8))
			row.Children(func() {
				ui.Text(title).Style(
					s.SingleLine(true), s.FontSize(12), s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			})
		}
		content()
	})
	return e
}
