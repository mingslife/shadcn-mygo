// Package sidebar is the shadcn/ui Sidebar for MyGo: a column at the window's
// edge holding grouped menu buttons, which folds to a rail of icons.
package sidebar

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the sidebar.
type Props struct {
	// Width is the open sidebar's width; 0 uses 240.
	Width float32
	// Collapsed folds it to a rail of icons, the caller's flag: the chevron in
	// the header folds it, and so may the app's own controls.
	Collapsed *bool
	// Collapsible is "icon" (the default), "offcanvas", or "none".
	Collapsible string
	// Side selects the border edge. The caller places the sidebar in its layout.
	Side string
}

// railWidth is what the folded sidebar keeps, as shadcn's icon width.
const railWidth = 48

// Sidebar draws the column; build Header, Content and Footer inside content.
// With no Collapsed set it stays open.
func Sidebar(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	w := p.Width
	if w == 0 {
		w = 240
	}
	collapsed := p.Collapsible != "none" && p.Collapsed != nil && *p.Collapsed
	width := w
	if collapsed {
		width = railWidth
		if p.Collapsible == "offcanvas" {
			width = 0
		}
	}
	// The column sits on its own surface, off the content's background.
	e := ui.Column(c).FillHeight().Shrink(0).Gap(0).
		Background(tk.Sidebar).BorderColor(tk.Border).Clip()
	if p.Side == "right" {
		e.BorderWidth(0, 0, 0, 1)
	} else {
		e.BorderWidth(0, 1, 0, 0)
	}
	// The layout width itself animates (200 ms ease-linear, as shadcn's
	// fold), so the content beside it grows at exactly the sidebar's pace;
	// a paint-only width transition would leave the two out of step.
	e.Width(e.AnimateTo("fold", width, ui.Animation{
		Duration: 200 * time.Millisecond,
		Ease:     ui.Linear,
	}))
	e.Children(content)
	return e
}

// Header draws the top block, where the app's name and the fold control sit.
func Header(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).Padding(8).Shrink(0)
	e.Children(content)
	return e
}

// HeaderBar is the header row shadcn puts at the top: the app's title, which
// goes when the sidebar folds, the fold control at its end, and content, as a
// dropdown menu's trigger, between them. Folded, only the control shows.
func HeaderBar(c *ui.Context, p Props, title string, content func()) (ui.Element, bool) {
	collapsed := p.Collapsible != "none" && p.Collapsed != nil && *p.Collapsed
	row := ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth()
	var folded bool
	row.Children(func() {
		if !collapsed {
			ui.Text(c, title).SingleLine().Grow(1).FontSize(14).FontWeight(600).
				TextColor(theme.TokensOf(c).Foreground)
			if content != nil {
				content()
			}
			_, folded = Fold(c, p)
			return
		}
		// Folded, the control is all the rail holds: center it.
		row.Justify(ui.Center)
		_, folded = Fold(c, p)
	})
	return row, folded
}

// Content draws the scrollable middle between the header and footer.
func Content(c *ui.Context, content func()) ui.Element {
	e := ui.Scroll(c).Gap(0).Grow(1).Shrink(1).MinHeight(0).FillWidth()
	e.Children(content)
	return e
}

// Footer draws the bottom block, as an account button.
func Footer(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(8).Padding(8).Shrink(0)
	e.Children(content)
	return e
}

// Group draws a titled section of menu buttons; with no title it is just the
// list. Give it the sidebar's Collapsed flag to drop the title as it folds, as
// shadcn's group label goes.
func Group(c *ui.Context, title string, content func(), collapsed ...*bool) ui.Element {
	tk := theme.TokensOf(c)
	folded := len(collapsed) > 0 && collapsed[0] != nil && *collapsed[0]
	e := ui.Column(c).Gap(0).Padding(8).FillWidth().Shrink(0)
	e.Children(func() {
		if title != "" && !folded {
			row := ui.Row(c).Height(32).PaddingX(8).AlignItems(ui.Center)
			row.Children(func() {
				ui.Text(c, title).SingleLine().FontSize(12).FontWeight(500).
					TextColor(tk.MutedForeground)
			})
		}
		ui.Column(c).Gap(0).FillWidth().Children(content)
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
	Collapsed *bool
	// Expanded makes it a collapsible parent: a chevron at its end, right
	// while closed and down while open, which a click toggles. Build the Sub
	// list under it while the flag is true.
	Expanded *bool
}

// Item draws one menu button; chosen reports a click.
func Item(c *ui.Context, label string, p ItemProps) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	collapsed := p.Collapsed != nil && *p.Collapsed
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8).Radius(tk.Radius).
		FillWidth().Shrink(0).Cursor(ui.CursorPointer).Role(ui.RoleButton).Focusable().Label(label)
	if p.Expanded != nil {
		e.Expanded(*p.Expanded)
	}
	fg := tk.Foreground
	switch {
	case p.Active:
		e.Background(tk.Accent)
		fg = tk.AccentForeground
	case e.Hovered():
		e.Background(tk.Muted)
	}
	e.Children(func() {
		if p.Icon != nil {
			ui.Icon(c, p.Icon).FontSize(16).TextColor(fg)
		}
		if !collapsed {
			ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
			if p.Expanded != nil {
				angle := 90 * b2f(*p.Expanded)
				if c.Direction() == ui.RightToLeft && !*p.Expanded {
					angle = 180
				}
				ui.Icon(c, chevronRight).FontSize(16).TextColor(fg).
					Rotate(angle)
			}
		} else {
			// The folded button keeps the icon centered on the rail.
			e.Justify(ui.Center)
			if label != "" {
				e.Label(label)
			}
		}
	})
	chosen := e.Clicked()
	if chosen && p.Expanded != nil {
		*p.Expanded = !*p.Expanded
		// The chevron above was drawn with the old flag; ask for the frame
		// that turns it.
		c.Invalidate()
	}
	return e, chosen
}

