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
	// color on hover, as render={<button/>}.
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
	interactive := p.Href != "" || p.Button
	attrs := []s.Attr{s.Align(s.Center), s.Gap(8), s.MinHeight(16), s.Width(s.Fill)}
	if interactive {
		attrs = append(attrs, s.Cursor(s.CursorPointer))
	}
	if p.Variant == Border {
		attrs = append(attrs,
			s.Padding(0, 0, 8, 0),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		)
	}
	var e ui.Element
	if p.Column {
		e = ui.Column().Style(attrs...)
	} else {
		e = ui.Row().Style(attrs...)
	}
	hoverSig := ui.NewSignal(false)
	if interactive {
		e.Focusable()
		e.OnHover(func(in bool) { hoverSig.Set(in) })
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
	markers = append(markers, markerState{variant: p.Variant, hover: hoverSig, interactive: interactive, link: p.Href != ""})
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
	default:
		e.Children(content)
	}
	markers = markers[:len(markers)-1]
	return e
}

// markerState carries the open marker's variant and hover so Content can
// follow it, as the web's group-data selectors.
type markerState struct {
	variant     Variant
	hover       *ui.Signal[bool]
	interactive bool
	link        bool
}

var markers []markerState

func current() markerState {
	if n := len(markers); n > 0 {
		return markers[n-1]
	}
	return markerState{}
}

func rule() {
	ui.Box().Style(
		s.Height(1),
		s.Grow(1),
		s.MinWidth(0),
		s.Margin(0, 4, 0, 4),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
	)
}

// Icon draws the leading glyph at 16 in the muted color, hidden from
// assistive technology, as the decorative MarkerIcon. A link or button
// marker brightens it with the text on hover, as currentColor does.
func Icon(svg *ui.SVG) ui.Element {
	st := current()
	attrs := []s.Attr{s.FontSize(16), s.NoShrink(true)}
	if st.interactive && st.hover != nil {
		attrs = append(attrs, s.TextColor(func() s.Color {
			if st.hover.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
			}
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
		}))
	} else {
		attrs = append(attrs, s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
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
		shimmer.Text(tk, func() ui.Element {
			return ui.Text(text).Style(s.SingleLine(true), s.FontSize(14))
		})
		return ui.Element{}
	}
	attrs := []s.Attr{s.FontSize(14)}
	if st.interactive && st.hover != nil {
		attrs = append(attrs, s.TextColor(func() s.Color {
			if st.hover.Get() {
				return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
			}
			return theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
		}))
	} else {
		attrs = append(attrs, s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
	}
	if st.link {
		attrs = append(attrs, s.Underline(true), s.UnderlineOffset(3))
	}
	if st.variant == Separator {
		attrs = append(attrs, s.NoShrink(true))
	}
	return ui.Text(text).Style(attrs...)
}
