// Package togglegroup is the shadcn/ui Toggle Group for MyGo: a row (or
// column) of toggles sharing a variant and size, bound to the caller's
// flags. Spacing 0 joins the items into one connected strip.
package togglegroup

import (
	s "github.com/egoist/mygo/style"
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
// ToggleGroupContext.
type groupCtx struct {
	p        Props
	spacing  int
	vertical bool
	idx      int
	items    []ui.Element
	hasIcon  []bool
}

var stack []*groupCtx

// Group opens the group; build Items inside content. Items toggle their
// own flags: for single selection, bind each to selected == value and set
// selected on click.
func Group(p Props, content func()) ui.Element {
	spacing := 2
	if p.Spacing != nil {
		spacing = *p.Spacing
	}
	gap := float32(spacing) * 4
	var g ui.Element
	if p.Orientation == Vertical {
		g = ui.Column().Style(s.Gap(gap))
	} else {
		g = ui.Row().Style(s.Gap(gap), s.Align(s.Center))
	}
	g.Style(s.NoShrink(true))
	cx := &groupCtx{p: p, spacing: spacing, vertical: p.Orientation == Vertical}
	stack = append(stack, cx)
	g.Children(content)
	stack = stack[:len(stack)-1]
	if spacing == 0 {
		for i, e := range cx.items {
			styleConnected(e, cx, i, len(cx.items))
		}
	}
	return g
}

// Item draws one toggle of the group, pressing with on: a leading icon
// and a medium-weight label, either optional.
func Item(on *ui.Signal[bool], label string, icon *ui.SVG) ui.Element {
	cx := stack[len(stack)-1]
	fs, iconSize := float32(14), float32(16)
	if cx.p.Size == toggle.SizeSM {
		fs, iconSize = 12.8, 14
	}
	return item(on, icon != nil, func() {
		if icon != nil {
			ui.Icon(icon).Style(s.FontSize(iconSize), s.NoShrink(true))
		}
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true), s.FontSize(fs), s.FontWeight(500))
		}
	})
}

// ItemContent is Item with custom content, as a ToggleGroupItem holding
// more than an icon and label. The group's variant and size still style
// the button; restyle the returned element for a custom box.
func ItemContent(on *ui.Signal[bool], content func()) ui.Element {
	return item(on, false, content)
}

func item(on *ui.Signal[bool], hasIcon bool, content func()) ui.Element {
	cx := stack[len(stack)-1]
	e := toggle.Base(on, toggle.Props{
		Variant:  cx.p.Variant,
		Size:     cx.p.Size,
		Disabled: cx.p.Disabled,
	})
	if hasIcon {
		pl := float32(8)
		if cx.p.Size == toggle.SizeSM {
			pl = 6
		}
		e.Style(s.PaddingStart(pl))
	}
	cx.items = append(cx.items, e)
	cx.hasIcon = append(cx.hasIcon, hasIcon)
	cx.idx++
	e.Children(content)
	return e
}

// styleConnected joins an item into the strip: square corners except the
// strip's ends, and no seam border where the previous item's edge sits.
func styleConnected(e ui.Element, cx *groupCtx, i, total int) {
	tk := theme.TokensOf()
	r := tk.Radius
	if cx.p.Size == toggle.SizeSM {
		r = min(tk.Radius-2, 10)
	}
	first, last := i == 0, i == total-1
	attrs := []s.Attr{s.Padding(0, 8, 0, 8)}
	switch {
	case first && last:
		attrs = append(attrs, s.Radius(r))
	case cx.vertical && first:
		attrs = append(attrs, s.Radius(r, r, 0, 0))
	case cx.vertical && last:
		attrs = append(attrs, s.Radius(0, 0, r, r))
	case first:
		attrs = append(attrs, s.Radius(r, 0, 0, r))
	case last:
		attrs = append(attrs, s.Radius(0, r, r, 0))
	default:
		attrs = append(attrs, s.Radius(0))
	}
	if cx.p.Variant == toggle.Outline && !first {
		if cx.vertical {
			attrs = append(attrs, s.BorderWidth(0, 1, 1, 1))
		} else {
			attrs = append(attrs, s.BorderWidth(1, 1, 1, 0))
		}
	}
	e.Style(attrs...)
}
