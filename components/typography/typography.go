// Package typography is the shadcn/ui Typography styles for MyGo: heading
// and text presets matching the docs' type scale. Each function draws a
// ui.Text with the preset applied; chain further styles on the result.
package typography

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// H1 is text-4xl font-extrabold tracking-tight.
func H1(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(36).FontWeight(800).LetterSpacing(-0.9).TextColor(tk.Foreground)
}

// H2 is text-3xl font-semibold tracking-tight.
func H2(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(30).FontWeight(600).LetterSpacing(-0.75).TextColor(tk.Foreground)
}

// H3 is text-2xl font-semibold tracking-tight.
func H3(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(24).FontWeight(600).LetterSpacing(-0.6).TextColor(tk.Foreground)
}

// H4 is text-xl font-semibold tracking-tight.
func H4(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(20).FontWeight(600).LetterSpacing(-0.5).TextColor(tk.Foreground)
}

// H5 is text-lg font-semibold tracking-tight.
func H5(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(18).FontWeight(600).LetterSpacing(-0.45).TextColor(tk.Foreground)
}

// H6 is text-base font-semibold tracking-tight.
func H6(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(16).FontWeight(600).LetterSpacing(-0.4).TextColor(tk.Foreground)
}

// P is text-base leading-7.
func P(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(16).FixedLineHeight(28).TextColor(tk.Foreground)
}

// Lead is text-xl text-muted-foreground.
func Lead(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(20).TextColor(tk.MutedForeground)
}

// Large is text-lg font-semibold.
func Large(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(18).FontWeight(600).TextColor(tk.Foreground)
}

// Small is text-sm font-medium leading-none.
func Small(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(14).FontWeight(500).FixedLineHeight(14).TextColor(tk.Foreground)
}

// Muted is text-sm text-muted-foreground.
func Muted(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(14).TextColor(tk.MutedForeground)
}

// InlineCode is a monospace text-sm chip on a muted fill.
func InlineCode(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Padding(2, 6).Radius(tk.Radius - 4).
		Background(tk.Muted).Shrink(0)
	e.Children(func() {
		ui.Text(c, text).Font("Menlo").FontSize(13).FontWeight(600).TextColor(tk.Foreground)
	})
	return e
}

// Blockquote is a left-bordered italic paragraph.
func Blockquote(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).Padding(2, 0, 2, 16).
		BorderWidth(0, 0, 0, 2).BorderColor(tk.Border)
	e.Children(func() {
		ui.Text(c, text).Italic().FontSize(16).TextColor(tk.Foreground)
	})
	return e
}
