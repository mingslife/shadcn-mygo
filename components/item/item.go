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

// itemBuild tracks one item being built: how many descriptions it has so far
// and the pending styles for media that must adapt once a description shows
// up after it, as group-has-data-[slot=item-description].
type itemBuild struct {
	descriptions int
	after        []func()
}

var builds []*itemBuild

func sizeOf() Size {
	if n := len(sizes); n > 0 {
		return sizes[n-1]
	}
	return SizeDefault
}

func hasDescription() bool {
	return len(builds) > 0 && builds[len(builds)-1].descriptions > 0
}

// afterBuild queues f to run when the item finishes building, for a media
// built before it knew whether a description follows.
func afterBuild(f func()) {
	if n := len(builds); n > 0 {
		builds[n-1].after = append(builds[n-1].after, f)
	}
}

// Item draws the box; build Media, Content and Actions inside content.
func Item(p Props, content func()) ui.Element {
	c := ui.Current()
	tk := theme.TokensOf()
	var gap, padX, padY float32 = 10, 12, 10
	switch p.Size {
	case SizeXS:
		gap, padX, padY = 8, 10, 8
	}
	var e ui.Element
	if p.Group == Row {
		e = ui.Row().Style(s.Align(s.Center), s.NoShrink(true), s.Radius(tk.Radius), s.FontSize(14), s.Gap(gap), s.Padding(padY, padX))
	} else {
		e = ui.Column().Style(s.NoShrink(true), s.Radius(tk.Radius), s.FontSize(14), s.Gap(gap), s.Padding(padY, padX))
	}
	attrs := []s.Attr{s.BorderWidth(1), s.BorderColor(s.Transparent)}
	switch p.Variant {
	case Outline:
		attrs = append(attrs, s.BorderColor(tk.Border))
	case Muted:
		attrs = append(attrs, s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5))))
	}
	if p.Href != "" {
		attrs = append(attrs,
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(theme.Over(tk.Background, tk.Muted.Alpha(0.5)))),
		)
		e.OnClick(func() {
			c.OpenURL(p.Href)
		})
	}
	if p.Title != "" {
		e.Label(p.Title)
	}
	e.Style(attrs...)
	b := &itemBuild{}
	builds = append(builds, b)
	sizes = append(sizes, p.Size)
	e.Children(content)
	// Media built before the description applies its top alignment now, once
	// the description count is known.
	if b.descriptions > 0 {
		for _, f := range b.after {
			f()
		}
	}
	sizes = sizes[:len(sizes)-1]
	builds = builds[:len(builds)-1]
	return e
}

// Group stacks related items with the group gap: 16, tightening to 10 around
// small items and 8 around extra small ones, as cn-item-group's has selector.
func Group(p Size, content func()) ui.Element {
	gap := float32(16)
	switch p {
	case SizeSM:
		gap = 10
	case SizeXS:
		gap = 8
	}
	e := ui.Column().Style(s.Gap(gap), s.NoShrink(true))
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
func Media(content func()) ui.Element {
	return MediaWith(MediaProps{}, content)
}

// MediaWith is Media with a variant: an icon frame or a clipped image square.
func MediaWith(p MediaProps, content func()) ui.Element {
	if p.Variant == MediaImage {
		box := float32(40)
		switch sizeOf() {
		case SizeSM:
			box = 32
		case SizeXS:
			box = 24
		}
		e := ui.Row().Style(s.Width(box), s.Height(box), s.Radius(4), s.Overflow(s.Clip), s.NoShrink(true))
		if hasDescription() {
			e.Style(s.AlignSelf(s.Start))
		} else {
			afterBuild(func() {
				if hasDescription() {
					e.Style(s.AlignSelf(s.Start))
				}
			})
		}
		e.Children(content)
		return e
	}
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.NoShrink(true))
	if hasDescription() {
		// Beside a description the media sits at the top, nudged down 2 to
		// meet the title's line, as self-start + translate-y-0.5.
		e.Style(s.AlignSelf(s.Start), s.MarginTop(2))
	} else {
		afterBuild(func() {
			if hasDescription() {
				e.Style(s.AlignSelf(s.Start), s.MarginTop(2))
			}
		})
	}
	e.Children(content)
	return e
}

// Content draws the text: a Title, a Description, or a row of both.
func Content(content func()) ui.Element {
	gap := float32(4)
	if sizeOf() == SizeXS {
		gap = 0
	}
	e := ui.Column().Style(s.Gap(gap), s.Grow(1), s.NoShrink(true))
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

// Description draws the muted text below the title, wrapping to at most two
// lines, as line-clamp-2; extra small items drop it to 12px.
func Description(text string) ui.Element {
	tk := theme.TokensOf()
	fs := float32(14)
	if sizeOf() == SizeXS {
		fs = 12
	}
	if n := len(builds); n > 0 {
		builds[n-1].descriptions++
	}
	e := ui.Row().Style(s.Width(s.Fill))
	e.Children(func() {
		ui.Text(text).Style(s.MaxLines(2), s.FontSize(fs), s.TextColor(tk.MutedForeground))
	})
	return e
}

// Actions draws the trailing buttons, at the row's end or under the text in a
// column.
func Actions(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.NoShrink(true))
	e.Children(content)
	return e
}

// Header draws a column item's header: media and text on a row, or a picture
// above them.
func Header(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill), s.NoShrink(true))
	e.Children(content)
	return e
}

// Footer draws a column item's footer: actions or meta on a row.
func Footer(content func()) ui.Element {
	e := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Width(s.Fill), s.NoShrink(true))
	e.Children(content)
	return e
}

// Separator draws the hairline between items or parts, with breathing room
// above and below, as my-2.
func Separator() ui.Element {
	return ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Margin(8, 0, 8, 0), s.Background(theme.TokensOf().Border))
}
