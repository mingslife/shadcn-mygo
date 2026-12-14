// Package breadcrumb is the shadcn/ui Breadcrumb for MyGo: a trail of links to
// where a page sits, with a chevron between each.
package breadcrumb

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one step of the trail.
type Item struct {
	// Label is the step's text.
	Label string
	// Link makes it a link, muted until hovered, which reports a click; the
	// last step is the page itself, in the foreground color.
	Link bool
	// Ellipsis draws a "…" instead of a label, for a trail too long to show.
	Ellipsis bool
}

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))

// Breadcrumb draws the trail and reports the step clicked, or -1. The last
// step is the page, drawn as text even when its Link is set, as shadcn's
// breadcrumb page.
func Breadcrumb(c *ui.Context, items []Item) (ui.Element, int) {
	tk := theme.TokensOf(c)
	chosen := -1
	root := ui.Row(c).Center().Gap(6).Wrap().FontSize(14).Role(ui.RoleNavigation)
	root.Label("Breadcrumb")
	root.Children(func() {
		for i, it := range items {
			i, it := i, it
			last := i == len(items)-1
			if i > 0 {
				ui.Icon(c, chevron).FontSize(14).TextColor(tk.MutedForeground)
			}
			if it.Ellipsis {
				// A wide ellipsis, as shadcn's BreadcrumbEllipsis with its icon.
				ui.Text(c, "…").FontSize(14).MinWidth(20).TextAlign(ui.Center).
					TextColor(tk.MutedForeground)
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
					txt.TextColor(tk.Foreground).Underline()
				}
			})
			if link.Clicked() {
				chosen = i
			}
		}
	})
	return root, chosen
}
