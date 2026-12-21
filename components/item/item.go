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

// Layout is the arrangement: a row, as a search result with its actions on
// the right, or a column, as a card's header above its body.
type Layout int

const (
	Row Layout = iota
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
	Group Layout
	// Size sets the padding; SizeDefault by default.
	Size Size
	// Title names the item for assistive technology.
	Title string
	// Href renders the item as a link: a pointer cursor, a muted wash on
	// hover and the url opened on click, as render={<a href/>}.
	Href string
}

// sizes is the build-time stack of open items' sizes: Media, Content and
// Description read the innermost one, as the web's group-data-[size] selector.
var sizes []Size

// itemState counts the item's descriptions across frames: Media builds
// before Description within a frame, so it reads the previous frame's count,
// as group-has-data-[slot=item-description]'s has selector.
type itemState struct {
	prev, count int
}

var states []*itemState

func sizeOf() Size {
	if n := len(sizes); n > 0 {
		return sizes[n-1]
	}
	return SizeDefault
}

func hasDescription() bool {
	return len(states) > 0 && states[len(states)-1].prev > 0
}

// Item draws the box; build Media, Content and Actions inside content.
func Item(c *ui.Context, p Props, content func()) ui.Element {
	tk := theme.TokensOf(c)
	var gap, padX, padY float32 = 10, 12, 10
	switch p.Size {
	case SizeXS:
		gap, padX, padY = 8, 10, 8
	}
	var e ui.Element
	if p.Group == Row {
		e = ui.Row(c).AlignItems(ui.Center).Shrink(0).Radius(tk.Radius).
			FontSize(14).Gap(gap).Padding(padY, padX)
	} else {
		e = ui.Column(c).Shrink(0).Radius(tk.Radius).FontSize(14).
			Gap(gap).Padding(padY, padX)
	}
	e.Border(1, ui.Transparent)
	bg := ui.Transparent
	switch p.Variant {
	case Outline:
		e.Border(1, tk.Border)
	case Muted:
		bg = theme.Over(tk.Background, tk.Muted.Alpha(0.5))
	}
	if p.Href != "" {
		e.Cursor(ui.CursorPointer)
		if e.Hovered() {
			bg = theme.Over(tk.Background, tk.Muted.Alpha(0.5))
		}
		if e.Clicked() {
			c.OpenURL(p.Href)
		}
	}
	if bg.A > 0 {
		e.Background(bg)
	}
	if p.Title != "" {
		e.Label(p.Title)
	}
	st := ui.Local(e, "itemState", func() itemState { return itemState{} })
	st.prev, st.count = st.count, 0
	sizes = append(sizes, p.Size)
	states = append(states, st)
	e.Children(content)
	sizes = sizes[:len(sizes)-1]
	states = states[:len(states)-1]
	if (st.prev > 0) != (st.count > 0) {
		c.Invalidate()
	}
	return e
}

// Group stacks related items with the group gap: 16, tightening to 10 around
// small items and 8 around extra small ones, as cn-item-group's has selector.
func Group(c *ui.Context, p Size, content func()) ui.Element {
	gap := float32(16)
	switch p {
	case SizeSM:
		gap = 10
	case SizeXS:
		gap = 8
	}
	e := ui.Column(c).Gap(gap).Shrink(0)
	e.Children(content)
	return e
}

// MediaVariant picks the media's frame, as ItemMedia's variant prop.
type MediaVariant int

const (
	// MediaDefault is a bare container, for avatars or custom content.
	MediaDefault MediaVariant = iota
	// MediaIcon frames a lone 16px glyph.
	MediaIcon
	// MediaImage clips a picture to a rounded square: 40, 32 for small items,
	// 24 for extra small ones.
	MediaImage
)

// MediaProps configures MediaWith.
type MediaProps struct {
	Variant MediaVariant
}

// Media draws a leading element — an avatar or custom content — centered in
// a row and at the top of a column.
func Media(c *ui.Context, content func()) ui.Element {
	return MediaWith(c, MediaProps{}, content)
}

// MediaWith is Media with a variant: an icon frame or a clipped image square.
func MediaWith(c *ui.Context, p MediaProps, content func()) ui.Element {
	if p.Variant == MediaImage {
		box := float32(40)
		switch sizeOf() {
		case SizeSM:
			box = 32
		case SizeXS:
			box = 24
		}
		e := ui.Row(c).Size(box, box).Radius(4).Clip().Shrink(0)
		if hasDescription() {
			e.AlignSelf(ui.Start)
		}
		e.Children(content)
		return e
	}
	e := ui.Row(c).Center().Gap(8).Shrink(0)
	if hasDescription() {
		// Beside a description the media sits at the top, nudged down 2 to
		// meet the title's line, as self-start + translate-y-0.5.
		e.AlignSelf(ui.Start).MarginTop(2)
	}
	e.Children(content)
	return e
}

// Content draws the text: a Title, a Description, or a row of both.
func Content(c *ui.Context, content func()) ui.Element {
	gap := float32(4)
	if sizeOf() == SizeXS {
		gap = 0
	}
	e := ui.Column(c).Gap(gap).Grow(1).Shrink(0)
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

// Description draws the muted text below the title, wrapping to at most two
// lines, as line-clamp-2; extra small items drop it to 12px.
func Description(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	fs := float32(14)
	if sizeOf() == SizeXS {
		fs = 12
	}
	if len(states) > 0 {
		states[len(states)-1].count++
	}
	e := ui.Row(c).FillWidth()
	e.Children(func() {
		ui.Text(c, text).MaxLines(2).FontSize(fs).TextColor(tk.MutedForeground)
	})
	return e
}

// Actions draws the trailing buttons, at the row's end or under the text in a
// column.
func Actions(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Gap(8).Shrink(0)
	e.Children(content)
	return e
}

// Header draws a column item's header: media and text on a row, or a picture
// above them.
func Header(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).AlignItems(ui.Center).Gap(8).FillWidth().Shrink(0)
	e.Children(content)
	return e
}

// Footer draws a column item's footer: actions or meta on a row.
func Footer(c *ui.Context, content func()) ui.Element {
	e := ui.Row(c).Center().Gap(8).FillWidth().Shrink(0)
	e.Children(content)
	return e
}

// Separator draws the hairline between items or parts, with breathing room
// above and below, as my-2.
func Separator(c *ui.Context) ui.Element {
	return ui.Box(c).Height(1).FillWidth().MarginY(8).
		Background(theme.TokensOf(c).Border)
}
