// Package dropdownmenu is the shadcn/ui Dropdown Menu for MyGo: a menu opened
// by a trigger button, with items, shortcuts, checkable items, labels,
// separators and submenus.
package dropdownmenu

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// themeRTL reports whether the subtree being built goes right to left.
func themeRTL() bool { return direction.RTL() }

type Props struct {
	// Width sets the panel width; 0 fits the content, at least 128.
	Width float32
	// AlignEnd anchors the panel's end edge to the trigger's end edge, as
	// DropdownMenuContent align="end"; the default aligns the start edges.
	AlignEnd bool
}

var entrance = ui.Transition{
	Animation: ui.Animation{
		Duration: 100 * time.Millisecond,
		Ease:     ui.CubicBezier(0.16, 1, 0.3, 1),
	},
	ExitDuration: 80 * time.Millisecond,
	ExitEase:     ui.CubicBezier(0.16, 1, 0.3, 1),
	Opacity:      true,
	Pose:         true,
}

var (
	check        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Menu anchors a panel of items to trigger while open is true; build items with
// Item, CheckItem, RadioItem, Label, Separator and SubMenu inside content.
func Menu(trigger ui.Element, open *ui.Signal[bool], p Props, content func()) {
	c := ui.Current()
	tk := theme.TokensOf()
	rtl := direction.RTL()
	trigger.OnClick(func() {
		open.Set(!open.Peek())
	})
	place := ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4}
	if p.AlignEnd {
		place.Align = s.End
	}
	winSize := c.Size()
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		// cn-dropdown-menu-content: min-w-32 (128), rounded-lg, p-1, bg-popover,
		// ring-foreground/10 (a spread shadow, so it takes no layout) and
		// shadow-md.
		attrs := []s.Attr{
			s.Padding(4),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.Shadow(
				s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -1, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 2, Blur: 4, Spread: -2, Color: s.RGBA(0, 0, 0, 0.1)},
			),
			ui.Animate(&entrance),
			s.Enter(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
		}
		if p.Width > 0 {
			attrs = append(attrs, s.Width(p.Width))
		} else {
			attrs = append(attrs, s.MinWidth(128))
		}
		panel.Role(ui.RoleMenu).Style(attrs...)
		panel.Children(func() {
			// The layer flips to the side with more room (4 DIPs clear of the
			// window's edge, 4 DIPs off the trigger); cap the list to that room
			// less the panel's p-1, so it scrolls inside.
			room := func() float32 {
				h := winSize.Get().Height
				r := trigger.Bounds()
				return max(h-4-(r.Y+r.H+4), r.Y-4-4)
			}
			ui.ScrollView().Style(
				s.Width(s.Fill),
				s.MaxHeight(func() s.Length { return s.Px(max(24, room()-8)) }),
			).Scrollbars(false).Children(content)
		})
	}, place)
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

// Item draws one action row.
func Item(label string, p ItemProps) ui.Element {
	return item(label, p, ui.RoleMenuItem, false)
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

func boolGetter[V ui.BoolValue](v V) func() bool {
	switch x := any(v).(type) {
	case bool:
		return func() bool { return x }
	case *ui.Signal[bool]:
		return x.Get
	case ui.Reader[bool]:
		return x.Get
	case func() bool:
		return x
	default:
		return func() bool { return false }
	}
}

func item[V ui.BoolValue](label string, p ItemProps, role ui.AccessRole, checked V) ui.Element {
	tk := theme.TokensOf()
	pl := float32(6)
	if p.Inset {
		pl = 28
	}
	choice := role == ui.RoleMenuItemCheckBox || role == ui.RoleMenuItemRadio
	isChecked := boolGetter(checked)

	attrs := []s.Attr{
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(4, 6, 4, pl),
		s.Radius(tk.Radius - 2),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Width(s.Fill),
	}
	if choice && !leadingChoice {
		attrs = append(attrs, s.PaddingStart(6), s.PaddingEnd(8))
	}
	hoverSig := ui.NewSignal(false)
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	} else if p.Destructive {
		attrs = append(attrs, s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Popover, t.Destructive.Alpha(0.2))
			}
			return theme.Over(t.Popover, t.Destructive.Alpha(0.1))
		}))))
	} else {
		attrs = append(attrs, s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent }))))
	}

	row := ui.Row().Style(attrs...).Role(role).Disabled(p.Disabled)
	if p.Disabled {
		row.DimDisabled(false)
	} else {
		row.OnHover(func(in bool) { hoverSig.Set(in) })
	}
	if choice {
		row.Checked(isChecked)
	}

	fg := func() s.Color {
		if p.Destructive {
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
		}
		if !p.Disabled && hoverSig.Get() {
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })
		}
		return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	}
	shortcutFG := func() s.Color {
		if p.Destructive {
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
		}
		if !p.Disabled && hoverSig.Get() {
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })
		}
		return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
	}

	row.Children(func() {
		if choice && leadingChoice {
			box := ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
			box.Children(func() {
				ui.Show(isChecked, func() {
					ui.Icon(check).Style(s.FontSize(16), s.TextColor(fg))
				})
			})
		}
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.FontSize(16), s.TextColor(fg))
		}
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14), s.FixedLineHeight(20), s.TextColor(fg))
		if p.Shortcut != "" {
			ui.Text(p.Shortcut).Style(s.SingleLine(true), s.FontSize(12), s.FixedLineHeight(16), s.LetterSpacing(1.2), s.TextColor(shortcutFG))
		}
		if choice && !leadingChoice {
			box := ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
			box.Children(func() {
				ui.Show(isChecked, func() {
					ui.Icon(check).Style(s.FontSize(16), s.TextColor(fg))
				})
			})
		}
	})
	return row
}

