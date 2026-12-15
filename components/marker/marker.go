// Package marker is the shadcn/ui Marker for MyGo: a small muted annotation
// row — an icon and a note — plain, between hairlines, or over a rule.
package marker

import (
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
func Marker(c *ui.Context, v Variant, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).MinHeight(16).FillWidth()
	switch v {
	case Separator:
		e.Children(func() {
			rule(c)
			ui.Row(c).AlignItems(ui.Center).Gap(8).Shrink(0).Children(content)
			rule(c)
		})
		return e
	case Border:
		e.PaddingBottom(8).BorderWidth(0, 0, 1, 0).BorderColor(tk.Border)
	}
	e.Children(content)
	return e
}

func rule(c *ui.Context) {
	ui.Box(c).Height(1).Grow(1).MinWidth(0).MarginX(4).
		Background(theme.TokensOf(c).Border)
}

// Icon draws the leading glyph at 16, in the muted color.
func Icon(c *ui.Context, svg *ui.SVG) ui.Element {
	return ui.Icon(c, svg).FontSize(16).TextColor(theme.TokensOf(c).MutedForeground).Shrink(0)
}

// Content draws the note: muted, 14, wrapping as the row narrows.
func Content(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).TextColor(theme.TokensOf(c).MutedForeground)
}
