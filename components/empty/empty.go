// Package empty is the shadcn/ui Empty for MyGo: a centered empty state
// with optional media and actions.
package empty

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	// Icon draws a muted 32px glyph above the title.
	Icon *ui.SVG
	// Title names the empty state; empty skips it.
	Title string
	// Description explains what to do next.
	Description string
}

// Empty draws the empty state, with an optional action row in content.
func Empty(p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(16),
		s.Padding(24),
		s.Radius(tk.Radius+2),
		s.BorderWidth(1),
		s.BorderStyle(s.Dashed),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.NoShrink(true),
	)
	e.Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(func() {
			if p.Icon != nil {
				ui.Icon(p.Icon).Style(
					s.FontSize(32),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
			if p.Title != "" {
				ui.Text(p.Title).Style(
					s.FontSize(18),
					s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
				)
			}
			if p.Description != "" {
				ui.Text(p.Description).Style(
					s.FontSize(14),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				)
			}
		})
		if content != nil {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Justify(s.Center)).Children(content)
		}
	})
	return e
}

// Root centers an empty state's header and content without adding a border.
// The returned element can be styled with ordinary MyGo modifiers.
func Root(children func()) ui.Element {
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Gap(16),
		s.Padding(24),
		s.Radius(theme.TokensOf().Radius+4),
	).Children(children)
}

// Header stacks the optional media, title and description.
func Header(children func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(384), s.Align(s.Center), s.Justify(s.Center), s.Gap(8)).Children(children)
}

type MediaVariant uint8

const (
	MediaDefault MediaVariant = iota
	MediaIcon
)

// Media draws an unstyled media slot or a muted 32-DIP tile for an icon.
func Media(variant MediaVariant, children func()) ui.Element {
	tk := theme.TokensOf()
	attrs := []s.Attr{s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Margin(0, 0, 8, 0)}
	if variant == MediaIcon {
		attrs = append(attrs,
			s.Width(32),
			s.Height(32),
			s.Radius(tk.Radius),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
			s.FontSize(16),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
		)
	}
	return ui.Box().Style(attrs...).Children(children)
}

// Title draws the empty state's heading.
func Title(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(14),
		s.FontWeight(500),
		s.TextAlign(s.Center),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
	)
}

// Description draws centered explanatory text.
func Description(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(14),
		s.LineHeight(1.625),
		s.TextAlign(s.Center),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
	)
}

// Content stacks actions, inputs or links below the header.
func Content(children func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MaxWidth(384), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(children)
}
