// Package buttongroup is the shadcn/ui ButtonGroup for MyGo: a container
// that joins related buttons (or inputs) into one surface, squaring the
// touching corners and dropping the doubled borders between them.
//
// The group is declared up front: pass one Item per child to Group, then
// build the children in the same order, wrapping each non-button child
// with StyleItem. Items carry the corner and seam rules the group applies.
package buttongroup

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation lays the group out along a row or a column.
type Orientation int

const (
	Horizontal Orientation = iota
	Vertical
)

// Kind is what an Item holds, which decides its corner radius and how its
// border meets the next item's.
type Kind int

const (
	// ButtonItem is a button from components/button: radius-md corners,
	// and a border only when its variant is Outline.
	ButtonItem Kind = iota
	// TextItem is Text's box: radius-lg corners and a border.
	TextItem
	// GroupItem is a nested Group: no surface of its own, gap 8 between
	// its children.
	GroupItem
)

// Item describes one child of a group, in order. Bordered tells whether the
// child draws a border (true for Outline buttons, Text and inputs); the
// group removes the seam border between two bordered children and keeps it
// when only one side has one, as shadcn's border-l-0 does.
type Item struct {
	Kind     Kind
	Bordered bool
}

// Button is a ButtonItem; bordered reports an Outline variant.
func Button(bordered bool) Item { return Item{Kind: ButtonItem, Bordered: bordered} }

// Props configures Group.
type Props struct {
	// Orientation lays the children along a row (default) or a column.
	Orientation Orientation
	// Items describes the children in order; extra children keep their own
	// look, missing items are ignored.
	Items []Item
	// Title names the group for assistive technology (aria-label).
	Title string
}

// Group opens the group's row or column; build the children inside content
// in the order of p.Items.
func Group(p Props, content func()) ui.Element {
	g := ui.Row()
	if p.Orientation == Vertical {
		g = ui.Column()
	}
	attrs := []s.Attr{s.Shrink(0)}
	if nested(p.Items) {
		attrs = append(attrs, s.Gap(8))
	}
	g.Role(ui.RoleGroup).Style(attrs...)
	if p.Title != "" {
		g.Label(p.Title)
	}
	g.Children(content)
	return g
}

func nested(items []Item) bool {
	for _, it := range items {
		if it.Kind == GroupItem {
			return true
		}
	}
	return false
}

// StyleItem applies the group's rule for the i-th child to e: the corner
// radius by position (first keeps its leading corners rounded, last its
// trailing ones, middles are square) and the seam border width. Pass the
// same Items and orientation given to Group.
func StyleItem(e ui.Element, i int, orientation Orientation, items []Item) ui.Element {
	if i < 0 || i >= len(items) {
		return e
	}
	it := items[i]
	if it.Kind == GroupItem {
		return e
	}
	tk := theme.TokensOf()
	md, lg := tk.Radius-2, tk.Radius
	r := md
	if it.Kind == TextItem {
		r = lg
	}
	first, last := i == 0, i == len(items)-1
	attrs := []s.Attr{
		// The focused child paints over its neighbors so its ring crosses the seam whole.
		s.Focused(s.ZIndex(10)),
	}
	switch {
	case first && last:
		attrs = append(attrs, s.Radius(r))
	case orientation == Vertical && first:
		attrs = append(attrs, s.Radius(r, r, 0, 0))
	case orientation == Vertical && last:
		attrs = append(attrs, s.Radius(0, 0, r, r))
	case orientation == Vertical:
		attrs = append(attrs, s.Radius(0))
	case first:
		attrs = append(attrs, s.Radius(r, 0, 0, r))
	case last:
		attrs = append(attrs, s.Radius(0, r, r, 0))
	default:
		attrs = append(attrs, s.Radius(0))
	}
	// The seam: between two bordered children the later one drops its
	// leading border so the pair shares one line; a borderless child next
	// to a bordered one keeps that border as the divider.
	if it.Bordered && i > 0 && items[i-1].Bordered && items[i-1].Kind != GroupItem {
		if orientation == Vertical {
			attrs = append(attrs, s.BorderWidth(0, 1, 1, 1))
		} else {
			attrs = append(attrs, s.BorderWidth(1, 1, 1, 0))
		}
	}
	return e.Style(attrs...)
}

// Text draws a ButtonGroupText box with label: muted fill, border,
// radius-lg corners, centered content. Give it the group's Item rules with
// StyleItem.
func Text(label string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(
		s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Padding(0, 10, 0, 10),
		s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
		s.FontSize(14), s.FontWeight(500),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		s.NoShrink(true),
	)
	e.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	return e
}

// Separator draws a ButtonGroupSeparator: a 1px input-colored rule
// stretching across the group's cross axis, with a 1px margin along it.
// Orientation names the rule's own direction: Vertical (default) divides
// children of a horizontal group.
func Separator(orientation Orientation) ui.Element {
	attrs := []s.Attr{
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Input })),
		s.NoShrink(true),
		s.AlignSelf(s.Stretch),
	}
	if orientation == Vertical {
		attrs = append(attrs, s.Width(1), s.Margin(1, 0))
	} else {
		attrs = append(attrs, s.Height(1), s.Margin(0, 1))
	}
	return ui.Box().Style(attrs...).Role(ui.RoleSeparator)
}
