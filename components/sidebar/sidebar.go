// Package sidebar is the shadcn/ui Sidebar for MyGo: a column at the window's
// edge holding grouped menu buttons, which folds to a rail of icons.
package sidebar

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the sidebar.
type Props struct {
	// Width is the open sidebar's width; 0 uses 240.
	Width float32
	// Collapsed folds it to a rail of icons, the caller's flag: the chevron in
	// the header folds it, and so may the app's own controls.
	Collapsed *ui.Signal[bool]
	// Collapsible is "icon" (the default), "offcanvas", or "none".
	Collapsible string
	// Side selects the border edge. The caller places the sidebar in its layout.
	Side string
}

// railWidth is what the folded sidebar keeps, as shadcn's icon width.
const railWidth = 48

func isCollapsed(p Props) bool {
	return p.Collapsible != "none" && p.Collapsed != nil && p.Collapsed.Get()
}

// Sidebar draws the column; build Header, Content and Footer inside content.
// With no Collapsed set it stays open.
func Sidebar(p Props, content func()) ui.Element {
	w := p.Width
	if w == 0 {
		w = 240
	}
	offcanvas := p.Collapsible == "offcanvas"
	width := ui.AnimateTo(func() float32 {
		if isCollapsed(p) {
			if offcanvas {
				return 0
			}
			return railWidth
		}
		return w
	}, ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.Linear})

	border := s.Pad(0, 1, 0, 0)
	if p.Side == "right" {
		border = s.Pad(0, 0, 0, 1)
	}
	// The column sits on its own surface, off the content's background.
	e := ui.Column().Style(
		s.Width(func() s.Length { return s.Px(width.Get()) }),
		s.Height(s.Fill), s.NoShrink(true), s.Gap(0), s.Overflow(s.Clip),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Sidebar })),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.BorderWidth(border),
	)
	e.Children(content)
	return e
}

// Header draws the top block, where the app's name and the fold control sit.
func Header(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(8), s.Padding(8), s.NoShrink(true))
	e.Children(content)
	return e
}

// HeaderBar is the header row shadcn puts at the top: the app's title, which
// goes when the sidebar folds, the fold control at its end, and content, as a
// dropdown menu's trigger, between them. Folded, only the control shows.
func HeaderBar(p Props, title string, content func()) ui.Element {
	row := ui.Row().Style(
		s.Align(s.Center), s.Gap(8), s.Width(s.Fill),
		s.Justify(func() s.Alignment {
			if isCollapsed(p) {
				return s.Center
			}
			return s.Start
		}),
	)
	row.Children(func() {
		ui.Show(func() bool { return !isCollapsed(p) }, func() {
			ui.Text(title).Style(
				s.SingleLine(true), s.Grow(1), s.FontSize(14), s.FontWeight(600),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
			if content != nil {
				content()
			}
		})
		Fold(p)
	})
	return row
}

// Content draws the scrollable middle between the header and footer.
func Content(content func()) ui.Element {
	e := ui.ScrollView().Style(s.Gap(0), s.Grow(1), s.Shrink(1), s.MinHeight(0), s.Width(s.Fill))
	e.Children(content)
	return e
}

// Footer draws the bottom block, as an account button.
func Footer(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(8), s.Padding(8), s.NoShrink(true))
	e.Children(content)
	return e
}

// Group draws a titled section of menu buttons; with no title it is just the
// list. Give it the sidebar's Collapsed flag to drop the title as it folds, as
// shadcn's group label goes.
func Group(title string, content func(), collapsed ...*ui.Signal[bool]) ui.Element {
	e := ui.Column().Style(s.Gap(0), s.Padding(8), s.Width(s.Fill), s.NoShrink(true))
	e.Children(func() {
		if title != "" {
			ui.Show(func() bool {
				return len(collapsed) == 0 || collapsed[0] == nil || !collapsed[0].Get()
			}, func() {
				row := ui.Row().Style(s.Height(32), s.Padding(0, 8, 0, 8), s.Align(s.Center))
				row.Children(func() {
					ui.Text(title).Style(
						s.SingleLine(true), s.FontSize(12), s.FontWeight(500),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
					)
				})
			})
		}
		ui.Column().Style(s.Gap(0), s.Width(s.Fill)).Children(content)
	})
	return e
}

// ItemProps configures a menu button.
type ItemProps struct {
	// Icon draws the leading glyph, which the folded sidebar keeps.
	Icon *ui.SVG
	// Active marks the page shown: the accent fill and the medium weight.
	Active bool
	// Collapsed folds the button to its icon alone; give it the sidebar's flag
	// so the label goes with the width.
	Collapsed *ui.Signal[bool]
	// Expanded makes it a collapsible parent: a chevron at its end, right
	// while closed and down while open, which a click toggles. Build the Sub
	// list under it while the flag is true.
	Expanded *ui.Signal[bool]
}

