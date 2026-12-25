// Package typography is the shadcn/ui Typography styles for MyGo: heading
// and text presets matching the docs' type scale. Each function draws a
// ui.Text with the preset applied; chain further styles on the result.
package typography

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// H1 is text-4xl font-extrabold tracking-tight.
func H1(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(36), s.FontWeight(800), s.LetterSpacing(-0.9), s.TextColor(tk.Foreground))
}

// H2 is text-3xl font-semibold tracking-tight.
func H2(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(30), s.FontWeight(600), s.LetterSpacing(-0.75), s.TextColor(tk.Foreground))
}

// H3 is text-2xl font-semibold tracking-tight.
func H3(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(24), s.FontWeight(600), s.LetterSpacing(-0.6), s.TextColor(tk.Foreground))
}

// H4 is text-xl font-semibold tracking-tight.
func H4(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(20), s.FontWeight(600), s.LetterSpacing(-0.5), s.TextColor(tk.Foreground))
}

// H5 is text-lg font-semibold tracking-tight.
func H5(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(18), s.FontWeight(600), s.LetterSpacing(-0.45), s.TextColor(tk.Foreground))
}

// H6 is text-base font-semibold tracking-tight.
func H6(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(16), s.FontWeight(600), s.LetterSpacing(-0.4), s.TextColor(tk.Foreground))
}

// P is text-base leading-7.
func P(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(16), s.FixedLineHeight(28), s.TextColor(tk.Foreground))
}

// Lead is text-xl text-muted-foreground.
func Lead(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(20), s.TextColor(tk.MutedForeground))
}

// Large is text-lg font-semibold.
func Large(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(18), s.FontWeight(600), s.TextColor(tk.Foreground))
}

// Small is text-sm font-medium leading-none.
func Small(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(14), s.TextColor(tk.Foreground))
}

// Muted is text-sm text-muted-foreground.
func Muted(text string) ui.Element {
	tk := theme.TokensOf()
	return ui.Text(text).Style(s.FontSize(14), s.TextColor(tk.MutedForeground))
}

// InlineCode is a monospace text-sm chip on a muted fill.
func InlineCode(text string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Padding(2, 6), s.Radius(tk.Radius-4), s.Background(tk.Muted), s.NoShrink(true))
	e.Children(func() {
		ui.Text(text).Style(s.Font("Menlo"), s.FontSize(13), s.FontWeight(600), s.TextColor(tk.Foreground))
	})
	return e
}

// Blockquote is a left-bordered italic paragraph.
func Blockquote(text string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Padding(2, 0, 2, 16), s.BorderColor(tk.Border), s.BorderWidth(0, 0, 0, 2))
	e.Children(func() {
		ui.Text(text).Style(s.Italic(true), s.FontSize(16), s.TextColor(tk.Foreground))
	})
	return e
}
