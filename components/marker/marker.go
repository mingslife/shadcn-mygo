// Package marker is the shadcn/ui Marker for MyGo: an inline conversation
// annotation — a status, a system note, a bordered row, or a labeled
// separator — composed of an icon and content.
package marker

import (
	s "github.com/egoist/mygo/style"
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
func Marker(v Variant, content func()) ui.Element {
	return With(Props{Variant: v}, content)
}

// With is Marker with Props.
func With(p Props, content func()) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	interactive := p.Href != "" || p.Button
	var e ui.Element
	if p.Column {
		// flex-col keeps the root's items-center: the icon and the text
		// center on each other, not on the row's leading edge.
		e = ui.Column().Style(s.Align(s.Center), s.Gap(8), s.MinHeight(16), s.Width(s.Fill))
	} else {
		e = ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinHeight(16), s.Width(s.Fill))
	}
	if interactive {
		// Group styles let the icon and the text brighten while the marker is
		// hovered, as currentColor does.
		e.Group().Style(s.Cursor(s.CursorPointer)).Focusable()
		if p.Href != "" {
			e.Role(ui.RoleLink)
		} else {
			e.Role(ui.RoleButton)
		}
	}
	if p.Status {
		e.Role(ui.RoleStatus)
	}
	if p.Label != "" {
		e.Label(p.Label)
	}
	if p.Href != "" {
		e.OnClick(func() {
			c.OpenURL(p.Href)
		})
	}
	markers = append(markers, markerState{variant: p.Variant, link: p.Href != "", interactive: interactive})
	switch p.Variant {
	case Separator:
		e.Children(func() {
			rule()
			var inner ui.Element
			if p.Column {
				inner = ui.Column().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true))
			} else {
				inner = ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true))
			}
			inner.Children(content)
			rule()
		})
	case Border:
		e.Style(s.Padding(0, 0, 8, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
		e.Children(content)
	default:
		e.Children(content)
	}
	markers = markers[:len(markers)-1]
	return e
}

// markerState carries the open marker's variant and link so Content can
// adapt, as the web's group-data selectors.
type markerState struct {
	variant     Variant
	link        bool
	interactive bool
}

var markers []markerState

func current() markerState {
	if n := len(markers); n > 0 {
		return markers[n-1]
	}
	return markerState{}
}

func rule() {
	ui.Box().Style(s.Height(1), s.Grow(1), s.MinWidth(0), s.Margin(0, 4, 0, 4), s.Background(theme.TokensOf().Border))
}

// Icon draws the leading glyph at 16 in the muted color, hidden from
// assistive technology, as the decorative MarkerIcon. A link or button
// marker brightens it with the text on hover, as currentColor does.
func Icon(svg *ui.SVG) ui.Element {
	tk := theme.TokensOf()
	attrs := []s.Attr{s.FontSize(16), s.TextColor(tk.MutedForeground), s.NoShrink(true)}
	if current().interactive {
		attrs = append(attrs, s.GroupHover(s.TextColor(tk.Foreground)))
	}
	e := ui.Icon(svg).Style(attrs...)
	e.AccessHidden(true)
	return e
}

// Content draws the note: muted, 14, wrapping as the row narrows; a link or
// button marker takes the foreground color on hover.
func Content(text string) ui.Element {
	return ContentWith(text, ContentProps{})
}

// ContentProps configures ContentWith.
type ContentProps struct {
	// Shimmer sweeps a highlight band across the text, as the shimmer
	// utility on MarkerContent for streaming status.
	Shimmer bool
}

// ContentWith is Content with Props.
func ContentWith(text string, p ContentProps) ui.Element {
	tk := theme.TokensOf()
	st := current()
	if p.Shimmer {
		return shimmer.Text(tk, func() ui.Element {
			return ui.Text(text).Style(s.SingleLine(true), s.FontSize(14), s.GroupHover(s.TextColor(tk.Foreground)))
		})
	}
	attrs := []s.Attr{s.FontSize(14), s.TextColor(tk.MutedForeground)}
	if st.interactive {
		attrs = append(attrs, s.GroupHover(s.TextColor(tk.Foreground)))
	}
	if st.link {
		attrs = append(attrs, s.Underline(true), s.UnderlineOffset(3))
	}
	if st.variant == Separator {
		attrs = append(attrs, s.Shrink(0))
	}
	return ui.Text(text).Style(attrs...)
}
