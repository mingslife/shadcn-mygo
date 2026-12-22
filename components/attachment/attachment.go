// Package attachment is the shadcn/ui Attachment for MyGo: a file card
// with an icon or thumbnail, a title and a metadata line, upload states,
// actions and a full-card trigger.
package attachment

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/shimmer"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

// State is the file's progress.
type State int

const (
	// Done is a settled file.
	Done State = iota
	// Idle is an empty slot, drawn with a dashed edge.
	Idle
	// Uploading spins in the media box.
	Uploading
	// Processing spins as the file is read.
	Processing
	// Error tints the card with the destructive color.
	Error
)

// Size sets the card's scale, as shadcn's size prop.
type Size int

const (
	SizeDefault Size = iota
	SizeSM
	SizeXS
)

// Props configures the card.
type Props struct {
	Title       string
	Description string
	// Icon draws in the media box; nil shows a generic file glyph.
	Icon *ui.SVG
	// Image fills the media box, cover-cropped, as variant="image" with an
	// <img>; it takes the place of Icon. Spinner states still spin.
	Image ui.ImageSource
	State State
	Size  Size
	// Vertical stacks the media above the content, as orientation="vertical":
	// a 120 wide card whose media fills its width.
	Vertical bool
	// Removable shows the × action at all times, as the docs; clicks call OnRemove.
	Removable bool
	// OnRemove runs when the × action button is clicked.
	OnRemove func()
	// Actions builds extra action buttons beside the × (e.g. retry or copy).
	Actions func()
}

// Group lays the cards on a horizontally scrollable, snapping row with an
// edge fade, as AttachmentGroup: gap 12, hidden scrollbars, every card a
// snap start, and edge fades that reveal as the row scrolls away from an
// end. s keeps the row's scroll place across frames.
func Group(s *ui.ScrollState, content func()) ui.Element {
	e := ui.ScrollView().Style(
		style.Direction(style.Horizontal),
		style.Overflow(style.ScrollX),
		style.Padding(4, 4),
		style.Gap(12),
	).ScrollSnap(style.SnapMandatory).Scrollbars(false).TrackScroll(s)
	e.Children(content)
	if s != nil {
		ui.Effect(func() {
			x := s.X()
			maxX := s.MaxX()
			w := e.Bounds().W
			if w <= 0 {
				return
			}
			size := min(0.12*w, 40) / w
			at := func(v float32) float32 { return max(0, min(1, v)) }
			fs := at(x/96) * size
			fe := at((maxX-x)/96) * size
			black := style.RGB(0, 0, 0)
			e.Mask(ui.Mask{Image: ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: style.Transparent, At: 0},
				{Color: black, At: fs},
				{Color: black, At: 1 - fe},
				{Color: style.Transparent, At: 1},
			}}})
		})
	}
	return e
}

// Action draws one icon-only action button (24 square, fully rounded), as
// AttachmentAction. Give label for assistive technology.
func Action(icon *ui.SVG, label string, onClick ...func()) ui.Element {
	x := ui.Row().Style(
		style.Width(24),
		style.Height(24),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Radius(12),
		style.Cursor(style.CursorPointer),
		style.NoShrink(true),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return t.Muted.Alpha(0.5)
			}
			return t.Muted
		}))),
	).FocusRing(false).Label(label)
	for _, fn := range onClick {
		if fn != nil {
			x.OnClick(fn)
		}
	}
	x.Children(func() {
		ui.Icon(icon).Style(
			style.FontSize(12),
			style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
		)
	})
	return x
}

