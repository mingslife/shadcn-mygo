// Package item is the shadcn/ui Item for MyGo: a row or column pairing a media
// element with a title, a description and a list of actions, in a plain,
// outlined or muted box.
package item

import (
	s "github.com/egoist/mygo/style"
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
func Item(p Props, content func()) ui.Element {
	tk := theme.TokensOf()
	var gap, padX, padY float32 = 10, 12, 10
	switch p.Size {
	case SizeXS:
		gap, padX, padY = 8, 10, 8
	}
	attrs := []s.Attr{
		s.NoShrink(true),
		s.Radius(tk.Radius),
		s.FontSize(14),
		s.Gap(gap),
		s.Padding(padY, padX),
		s.BorderWidth(1),
		s.BorderColor(s.Transparent),
	}
	switch p.Variant {
	case Outline:
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(tk.Border))
	case Muted:
		attrs = append(attrs, s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))))
	}
	var e ui.Element
	if p.Group == Row {
		attrs = append([]s.Attr{s.Align(s.Center)}, attrs...)
		e = ui.Row().Style(attrs...)
	} else {
		e = ui.Column().Style(attrs...)
	}
	if p.Title != "" {
		e.Label(p.Title)
	}
	e.Children(content)
	return e
}

// Media draws a leading element — an icon in a box, or a picture — centered in
// a row and at the top of a column.
func Media(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
	e.Children(content)
	return e
}

// Content draws the text: a Title, a Description, or a row of both with a
// Group.
func Content(content func()) ui.Element {
	e := ui.Column().Style(s.Gap(2), s.Grow(1), s.NoShrink(true))
	e.Children(content)
	return e
}

// Title draws the item's heading, medium weight in the foreground color.
func Title(text string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Width(s.Fill))
	e.Children(func() {
		ui.Text(text).Style(s.SingleLine(true), s.FontSize(14), s.FontWeight(500), s.TextColor(tk.Foreground))
	})
	return e
}

// Description draws the muted line below the title.
func Description(text string) ui.Element {
	tk := theme.TokensOf()
	e := ui.Row().Style(s.Width(s.Fill))
	e.Children(func() {
		ui.Text(text).Style(s.SingleLine(true), s.FontSize(14), s.TextColor(tk.MutedForeground))
	})
	return e
}

// Actions draws the trailing buttons, at the row's end or under the text in a
// column.
func Actions(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(4), s.NoShrink(true))
	e.Children(content)
	return e
}

// Header draws a column item's header: media and text on a row.
func Header(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Width(s.Fill), s.NoShrink(true))
	e.Children(content)
	return e
}

// Footer draws a column item's footer: actions or meta on a row.
func Footer(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(4), s.Width(s.Fill), s.NoShrink(true))
	e.Children(content)
	return e
}

// Separator draws the hairline between a column item's parts.
func Separator() ui.Element {
	return ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(theme.TokensOf().Border))
}
