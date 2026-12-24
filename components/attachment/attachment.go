// Package attachment is the shadcn/ui Attachment for MyGo: a file card
// with an icon or thumbnail, a title and a metadata line, upload states,
// actions and a full-card trigger.
package attachment

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	// Uploading spins in the media box and shimmers the title.
	Uploading
	// Processing shimmers the title while the file is read.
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
	// <img>; it takes the place of Icon and dims while not Idle or Done.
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
		style.PaddingY(4), style.Gap(12),
	).ScrollSnap(style.SnapMandatory).Scrollbars(false).TrackScroll(s)
	e.Children(content)
	// scroll-fade-x, as the docs' mask on the row: each edge fades in as
	// the row scrolls, over 96 DIP, and clears at the ends; the fade is
	// 12% of the row wide, 40 at most.
	rtl := direction.RTL()
	e.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		surface := theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Background })
		ease := func(v float32) float32 {
			v = max(0, min(1, v))
			return v * v * (3 - 2*v)
		}
		w := min(0.12*r.W, 40)
		start, end := ease(s.X()/96), ease((s.MaxX()-s.X())/96)
		left, right := start, end
		if rtl {
			left, right = end, start
		}
		if left > 0 {
			pt.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, ui.LinearGradient{
				From: surface.Alpha(left), To: surface.Alpha(0), Angle: 90,
			}, 0)
		}
		if right > 0 {
			pt.FillGradient(ui.Rect{X: r.X + r.W - w, Y: r.Y, W: w, H: r.H}, ui.LinearGradient{
				From: surface.Alpha(0), To: surface.Alpha(right), Angle: 90,
			}, 0)
		}
	})
	// The overlay reads the row's place as it paints; repaint when the
	// place moves, as the row's first layout or a scroll changes it.
	ui.Effect(func() {
		_, _ = s.X(), s.MaxX()
		e.Repaint()
	})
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
		style.FocusVisible(style.Shadow(style.BoxShadow{Spread: 3, Color: theme.Adaptive(func(t *theme.Tokens) style.Color {
			return t.Ring.Alpha(0.5)
		})})),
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
	mediaRadius, glyph := tk.Radius, float32(16)
	titleSize, descSize, gap := float32(14), float32(12), float32(8)
	switch p.Size {
	case SizeSM:
		pad, media, gap = 6, 32, 10
		titleSize = 12
	case SizeXS:
		pad, media, radius, gap = 4, 28, tk.Radius+4, 6
		mediaRadius, glyph, titleSize = tk.Radius-2, 14, 12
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
		style.Background(tk.Card), style.TextColor(tk.Foreground),
		style.FocusWithin(style.Shadow(style.BoxShadow{Spread: 1, Color: theme.Adaptive(func(t *theme.Tokens) style.Color {
			return t.Ring.Alpha(0.3)
		})})),
		style.MinWidth(160), style.NoShrink(true), style.SnapAlignX(style.Start),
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
	if p.OnClick != nil {
		// The full-card trigger: only then is the card interactive, as
		// has-[>a,>button]:hover:bg-muted/50.
		e.Style(
			style.Cursor(style.CursorPointer),
			style.Hover(style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Muted.Alpha(0.5) }))),
		)
		e.Label(p.Title).Focusable()
		e.OnClick(p.OnClick)
	}
	e.Children(func() {
		mAttrs := []style.Attr{
			style.Align(style.Center), style.Justify(style.Center),
			style.Radius(mediaRadius),
			style.Background(tk.Muted),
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
		g := glyph
		if p.Vertical {
			g = 24
		}
		m.Children(func() {
			switch {
			case p.Image != nil:
				img := ui.Image(func() ui.ImageSource { return p.Image }).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
				if p.State != Idle && p.State != Done {
					img.Style(style.Opacity(0.6))
				}
			case p.State == Uploading:
				spinner.Spinner().Style(style.FontSize(g), style.TextColor(iconColor))
			default:
				icon := p.Icon
				if icon == nil {
					icon = fileIcon
				}
				ui.Icon(icon).Style(style.FontSize(g), style.TextColor(iconColor))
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
						style.FontSize(titleSize), style.LineHeight(1.25), style.FontWeight(500),
						style.TextColor(tk.Foreground),
					)
				}
				if p.State == Uploading || p.State == Processing {
					shimmer.Text(tk, title)
				} else {
					title()
				}
				if p.Description != "" {
					dc := theme.Adaptive(func(t *theme.Tokens) style.Color {
						if p.State == Error {
							return t.Destructive.Alpha(0.8)
						}
						return t.MutedForeground
					})
					ui.Text(p.Description).Style(
						style.SingleLine(true), style.Ellipsis("…"),
						style.FontSize(descSize), style.FixedLineHeight(16), style.TextColor(dc),
					)
				}
			})
		}
		if p.Vertical {
			// Vertical: the actions overlay the media's top-right corner,
			// as cn-attachment-actions (absolute top-3 right-3, gap-1,
			// above the trigger).
			if p.Actions != nil || p.Removable {
				ui.Row().Style(style.Gap(4), style.NoShrink(true), style.ZIndex(20), style.Position(style.Absolute), style.Top(12), style.Right(12)).Children(func() {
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
		} else if p.Actions != nil || p.Removable {
			// Horizontal: one actions row with no gap, as AttachmentActions.
			ui.Row().Style(style.NoShrink(true), style.ZIndex(20)).Children(func() {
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
	})
	return e
}

var (
	fileIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/></svg>`))
	xIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)
