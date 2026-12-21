// Package marker is the shadcn/ui Marker for MyGo: a small muted annotation
// row — an icon and a note — plain, between hairlines, or over a rule.
package marker

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Variant picks the marker's look.
type Variant int

const (
	// Default is the plain row.
	Default Variant = iota
	// Separator centers the content between two hairlines.
	Separator
	// Border sits the row over a bottom rule.
	Border
)

// Marker draws the annotation row; build Icon and Content inside content.
func Marker(v Variant, content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinHeight(16), s.Width(s.Fill))
	switch v {
	case Separator:
		e.Children(func() {
			rule()
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(content)
			rule()
		})
		return e
	case Border:
		e.Style(s.Padding(0, 0, 8, 0), s.BorderWidth(0, 0, 1, 0), s.BorderColor(tk.Border))
	}
	e.Children(content)
	return e
}

func rule() {
	ui.Box().Style(s.Height(1), s.Grow(1), s.MinWidth(0), s.Margin(0, 4, 0, 4), s.Background(theme.TokensOf().Border))
}

// Icon draws the leading glyph at 16, in the muted color.
func Icon(svg *ui.SVG) ui.Element {
	return ui.Icon(svg).Style(s.FontSize(16), s.TextColor(theme.TokensOf().MutedForeground), s.NoShrink(true))
}

// Content draws the note: muted, 14, wrapping as the row narrows.
func Content(text string) ui.Element {
	return ui.Text(text).Style(s.FontSize(14), s.TextColor(theme.TokensOf().MutedForeground))
}
