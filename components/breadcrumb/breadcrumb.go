// Package breadcrumb is the shadcn/ui Breadcrumb for MyGo: a trail of links to
// where a page sits, with a separator between each step.
package breadcrumb

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one step of the trail.
type Item struct {
	// Label is the step's text.
	Label string
	// Link makes it a link, muted until hovered, which reports a click; the
	// last step is the page itself, in the foreground color.
	Link bool
	// Ellipsis draws the dots of a collapsed step, for a trail too long to
	// show, as BreadcrumbEllipsis.
	Ellipsis bool
	// Href opens the url when the step is clicked, as render={<a>} with a
	// router link.
	Href string
	// Content builds custom content in place of the label, as composing
	// BreadcrumbItem children (a dropdown trigger, say). The step reports no
	// click of its own.
	Content func()
}

// Props configures the trail.
type Props struct {
	Items []Item
	// Separator overrides the chevron between steps, as custom children of
	// BreadcrumbSeparator. Nil draws the chevron, mirrored in RTL.
	Separator *ui.SVG
}

var (
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	chevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	dots         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg>`))
)

// Breadcrumb draws the trail and reports the step clicked, or -1. The last
// step is the page, drawn as text even when its Link is set, as shadcn's
// breadcrumb page.
func Breadcrumb(c *ui.Context, p Props) (ui.Element, int) {
	tk := theme.TokensOf(c)
	items := p.Items
	sep := p.Separator
	if sep == nil {
		sep = chevronRight
		if direction.RTL(c) {
			sep = chevronLeft
		}
	}
	chosen := -1
	root := ui.Row(c).Center().Gap(6).Wrap().FontSize(14).Role(ui.RoleNavigation)
	root.Label("Breadcrumb")
	root.Children(func() {
		for i, it := range items {
			i, it := i, it
			last := i == len(items)-1
			if i > 0 {
				ui.Icon(c, sep).FontSize(14).TextColor(tk.MutedForeground)
			}
			if it.Content != nil {
				it.Content()
				continue
			}
			if it.Ellipsis {
				// A 20 box with the 16 dots, as shadcn's BreadcrumbEllipsis.
				ui.Box(c).Size(20, 20).Center().Children(func() {
					ui.Icon(c, dots).FontSize(16).TextColor(tk.MutedForeground)
				})
				continue
			}
			if !it.Link || last {
				ui.Text(c, it.Label).SingleLine().FontSize(14).TextColor(tk.Foreground)
				continue
			}
			link := ui.ButtonBase(c).Padding(0).Height(20).FocusRing(false).
				Cursor(ui.CursorPointer).Background(ui.Transparent)
			link.Children(func() {
				txt := ui.Text(c, it.Label).SingleLine().FontSize(14).
					TextColor(tk.MutedForeground)
				if link.Hovered() {
					txt.TextColor(tk.Foreground)
				}
			})
			if link.Clicked() {
				chosen = i
				if it.Href != "" {
					c.OpenURL(it.Href)
				}
			}
		}
	})
	return root, chosen
}