// Package breadcrumb is the shadcn/ui Breadcrumb for MyGo: a trail of links to
// where a page sits, with a separator between each step.
package breadcrumb

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Item is one step of the trail.
type Item struct {
	// Label is the step's text.
	Label string
	// Link makes it a link, muted until hovered; the last step is the page
	// itself, in the foreground color.
	Link bool
	// Ellipsis draws the dots of a collapsed step, for a trail too long to
	// show, as BreadcrumbEllipsis.
	Ellipsis bool
	// Href opens the url when the step is clicked, as render={<a>} with a
	// router link.
	Href string
	// OnClick runs when a link step is clicked.
	OnClick func()
	// Content builds custom content in place of the label, as composing
	// BreadcrumbItem children (a dropdown trigger, say).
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

// Breadcrumb draws the trail. The last step is the page, drawn as text even
// when its Link is set, as shadcn's breadcrumb page.
func Breadcrumb(p Props) ui.Element {
	c := ui.Current()
	items := p.Items
	sep := p.Separator
	if sep == nil {
		sep = chevronRight
		if direction.RTL() {
			sep = chevronLeft
		}
	}
	fg := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	muted := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })

	root := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Wrap(true), s.FontSize(14)).Role(ui.RoleNavigation)
	root.Label("Breadcrumb")
	root.Children(func() {
		for i, it := range items {
			it := it
			last := i == len(items)-1
			if i > 0 {
				ui.Icon(sep).Style(s.FontSize(14), s.TextColor(muted))
			}
			if it.Content != nil {
				it.Content()
				continue
			}
			if it.Ellipsis {
				// A 20 box with the 16 dots, as shadcn's BreadcrumbEllipsis.
				ui.Box().Style(s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Icon(dots).Style(s.FontSize(16), s.TextColor(muted))
				})
				continue
			}
			if !it.Link || last {
				ui.Text(it.Label).Style(s.SingleLine(true), s.FontSize(14), s.TextColor(fg))
				continue
			}
			link := ui.ButtonBase().Style(
				s.Padding(0), s.Height(20), s.Cursor(s.CursorPointer), s.Background(s.Transparent),
				s.TextColor(muted),
				s.Hover(s.TextColor(fg)),
			).FocusRing(false)
			link.Children(func() {
				ui.Text(it.Label).Style(s.SingleLine(true), s.FontSize(14))
			})
			link.OnClick(func() {
				if it.OnClick != nil {
					it.OnClick()
				}
				if it.Href != "" {
					c.OpenURL(it.Href)
				}
			})
		}
	})
	return root
}