// Sub draws the nested list under a collapsible item: indented behind a thin
// guide line, as shadcn's SidebarMenuSub. Build SubItems inside.
func Sub(c *ui.Context, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).MarginX(14).Padding(2, 0).PaddingStart(10).Gap(0).
		FillWidth().Shrink(0).BorderStartWidth(1).BorderColor(tk.Border)
	e.Children(content)
	return e
}

// SubItem draws a nested menu button, inside Sub's guide line.
func SubItem(c *ui.Context, label string, active bool) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Height(28).PaddingX(8).
		Radius(tk.Radius - 4).FillWidth().Shrink(0).Cursor(ui.CursorPointer).
		Role(ui.RoleButton).Focusable().Label(label)
	fg := tk.Foreground
	if active {
		e.Background(tk.Accent)
		fg = tk.AccentForeground
	} else if e.Hovered() {
		e.Background(tk.Muted)
	}
	e.Children(func() {
		ui.Text(c, label).SingleLine().Grow(1).FontSize(14).TextColor(fg)
	})
	return e, e.Clicked()
}

// Separator draws the rule between groups.
func Separator(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Box(c).Height(1).FillWidth().MarginX(8).Background(tk.Border)
}

// Fold draws the header's fold control: a chevron that turns when the sidebar
// folds, as shadcn's SidebarTrigger. It reports a click.
func Fold(c *ui.Context, p Props) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	collapsed := p.Collapsible != "none" && p.Collapsed != nil && *p.Collapsed
	e := ui.Row(c).Size(28, 28).Center().Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Role(ui.RoleButton).Focusable().Shrink(0).Label("Toggle sidebar")
	if e.Hovered() {
		e.Background(tk.Muted)
	}
	e.Children(func() {
		angle := 180 * b2f(collapsed)
		if c.Direction() == ui.RightToLeft {
			angle = 180 - angle
		}
		ui.Icon(c, chevron).FontSize(16).TextColor(tk.Foreground).
			Rotate(angle)
	})
	if e.Clicked() && p.Collapsed != nil && p.Collapsible != "none" {
		*p.Collapsed = !*p.Collapsed
		c.Invalidate()
		return e, true
	}
	return e, false
}

// Trigger draws shadcn's SidebarTrigger for the content's header: a
// panel-left button that folds and unfolds the column. It reports a click.
func Trigger(c *ui.Context, p Props) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Size(28, 28).Center().Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).Role(ui.RoleButton).Focusable().Shrink(0).Label("Toggle sidebar")
	if e.Hovered() {
		e.Background(tk.Muted)
	}
	e.Children(func() {
		icon := ui.Icon(c, panelLeft).FontSize(16).TextColor(tk.Foreground)
		if c.Direction() == ui.RightToLeft {
			icon.Rotate(180)
		}
	})
	if e.Clicked() && p.Collapsed != nil && p.Collapsible != "none" {
		*p.Collapsed = !*p.Collapsed
		c.Invalidate()
		return e, true
	}
	return e, false
}

// Shortcut handles Cmd+B (macOS) or Ctrl+B (other platforms). Call it once
// per sidebar layout, not once per control.
func Shortcut(c *ui.Context, p Props) bool {
	if p.Collapsed == nil || p.Collapsible == "none" {
		return false
	}
	if (c.Shortcut(ui.Cmd, ui.KeyB) || c.Shortcut(ui.Ctrl, ui.KeyB)) && !c.ShortcutRepeated() {
		*p.Collapsed = !*p.Collapsed
		c.Invalidate()
		return true
	}
	return false
}

var (
	chevron      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>`))
	chevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
	panelLeft    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/></svg>`))
)

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