// CheckItem draws a toggle with a trailing check when selected.
func CheckItem[V ui.BoolValue](label string, checked V) ui.Element {
	return CheckItemWith(label, checked, ItemProps{})
}

// CheckItemWith is CheckItem with optional item styling, icons and disabled state.
func CheckItemWith[V ui.BoolValue](label string, checked V, p ItemProps) ui.Element {
	return item(label, p, ui.RoleMenuItemCheckBox, checked)
}

// RadioItem draws an exclusive choice using the same trailing check as a toggle.
func RadioItem[V ui.BoolValue](label string, selected V, p ItemProps) ui.Element {
	return item(label, p, ui.RoleMenuItemRadio, selected)
}

// subGrace is the hover-intent grace after the pointer leaves the row and
// the panel, so it can cross the gap between them without the panel closing.
const subGrace = 300 * time.Millisecond

type SubMenuProps struct {
	Icon *ui.SVG
	// ChildOpen keeps this panel visible while an attached descendant is open.
	ChildOpen *ui.Signal[bool]
	// MinWidth sets the panel's minimum width; 0 uses 96 (min-w-24).
	MinWidth float32
}

// SubMenu draws the row that opens content in a panel to its right, while
// open is true: on hover, as shadcn's menus, and on a click, which toggles it.
func SubMenu(label string, open *ui.Signal[bool], content func()) ui.Element {
	return SubMenuWith(label, open, SubMenuProps{}, content)
}

// SubMenuWith configures the submenu's trigger and optional nested state.
func SubMenuWith(label string, open *ui.Signal[bool], p SubMenuProps, content func()) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()

	var rowHovered, panelHovered, suppress bool
	var cancelClose func()
	clearClose := func() {
		if cancelClose != nil {
			cancelClose()
			cancelClose = nil
		}
	}
	ui.OnCleanup(clearClose)

	scheduleClose := func() {
		if cancelClose != nil || !open.Peek() {
			return
		}
		if p.ChildOpen != nil && p.ChildOpen.Peek() {
			return
		}
		cancelClose = c.After(subGrace, func() {
			cancelClose = nil
			if !rowHovered && !panelHovered && (p.ChildOpen == nil || !p.ChildOpen.Peek()) {
				open.Set(false)
			}
		})
	}

	fg := func() s.Color {
		if open.Get() {
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.AccentForeground })
		}
		return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	}

	row := ui.Row().Style(
		s.Align(s.Center),
		s.Gap(6),
		s.Padding(4, 6),
		s.Radius(tk.Radius-2),
		s.Cursor(s.CursorPointer),
		s.NoShrink(true),
		s.Width(s.Fill),
		s.Background(func() s.Color {
			if open.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })
			}
			return s.Transparent
		}),
		s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent }))),
	).Role(ui.RoleMenuItem).HasPopup(ui.PopupMenu).Expanded(open)

	row.OnClick(func() {
		next := !open.Peek()
		open.Set(next)
		suppress = !next
		clearClose()
	})
	row.OnHover(func(in bool) {
		rowHovered = in
		if in {
			clearClose()
			if !suppress {
				open.Set(true)
			}
		} else {
			suppress = false
			if !panelHovered {
				scheduleClose()
			}
		}
	})

	rtl := themeRTL()
	row.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(s.FontSize(16), s.TextColor(fg))
		}
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14), s.FixedLineHeight(20), s.TextColor(fg))
		chevAttrs := []s.Attr{s.FontSize(16), s.TextColor(fg)}
		if rtl {
			chevAttrs = append(chevAttrs, s.Rotate(180))
		}
		ui.Icon(chevronRight).Style(chevAttrs...)
	})

	place := ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 4}
	if rtl {
		place.Side = ui.SideLeft
	}
	ui.PopoverBase(row, open, func(panel ui.Element) {
		if rtl {
			panel.Direction(ui.RightToLeft)
		}
		minW := p.MinWidth
		if minW == 0 {
			minW = 96
		}
		// cn-dropdown-menu-sub-content: min-w-24 (96), rounded-lg, p-1,
		// ring-foreground/10 and shadow-lg.
		panel.Role(ui.RoleMenu).Style(
			s.MinWidth(minW),
			s.Padding(4),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.Shadow(
				s.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground.Alpha(0.1) })},
				s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
			ui.Animate(&entrance),
			s.Enter(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
			s.Exit(s.Y(-4), s.Opacity(0), s.Scale(0.95)),
		)
		panel.OnHover(func(in bool) {
			panelHovered = in
			if in {
				clearClose()
			} else if !rowHovered {
				scheduleClose()
			}
		})
		ui.OnCleanup(func() {
			panelHovered = false
		})
		panel.Children(content)
	}, place)

	return row
}

// Separator draws a 1px rule between items.
func Separator() ui.Element {
	return ui.Box().Style(
		s.Height(1),
		s.Width(s.Fill),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Margin(4, -4, 4, -4),
	)
}

// Label draws a muted section heading.
func Label(text string) ui.Element {
	e := ui.Row().Style(s.Padding(4, 6))
	e.Children(func() {
		ui.Text(text).Style(
			s.SingleLine(true),
			s.FontSize(12),
			s.FixedLineHeight(16),
			s.FontWeight(500),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
		)
	})
	return e
}