// Item draws one menu button; attach OnClick for the page it opens.
func Item(label string, p ItemProps) ui.Element {
	tk := theme.TokensOf()
	collapsed := p.Collapsed != nil && p.Collapsed.Get()
	attrs := []s.Attr{
		s.Align(s.Center), s.Gap(8), s.Padding(8), s.Radius(tk.Radius),
		s.Width(s.Fill), s.NoShrink(true), s.Cursor(s.CursorPointer),
	}
	if p.Active {
		attrs = append(attrs,
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
		)
	} else {
		attrs = append(attrs,
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
		)
	}
	if collapsed {
		attrs = append(attrs, s.Justify(s.Center))
	}
	e := ui.ButtonBase().Style(attrs...).Role(ui.RoleButton).Label(label).FocusRing(false)
	if p.Expanded != nil {
		e.OnClick(func() {
			p.Expanded.Set(!p.Expanded.Peek())
		})
	}
	e.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.FontSize(16), s.TextColor(func() s.Color {
				return theme.Adaptive(func(t *theme.Tokens) s.Color {
					if p.Active {
						return t.AccentForeground
					}
					return t.Foreground
				})
			}))
		}
		ui.Show(func() bool { return !collapsed }, func() {
			ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14))
			if p.Expanded != nil {
				ui.Icon(chevronRight).Style(
					s.FontSize(16),
					ui.LivePose(func() s.Transform {
						if p.Expanded.Get() {
							return s.Transform{Rotate: 90}
						}
						if direction.RTL() {
							return s.Transform{Rotate: 180}
						}
						return s.Transform{}
					}),
				)
			}
		})
	})
	return e
}

// Sub draws the nested list under a collapsible item: indented behind a thin
// guide line, as shadcn's SidebarMenuSub. Build SubItems inside.
func Sub(content func()) ui.Element {
	tk := theme.TokensOf()
	border := s.Pad(0, 0, 0, 1)
	if direction.RTL() {
		border = s.Pad(0, 1, 0, 0)
	}
	margin := s.Pad(0, 14, 0, 14)
	e := ui.Column().Style(
		s.Margin(margin), s.Padding(2, 0), s.PaddingStart(10), s.Gap(0),
		s.Width(s.Fill), s.NoShrink(true),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.BorderWidth(border),
		s.Radius(max(tk.Radius-4, 0)),
	)
	e.Children(content)
	return e
}

// SubItem draws a nested menu button, inside Sub's guide line; attach OnClick
// for the page it opens.
func SubItem(label string, active bool) ui.Element {
	tk := theme.TokensOf()
	attrs := []s.Attr{
		s.Align(s.Center), s.Height(28), s.Padding(0, 8, 0, 8), s.Radius(max(tk.Radius-4, 0)),
		s.Width(s.Fill), s.NoShrink(true), s.Cursor(s.CursorPointer),
	}
	if active {
		attrs = append(attrs,
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })),
		)
	} else {
		attrs = append(attrs,
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
		)
	}
	e := ui.ButtonBase().Style(attrs...).Role(ui.RoleButton).Label(label).FocusRing(false)
	e.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14))
	})
	return e
}

// Separator draws the rule between groups.
func Separator() ui.Element {
	return ui.Box().Style(
		s.Height(1), s.Width(s.Fill), s.Margin(0, 8, 0, 8),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
	)
}

func toggle(p Props) {
	if p.Collapsed == nil || p.Collapsible == "none" {
		return
	}
	p.Collapsed.Set(!p.Collapsed.Peek())
}

// Fold draws the header's fold control: a chevron that turns when the sidebar
// folds, as shadcn's SidebarTrigger. A click toggles p.Collapsed.
func Fold(p Props) ui.Element {
	tk := theme.TokensOf()
	e := ui.ButtonBase().Style(
		s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(max(tk.Radius-4, 0)), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
	).Role(ui.RoleButton).Label("Toggle sidebar").FocusRing(false)
	e.OnClick(func() { toggle(p) })
	e.Children(func() {
		ui.Icon(chevron).Style(
			s.FontSize(16),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			ui.LivePose(func() s.Transform {
				collapsed := isCollapsed(p)
				angle := float32(0)
				if collapsed {
					angle = 180
				}
				if direction.RTL() {
					angle = 180 - angle
				}
				return s.Transform{Rotate: angle}
			}),
		)
	})
	return e
}

// Trigger draws shadcn's SidebarTrigger for the content's header: a
// panel-left button that folds and unfolds the column. A click toggles
// p.Collapsed.
func Trigger(p Props) ui.Element {
	tk := theme.TokensOf()
	e := ui.ButtonBase().Style(
		s.Width(28), s.Height(28), s.Align(s.Center), s.Justify(s.Center),
		s.Radius(max(tk.Radius-4, 0)), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted }))),
	).Role(ui.RoleButton).Label("Toggle sidebar").FocusRing(false)
	e.OnClick(func() { toggle(p) })
	e.Children(func() {
		ui.Icon(panelLeft).Style(
			s.FontSize(16),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			ui.LivePose(func() s.Transform {
				if direction.RTL() {
					return s.Transform{Rotate: 180}
				}
				return s.Transform{}
			}),
		)
	})
	return e
}

// Shortcut handles Cmd+B (macOS) or Ctrl+B (other platforms). Call it once
// per sidebar layout, not once per control.
func Shortcut(p Props) {
	if p.Collapsed == nil || p.Collapsible == "none" {
		return
	}
	ui.Shortcut(ui.Cmd, ui.KeyB, func() { toggle(p) })
}

var (
	chevron      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	panelLeft    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/></svg>`))
)
