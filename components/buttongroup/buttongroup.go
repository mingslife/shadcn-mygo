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
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	var g ui.Element
	if p.Orientation == Vertical {
		g = ui.Column()
	} else {
		g = ui.Row()
	}
	attrs := []s.Attr{s.NoShrink(true)}
	if nested(p.Items) {
		attrs = append(attrs, s.Gap(8))
	}
	if p.Title != "" {
		g.Label(p.Title)
	}
	g.Style(attrs...).Role(ui.RoleGroup)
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
	// The focused child paints over its neighbors, as the group's
	// *:focus-visible:relative *:focus-visible:z-10 does, so its ring
	// crosses the seam whole.
	e.Style(s.FocusVisible(s.ZIndex(10), s.Position(s.Relative)))
	// In a group every child takes rounded-lg (in-data-[slot=button-group]
	// on the small sizes), whatever its own size, and the group squares the
	// seams: the outer corners are always Radius.
	r := theme.TokensOf().Radius
	// Radii and borders are physical, so in a horizontal RTL row the first
	// item sits on the right and the group's logical sides flip.
	rtl := orientation == Horizontal && direction.RTL()
	first, last := i == 0, i == len(items)-1
	var attrs []s.Attr
	switch {
	case first && last:
		attrs = append(attrs, s.Radius(r))
	case orientation == Vertical && first:
		attrs = append(attrs, s.Radius(r, r, 0, 0))
	case orientation == Vertical && last:
		attrs = append(attrs, s.Radius(0, 0, r, r))
	case orientation == Vertical:
		attrs = append(attrs, s.Radius(0))
	case first && rtl:
		attrs = append(attrs, s.Radius(0, r, r, 0))
	case first:
		attrs = append(attrs, s.Radius(r, 0, 0, r))
	case last && rtl:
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
		switch {
		case orientation == Vertical:
			attrs = append(attrs, s.BorderWidth(0, 1, 1, 1))
		case rtl:
			// The later item is to the left: drop its right border.
			attrs = append(attrs, s.BorderWidth(1, 0, 1, 1))
		default:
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
		s.Radius(tk.Radius), s.BorderWidth(1), s.BorderColor(tk.Border),
		s.Background(tk.Muted), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground), s.NoShrink(true),
	)
	e.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	return e
}

// Separator draws a ButtonGroupSeparator: a 1px input-colored rule
// stretching across the group's cross axis, with a 1px margin along it.
// Orientation names the rule's own direction: Vertical (default) divides
// children of a horizontal group.
func Separator(orientation Orientation) ui.Element {
	tk := theme.TokensOf()
	e := ui.Box().Style(s.Background(tk.Input), s.NoShrink(true)).Role(ui.RoleSeparator)
	if orientation == Vertical {
		e.Style(s.Width(1), s.AlignSelf(s.Stretch), s.Margin(1, 0, 1, 0))
	} else {
		e.Style(s.Height(1), s.AlignSelf(s.Stretch), s.Margin(0, 1, 0, 1))
	}
	return e
}
