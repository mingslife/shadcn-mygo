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
	// Removable shows the × action at all times, as the docs; its click is
	// reported through OnRemove.
	Removable bool
	// Actions builds extra action buttons beside the × (e.g. retry or copy).
	Actions func()
	// OnClick runs when the full-card trigger is clicked (AttachmentTrigger).
	OnClick func()
	// OnRemove runs when the × action is clicked.
	OnRemove func()
}

// Group lays the cards on a horizontally scrollable, snapping row with an
// edge fade, as AttachmentGroup: gap 12, hidden scrollbars, every card a
// snap start. s keeps the row's scroll place.
func Group(s *ui.ScrollState, content func()) ui.Element {
	e := ui.ScrollView().Style(
		style.Direction(style.Horizontal), style.Overflow(style.ScrollX),
		style.Padding(4, 4), style.Gap(12),
	).ScrollSnap(style.SnapMandatory).Scrollbars(false).TrackScroll(s)
	e.Children(content)
	return e
}

// Action draws one icon-only action button (24 square, fully rounded), as
// AttachmentAction. Give label for assistive technology. Hover fills the
// circle with muted (muted/50 in dark), as the ghost button's hover:bg-muted.
func Action(icon *ui.SVG, label string) ui.Element {
	x := ui.Row().Style(
		style.Width(24), style.Height(24), style.Align(style.Center), style.Justify(style.Center),
		style.Radius(12), style.Cursor(style.CursorPointer), style.NoShrink(true),
		style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return t.Muted.Alpha(0.5)
			}
			return t.Muted
		}))),
	).FocusRing(false).Label(label)
	x.Children(func() {
		ui.Icon(icon).Style(style.FontSize(12), style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })))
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
	var e ui.Element
	if p.Vertical {
		e = ui.Column()
	} else {
		e = ui.Row()
	}
	// No title and no description means no content slot: a media-only card,
	// as <Attachment><AttachmentMedia variant="image">… alone.
	hasContent := p.Title != "" || p.Description != ""
	e.Style(
		style.Align(style.Center), style.Gap(gap), style.Padding(pad),
		style.Radius(radius),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })),
		style.MinWidth(160), style.NoShrink(true), style.Cursor(style.CursorPointer), style.SnapAlignX(style.Start),
	)
	if p.Vertical {
		// rhea: w-24 media-only, w-30 with content.
		w := float32(120)
		if !hasContent {
			w = 96
		}
		e.Style(style.Direction(style.Vertical), style.Align(style.Start), style.Width(w), style.MinWidth(0))
	} else {
		e.Style(style.Direction(style.Horizontal))
	}
	border := theme.Adaptive(func(t *theme.Tokens) style.Color {
		if p.State == Error {
			return t.Destructive.Alpha(0.3)
		}
		return t.Border
	})
	if p.State == Idle {
		r := radius
		e.Draw(func(pt *ui.Painter, rect ui.Rect) {
			pt.StrokeDashed(ui.Rect{X: rect.X + 0.5, Y: rect.Y + 0.5, W: rect.W - 1, H: rect.H - 1},
				tk.Border, r, 1)
		})
	} else {
		e.Style(style.BorderWidth(1), style.BorderColor(border))
	}
	if p.State != Idle {
		e.Style(style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted.Alpha(0.5) }))))
	}
	e.Label(p.Title).Focusable()
	if p.OnClick != nil {
		e.OnClick(p.OnClick)
	}
	e.Children(func() {
		mAttrs := []style.Attr{
			style.Align(style.Center), style.Justify(style.Center),
			style.Radius(tk.Radius - 2),
			style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted })),
			style.NoShrink(true),
		}
		if p.Vertical {
			// No fixed size: the tile fills the card's width and stays square.
			mAttrs = append(mAttrs, style.Width(style.Fill), style.AspectRatio(1))
		} else {
			mAttrs = append(mAttrs, style.Width(media), style.Height(media))
		}
		if p.Image != nil {
			mAttrs = append(mAttrs, style.Overflow(style.Clip))
		}
		if p.State == Error {
			mAttrs = append(mAttrs, style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Destructive.Alpha(0.1) })))
		}
		m := ui.Row().Style(mAttrs...)
		iconColor := theme.Adaptive(func(t *theme.Tokens) style.Color {
			if p.State == Error {
				return t.Destructive
			}
			return t.Foreground
		})
		m.Children(func() {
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
		if hasContent {
			var col ui.Element
			if p.Vertical {
				col = ui.Column().Style(style.Gap(2), style.Width(style.Fill), style.MinWidth(0), style.Padding(0, 4, 0, 4))
			} else {
				col = ui.Column().Style(style.Gap(2), style.Grow(1), style.MinWidth(0))
			}
			col.Children(func() {
				title := func() ui.Element {
					return ui.Text(p.Title).Style(
						style.SingleLine(true), style.Ellipsis("…"),
						style.FontSize(titleSize), style.FontWeight(500),
						style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
					)
				}
				if p.State == Uploading || p.State == Processing {
					shimmer.Text(tk, title)
				} else {
					title()
				}
				if p.Description != "" && p.Size != SizeXS {
					dc := theme.Adaptive(func(t *theme.Tokens) style.Color {
						if p.State == Error {
							return t.Destructive.Alpha(0.8)
						}
						return t.MutedForeground
					})
					ui.Text(p.Description).Style(
						style.SingleLine(true), style.Ellipsis("…"),
						style.FontSize(descSize), style.TextColor(dc),
					)
				}
			})
		}
		if p.Vertical {
			// Vertical: the actions overlay the media's top-right corner,
			// as nova's cn-attachment-actions (absolute top-3 right-3,
			// gap-1, above the trigger).
			if p.Actions != nil || p.Removable {
				ui.Row().Style(style.Gap(4), style.NoShrink(true), style.Position(style.Absolute), style.Top(12), style.Right(12)).Children(func() {
					if p.Actions != nil {
						p.Actions()
					}
					if p.Removable {
						rm := Action(xIcon, "Remove")
						if p.OnRemove != nil {
							rm.OnClick(p.OnRemove)
						}
					}
				})
			}
		} else {
			if p.Actions != nil {
				ui.Row().Style(style.Gap(4), style.NoShrink(true)).Children(p.Actions)
			}
			if p.Removable {
				rm := Action(xIcon, "Remove")
				if p.OnRemove != nil {
					rm.OnClick(p.OnRemove)
				}
			}
		}
	})
	return e
}

var (
	fileIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	xIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)