// Attachment draws the file card. The returned element's OnClick is the
// full-card trigger (AttachmentTrigger): actions sit above it and take their
// own clicks.
func Attachment(p Props) ui.Element {
	tk := theme.TokensOf()
	// Uniform padding on all sides, as nova's p-2 / p-1.5 / p-1 whenever a
	// media box is present (which it always is here).
	pad, media, radius := float32(8), float32(40), tk.Radius*1.8
	titleSize, descSize, gap := float32(14), float32(12), float32(8)
	switch p.Size {
	case SizeSM:
		pad, media = 6, 32
		titleSize = 12
	case SizeXS:
		pad, media, radius, gap = 4, 28, tk.Radius+4, 6
		titleSize = 12
	}
	border := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if p.State == Error {
			return t.Destructive.Alpha(0.3)
		}
		return t.Border
	})
	attrs := []style.Attr{
		style.Gap(gap),
		style.Padding(pad, pad),
		style.Radius(radius),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		style.NoShrink(true),
		style.Cursor(style.CursorPointer),
	}
	if p.Vertical {
		attrs = append(attrs, style.Width(120), style.MinWidth(0), style.Align(style.Start))
	} else {
		attrs = append(attrs, style.MinWidth(160), style.Align(style.Center))
	}
	if p.State != Idle {
		attrs = append(attrs,
			style.BorderWidth(1),
			style.BorderColor(border),
			style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted.Alpha(0.5) }))),
		)
	}

	var e ui.Element
	if p.Vertical {
		e = ui.Column().Style(attrs...)
	} else {
		e = ui.Row().Style(attrs...)
	}
	e.Style(style.SnapAlignX(style.Start)).Focusable().Label(p.Title)
	if p.State == Idle {
		r := radius
		idleBorder := tk.Border
		e.Draw(func(pt *ui.Painter, rect ui.Rect) {
			pt.StrokeDashed(ui.Rect{X: rect.X + 0.5, Y: rect.Y + 0.5, W: rect.W - 1, H: rect.H - 1},
				idleBorder, r, 1)
		})
	}

	e.Children(func() {
		mAttrs := []style.Attr{
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Radius(tk.Radius - 2),
			style.NoShrink(true),
		}
		if p.Vertical {
			mAttrs = append(mAttrs, style.Width(style.Fill), style.AspectRatio(1))
		} else {
			mAttrs = append(mAttrs, style.Width(media), style.Height(media))
		}
		if p.Image != nil {
			mAttrs = append(mAttrs, style.Overflow(style.Clip))
		}
		var iconColor style.Color
		if p.State == Error {
			mAttrs = append(mAttrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive.Alpha(0.1) })))
			iconColor = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive })
		} else {
			mAttrs = append(mAttrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })))
			iconColor = theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })
		}
		ui.Row().Style(mAttrs...).Children(func() {
			switch p.State {
			case Uploading, Processing:
				spinner.Spinner().Style(style.TextColor(iconColor))
			default:
				if p.Image != nil {
					ui.Image(func() ui.ImageSource { return p.Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
				} else {
					icon := p.Icon
					if icon == nil {
						icon = fileIcon
					}
					glyph := float32(16)
					if p.Vertical {
						glyph = 24
					}
					ui.Icon(icon).Style(style.FontSize(glyph), style.TextColor(iconColor))
				}
			}
		})

		colAttrs := []style.Attr{style.Gap(2), style.MinWidth(0)}
		if p.Vertical {
			colAttrs = append(colAttrs, style.Width(style.Fill), style.Padding(0, 4, 0, 4))
		} else {
			colAttrs = append(colAttrs, style.Grow(1))
		}
		ui.Column().Style(colAttrs...).Children(func() {
			title := func() ui.Element {
				return ui.Text(p.Title).Style(style.SingleLine(true), style.Ellipsis("…"), style.FontSize(titleSize), style.FontWeight(500))
			}
			if p.State == Uploading || p.State == Processing {
				shimmer.Text(tk, title)
			} else {
				title().Style(style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })))
			}
			if p.Description != "" && p.Size != SizeXS {
				dc := theme.Adaptive(func(t *theme.Tokens) style.Color {
					if p.State == Error {
						return t.Destructive.Alpha(0.8)
					}
					return t.MutedForeground
				})
				ui.Text(p.Description).Style(style.SingleLine(true), style.Ellipsis("…"), style.FontSize(descSize), style.TextColor(dc))
			}
		})

		if p.Vertical {
			if p.Actions != nil || p.Removable {
				ui.Row().Style(style.Gap(4), style.NoShrink(true), style.Position(style.Absolute), style.Top(12), style.Right(12)).Children(func() {
					if p.Actions != nil {
						p.Actions()
					}
					if p.Removable {
						Action(xIcon, "Remove", p.OnRemove)
					}
				})
			}
		} else {
			if p.Actions != nil {
				ui.Row().Style(style.Gap(4), style.NoShrink(true)).Children(p.Actions)
			}
			if p.Removable {
				Action(xIcon, "Remove", p.OnRemove)
			}
		}
	})
	return e
}

var (
	fileIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	xIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)
