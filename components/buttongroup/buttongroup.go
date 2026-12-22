// Package buttongroup is the shadcn/ui ButtonGroup for MyGo: a container
// that joins related buttons (or inputs) into one surface, squaring the
// touching corners and dropping the doubled borders between them.
//
// The group is declared up front: pass one Item per child to Group, then
// build the children in the same order, wrapping each non-button child
// with StyleItem. Items carry the corner and seam rules the group applies.
package buttongroup

import (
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
func Group(c *ui.Context, p Props, content func()) ui.Element {
	g := ui.Row(c)
	if p.Orientation == Vertical {
		g = ui.Column(c)
	}
	g.Role(ui.RoleGroup).Shrink(0)
	if nested(p.Items) {
		g.Gap(8)
	}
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
func StyleItem(c *ui.Context, e ui.Element, i int, orientation Orientation, items []Item) ui.Element {
	if i < 0 || i >= len(items) {
		return e
	}
	it := items[i]
	if it.Kind == GroupItem {
		return e
	}
	// The focused child paints over its neighbors, as the group's
	// *:focus-visible:z-10 does, so its ring crosses the seam whole.
	// Focused, not FocusVisible: a mouse-clicked text field rings too.
	if e.Focused() {
		e.ZIndex(10)
	}
	tk := theme.TokensOf(c)
	md, lg := tk.Radius-2, tk.Radius
	r := md
	if it.Kind == TextItem {
		r = lg
	}
	first, last := i == 0, i == len(items)-1
	switch {
	case first && last:
		e.Radius(r)
	case orientation == Vertical && first:
		e.Radius(r, r, 0, 0)
	case orientation == Vertical && last:
		e.Radius(0, 0, r, r)
	case orientation == Vertical:
		e.Radius(0)
	case first:
		e.Radius(r, 0, 0, r)
	case last:
		e.Radius(0, r, r, 0)
	default:
		e.Radius(0)
	}
	// The seam: between two bordered children the later one drops its
	// leading border so the pair shares one line; a borderless child next
	// to a bordered one keeps that border as the divider.
	if it.Bordered && i > 0 && items[i-1].Bordered && items[i-1].Kind != GroupItem {
		if orientation == Vertical {
			e.BorderWidth(0, 1, 1, 1)
		} else {
			e.BorderWidth(1, 1, 1, 0)
		}
	}
	return e
}

// Text draws a ButtonGroupText box with label: muted fill, border,
// radius-lg corners, centered content. Give it the group's Item rules with
// StyleItem.
func Text(c *ui.Context, label string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Center().Gap(8).PaddingX(10).
		Radius(tk.Radius).Border(1, tk.Border).Background(tk.Muted).
		FontSize(14).FontWeight(500).TextColor(tk.Foreground).Shrink(0)
	e.Children(func() { ui.Text(c, label).SingleLine() })
	return e
}

// Separator draws a ButtonGroupSeparator: a 1px input-colored rule
// stretching across the group's cross axis, with a 1px margin along it.
// Orientation names the rule's own direction: Vertical (default) divides
// children of a horizontal group.
func Separator(c *ui.Context, orientation Orientation) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Background(tk.Input).Role(ui.RoleSeparator).Shrink(0)
	if orientation == Vertical {
		e.Width(1).AlignSelf(ui.Stretch).MarginY(1)
	} else {
		e.Height(1).AlignSelf(ui.Stretch).MarginX(1)
	}
	return e
}
