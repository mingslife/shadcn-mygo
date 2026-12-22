// Package marker is the shadcn/ui Marker for MyGo: an inline conversation
// annotation — a status, a system note, a bordered row, or a labeled
// separator — composed of an icon and content.
package marker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/shimmer"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Variant picks the marker's look.
type Variant int

const (
	// Default is the inline row.
	Default Variant = iota
	// Separator centers the content between two hairlines.
	Separator
	// Border sits the row over a bottom rule.
	Border
)

// Props configures the marker.
type Props struct {
	// Variant picks the layout; Default by default.
	Variant Variant
	// Status announces the marker as a live region, as role="status", for
	// streaming or in-progress updates.
	Status bool
	// Href renders the marker as a link: underlined text, the foreground
	// color on hover, and the url opened on click, as render={<a href/>}.
	Href string
	// Button renders the marker as a button: focusable, the foreground
	// color on hover, reporting Clicked, as render={<button/>}.
	Button bool
	// Column stacks the icon above the content, as flex-col.
	Column bool
	// Label names an icon-only marker for assistive technology, as aria-label.
	Label string
}

// Marker draws the annotation row; build Icon and Content inside content.
func Marker(c *ui.Context, v Variant, content func()) ui.Element {
	return With(c, Props{Variant: v}, content)
}

// With is Marker with Props.
func With(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	interactive := p.Href != "" || p.Button
	var e ui.Element
	if p.Column {
		// flex-col keeps the root's items-center: the icon and the text
		// center on each other, not on the row's leading edge.
		e = ui.Column(c).AlignItems(ui.Center).Gap(8).MinHeight(16).FillWidth()
	} else {
		e = ui.Row(c).AlignItems(ui.Center).Gap(8).MinHeight(16).FillWidth()
	}
	if interactive {
		e.Cursor(ui.CursorPointer).Focusable()
	}
	if p.Status {
		e.Role(ui.RoleStatus)
	}
	if p.Label != "" {
		e.Label(p.Label)
	}
	if p.Href != "" && e.Clicked() {
		c.OpenURL(p.Href)
	}
	hover := interactive && e.Hovered()
	markers = append(markers, markerState{variant: p.Variant, hover: hover, link: p.Href != ""})
	switch p.Variant {
	case Separator:
		e.Children(func() {
			rule(c)
			var inner ui.Element
			if p.Column {
				inner = ui.Column(c).AlignItems(ui.Center).Gap(8).Shrink(0)
			} else {
				inner = ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0)
			}
			inner.Children(content)
			rule(c)
		})
	case Border:
		e.PaddingBottom(8).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
		e.Children(content)
	default:
		e.Children(content)
	}
	markers = markers[:len(markers)-1]
	return e
}

// markerState carries the open marker's variant and hover so Content can
// follow it, as the web's group-data selectors.
type markerState struct {
	variant Variant
	hover   bool
	link    bool
}

var markers []markerState

func current() markerState {
	if n := len(markers); n > 0 {
		return markers[n-1]
	}
	return markerState{}
}

func rule(c *ui.Context) {
	ui.Box(c).Height(1).Grow(1).MinWidth(0).MarginX(4).
		Background(theme.TokensOf(c).Border)
}

// Icon draws the leading glyph at 16 in the muted color, hidden from
// assistive technology, as the decorative MarkerIcon. A link or button
// marker brightens it with the text on hover, as currentColor does.
func Icon(c *ui.Context, svg *ui.SVG) ui.Element {
	tk := theme.TokensOf(c)
	fg := tk.MutedForeground
	if current().hover {
		fg = tk.Foreground
	}
	e := ui.Icon(c, svg).FontSize(16).TextColor(fg).Shrink(0)
	e.AccessHidden(true)
	return e
}

// Content draws the note: muted, 14, wrapping as the row narrows; a link or
// button marker takes the foreground color on hover.
func Content(c *ui.Context, text string) ui.Element {
	return ContentWith(c, text, ContentProps{})
}

// ContentProps configures ContentWith.
type ContentProps struct {
	// Shimmer sweeps a highlight band across the text, as the shimmer
	// utility on MarkerContent for streaming status.
	Shimmer bool
}

// ContentWith is Content with Props.
func ContentWith(c *ui.Context, text string, p ContentProps) ui.Element {
	tk := theme.TokensOf(c)
	st := current()
	if p.Shimmer {
		shimmer.Text(c, tk, func() ui.Element {
			return ui.Text(c, text).SingleLine().FontSize(14)
		})
		return ui.Element{}
	}
	fg := tk.MutedForeground
	if st.hover {
		fg = tk.Foreground
	}
	e := ui.Text(c, text).FontSize(14).TextColor(fg)
	if st.link {
		e.Underline().UnderlineOffset(3)
	}
	if st.variant == Separator {
		e.Shrink(0)
	}
	return e
}
