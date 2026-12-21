// Package empty is the shadcn/ui Empty for MyGo: a centered empty state
// with optional media and actions.
package empty

import (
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
func Empty(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Center().Gap(16).Padding(24).Radius(tk.Radius + 2).
		BorderWidth(1).BorderStyle(ui.BorderDashed).BorderColor(tk.Border).
		Shrink(0)
	e.Children(func() {
		ui.Column(c).Center().Gap(8).Children(func() {
			if p.Icon != nil {
				ui.Icon(c, p.Icon).FontSize(32).TextColor(tk.MutedForeground)
			}
			if p.Title != "" {
				ui.Text(c, p.Title).FontSize(18).FontWeight(500).TextColor(tk.Foreground)
			}
			if p.Description != "" {
				ui.Text(c, p.Description).FontSize(14).TextColor(tk.MutedForeground)
			}
		})
		if content != nil {
			ui.Row(c).Gap(8).Center().Children(content)
		}
	})
	return e
}

// Root centers an empty state's header and content without adding a border.
// The returned element can be styled with ordinary MyGo modifiers.
func Root(c *ui.Context, children func()) ui.Element {
	return ui.Column(c).FillWidth().Center().Gap(16).Padding(24).
		Radius(theme.TokensOf(c).Radius+4).Children(children)
}

// Header stacks the optional media, title and description.
func Header(c *ui.Context, children func()) ui.Element {
	return ui.Column(c).FillWidth().MaxWidth(384).Center().Gap(8).Children(children)
}

type MediaVariant uint8

const (
	MediaDefault MediaVariant = iota
	MediaIcon
)

// Media draws an unstyled media slot or a muted 32-DIP tile for an icon.
func Media(c *ui.Context, variant MediaVariant, children func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Box(c).Center().Shrink(0).Margin(0, 0, 8, 0)
	if variant == MediaIcon {
		e.Size(32, 32).Radius(tk.Radius).Background(tk.Muted).
			FontSize(16).TextColor(tk.Foreground)
	}
	return e.Children(children)
}

// Title draws the empty state's heading.
func Title(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).FontWeight(500).TextAlign(ui.Center).
		TextColor(theme.TokensOf(c).Foreground)
}

// Description draws centered explanatory text.
func Description(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(14).LineHeight(1.625).TextAlign(ui.Center).
		TextColor(theme.TokensOf(c).MutedForeground)
}

// Content stacks actions, inputs or links below the header.
func Content(c *ui.Context, children func()) ui.Element {
	return ui.Column(c).FillWidth().MaxWidth(384).Center().Gap(10).Children(children)
}
