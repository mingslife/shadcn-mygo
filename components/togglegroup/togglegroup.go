// Package togglegroup is the shadcn/ui Toggle Group for MyGo: a row (or
// column) of toggles sharing a variant and size, bound to the caller's
// flags. Spacing 0 joins the items into one connected strip.
package togglegroup

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/toggle"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Orientation lays the toggles out.
type Orientation int

const (
	Horizontal Orientation = iota
	Vertical
)

type Props struct {
	// Variant styles every item: Outline adds a border.
	Variant toggle.Variant
	// Size sizes every item (32 default, 28 SM, 36 LG).
	Size toggle.Size
	// Spacing is the gap between items in 4px units; nil uses the default
	// 2 (8px), 0 joins the items into one connected strip.
	Spacing *int
	// Orientation lays the items in a row (default) or a column.
	Orientation Orientation
	// Disabled fades every item and stops them responding.
	Disabled bool
}

// groupCtx is the build-time context open groups pass to their items, as
// ToggleGroupContext. total is the previous frame's item count, so the
// last item of a connected strip can round its end corners.
type groupCtx struct {
	p        Props
	spacing  int
	vertical bool
	idx      int
	total    *int
}

var stack []*groupCtx

// Group opens the group; build Items inside content. Items toggle their
// own flags: for single selection, bind each to selected == value and set
// selected on Changed.
func Group(c *ui.Context, p Props, content func()) ui.Element {
	spacing := 2
	if p.Spacing != nil {
		spacing = *p.Spacing
	}
	gap := float32(spacing) * 4
	var g ui.Element
	if p.Orientation == Vertical {
		g = ui.Column(c).Gap(gap)
	} else {
		g = ui.Row(c).Gap(gap).AlignItems(ui.Center)
	}
	g.Shrink(0)
	total := ui.Local(g, "count", func() int { return 0 })
	cx := &groupCtx{p: p, spacing: spacing, vertical: p.Orientation == Vertical, total: total}
	stack = append(stack, cx)
	g.Children(content)
	stack = stack[:len(stack)-1]
	if cx.idx != *total {
		*total = cx.idx
		c.Invalidate()
	}
	return g
}

// Item draws one toggle of the group, pressing with *on: a leading icon
// and a medium-weight label, either optional.
func Item(c *ui.Context, on *bool, label string, icon *ui.SVG) ui.Element {
	cx := stack[len(stack)-1]
	fs, iconSize := float32(14), float32(16)
	if cx.p.Size == toggle.SizeSM {
		fs, iconSize = 12.8, 14
	}
	return item(c, on, icon != nil, func() {
		if icon != nil {
			ui.Icon(c, icon).FontSize(iconSize)
		}
		if label != "" {
			ui.Text(c, label).SingleLine().FontSize(fs).FontWeight(500)
		}
	})
}

// ItemContent is Item with custom content, as a ToggleGroupItem holding
// more than an icon and label. The group's variant and size still style
// the button; restyle the returned element for a custom box.
func ItemContent(c *ui.Context, on *bool, content func()) ui.Element {
	return item(c, on, false, content)
}

func item(c *ui.Context, on *bool, hasIcon bool, content func()) ui.Element {
	cx := stack[len(stack)-1]
	i := cx.idx
	cx.idx++
	e := toggle.Base(c, on, toggle.Props{
		Variant:  cx.p.Variant,
		Size:     cx.p.Size,
		Disabled: cx.p.Disabled,
	})
	if hasIcon {
		pl := float32(8)
		if cx.p.Size == toggle.SizeSM {
			pl = 6
		}
		e.PaddingStart(pl)
	}
	if cx.spacing == 0 {
		styleConnected(e, cx, i, theme.TokensOf(c))
	}
	e.Children(content)
	return e
}

// styleConnected joins an item into the strip: square corners except the
// strip's ends, and no seam border where the previous item's edge sits.
func styleConnected(e ui.Element, cx *groupCtx, i int, tk *theme.Tokens) {
	r := tk.Radius
	if cx.p.Size == toggle.SizeSM {
		r = min(tk.Radius-2, 10)
	}
	e.PaddingX(8)
	first, last := i == 0, i == *cx.total-1
	switch {
	case first && last:
		e.Radius(r)
	case cx.vertical && first:
		e.Radius(r, r, 0, 0)
	case cx.vertical && last:
		e.Radius(0, 0, r, r)
	case first:
		e.Radius(r, 0, 0, r)
	case last:
		e.Radius(0, r, r, 0)
	default:
		e.Radius(0)
	}
	if cx.p.Variant == toggle.Outline && !first {
		if cx.vertical {
			e.BorderWidth(0, 1, 1, 1)
		} else {
			e.BorderWidth(1, 1, 1, 0)
		}
	}
}
