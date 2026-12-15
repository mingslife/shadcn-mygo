// Package item is the shadcn/ui Item for MyGo: a row or column pairing a media
// element with a title, a description and a list of actions, in a plain,
// outlined or muted box.
package item

import (
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Variant picks the box.
type Variant int

const (
	// Default has no border or fill, for items in a card that draws its own.
	Default Variant = iota
	// Outline draws the border.
	Outline
	// Muted fills with a tenth of the muted color.
	Muted
)

// Group is the layout: a row, as a search result with its actions on the
// right, or a column, as a card's header above its body.
type Group int

const (
	Row Group = iota
	Column
)

// Size sets the padding, from the roomy default to the tight XS.
type Size int

const (
	SizeDefault Size = iota
	SizeSM
	SizeXS
)

type Props struct {
	// Variant picks the box; Default by default.
	Variant Variant
	// Group lays the parts out in a row or a column; Row by default.
	Group Group
	// Size sets the padding; SizeDefault by default.
	Size Size
	// Title names the item for assistive technology.
	Title string
}

// Item draws the box; build Media, Content and Actions inside content.
func Item(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Column(c).Shrink(0).Radius(tk.Radius).FontSize(14)
	var gap, padX, padY float32 = 10, 12, 10
	switch p.Size {
	case SizeXS:
		gap, padX, padY = 8, 10, 8
	}
	e.Gap(gap).Padding(padY, padX).Border(1, ui.Transparent)
	if p.Group == Row {
		e = ui.Row(c).AlignItems(ui.Center).Shrink(0).Radius(tk.Radius).
			FontSize(14).Gap(gap).Padding(padY, padX)
	}
	switch p.Variant {
	case Outline:
		e.Border(1, tk.Border)
	case Muted:
		e.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))
	}
	if p.Title != "" {
		e.Label(p.Title)
	}
	e.Children(content)
	return e
}

// Media draws a leading element — an icon in a box, or a picture — centered in
// a row and at the top of a column.
func Media(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Shrink(0)
	e.Children(content)
	return e
}

// Content draws the text: a Title, a Description, or a row of both with a
// Group.
func Content(c *ui.Context, content func()) ui.Element {
	e := ui.Column(c).Gap(2).Grow(1).Shrink(0)
	e.Children(content)
	return e
}

// Title draws the item's heading, medium weight in the foreground color.
func Title(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).FillWidth()
	e.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(14).FontWeight(500).
			TextColor(tk.Foreground)
	})
	return e
}

// Description draws the muted line below the title.
func Description(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	e := ui.Row(c).FillWidth()
	e.Children(func() {
		ui.Text(c, text).SingleLine().FontSize(14).TextColor(tk.MutedForeground)
	})
	return e
}

// Actions draws the trailing buttons, at the row's end or under the text in a
// column.
func Actions(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Gap(4).Shrink(0)
	e.Children(content)
	return e
}

// Header draws a column item's header: media and text on a row.
func Header(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).AlignItems(ui.Center).Gap(10).FillWidth().Shrink(0)
	e.Children(content)
	return e
}

// Footer draws a column item's footer: actions or meta on a row.
func Footer(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Gap(4).FillWidth().Shrink(0)
	e.Children(content)
	return e
}

// Separator draws the hairline between a column item's parts.
func Separator(c *ui.Context) ui.Element {
	return ui.Box(c).Height(1).FillWidth().Background(theme.TokensOf(c).Border)
}
