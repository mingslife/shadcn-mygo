// Package attachment is the shadcn/ui Attachment for MyGo: a file card
// with an icon or thumbnail, a title and a metadata line, upload states,
// actions and a full-card trigger.
package attachment

import (
	"time"

	"github.com/egoist/mygo/ui"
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
	// Removable shows the × action at all times, as the docs; the click
	// reports through Attachment's second result.
	Removable bool
	// Actions builds extra action buttons beside the × (e.g. retry or copy).
	Actions func()
}

// Group lays the cards on a horizontally scrollable, snapping row with an
// edge fade, as AttachmentGroup: gap 12, hidden scrollbars, every card a
// snap start, and edge fades that reveal as the row scrolls away from an
// end. s keeps the row's scroll place across frames.
func Group(c *ui.Context, s *ui.ScrollState, content func()) ui.Element {
	e := ui.ScrollHorizontal(c).Padding(4, 4).Gap(12).
		ScrollSnap(ui.SnapMandatory).Scrollbars(false).TrackScroll(s)
	e.Children(content)
	// scroll-fade-x: fades min(12%, 40px) wide, revealed over the first and
	// last 96px of scroll; the end the row rests at stays crisp.
	if w := e.Bounds().W; w > 0 {
		size := min(0.12*w, 40) / w
		at := func(v float32) float32 { return max(0, min(1, v)) }
		fs := at(s.X/96) * size
		fe := at((s.MaxX-s.X)/96) * size
		black := ui.RGB(0, 0, 0)
		e.MaskLinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: ui.Transparent, At: 0},
			{Color: black, At: fs},
			{Color: black, At: 1 - fe},
			{Color: ui.Transparent, At: 1},
		}})
	}
	return e
}

// Action draws one icon-only action button (24 square, fully rounded), as
// AttachmentAction; clicked reports its press. Give label for assistive
// technology. Hover fills the circle with muted (muted/50 in dark), as the
// ghost button's hover:bg-muted.
func Action(c *ui.Context, icon *ui.SVG, label string) bool {
	tk := theme.TokensOf(c)
	x := ui.Row(c).Size(24, 24).Center().Radius(12).
		Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label(label)
	if x.Hovered() {
		bg := tk.Muted
		if tk.Dark {
			bg = tk.Muted.Alpha(0.5)
		}
		x.Background(bg)
	}
	x.Children(func() {
		ui.Icon(c, icon).FontSize(12).TextColor(tk.Foreground)
	})
	return x.Clicked()
}

// Attachment draws the file card; removed reports the × click. The returned
// element's Clicked is the full-card trigger (AttachmentTrigger): actions sit
// above it and take their own clicks.
func Attachment(c *ui.Context, p Props) (ui.Element, bool) {
	tk := theme.TokensOf(c)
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
	build := ui.Column
	if !p.Vertical {
		build = ui.Row
	}
	e := build(c).AlignItems(ui.Center).Gap(gap).Padding(pad, pad).
		Radius(radius).Background(tk.Background).MinWidth(160).Shrink(0).
		Cursor(ui.CursorPointer).Focusable().Label(p.Title).SnapAlignX(ui.Start)
	if p.Vertical {
		e.Width(120).MinWidth(0).AlignItems(ui.Start)
	}
	border := tk.Border
	if p.State == Error {
		border = tk.Destructive.Alpha(0.3)
	}
	if p.State == Idle {
		r := radius
		e.Draw(func(pt *ui.Painter, rect ui.Rect) {
			pt.StrokeDashed(ui.Rect{X: rect.X + 0.5, Y: rect.Y + 0.5, W: rect.W - 1, H: rect.H - 1},
				border, r, 1)
		})
	} else {
		e.Border(1, border)
	}
	if e.Hovered() && p.State != Idle {
		e.Background(tk.Muted.Alpha(0.5))
	}
	removed := false
	e.Children(func() {
		m := ui.Row(c).Center().Radius(tk.Radius - 2).
			Background(tk.Muted).Shrink(0)
		if p.Vertical {
			// No fixed size: the tile fills the card's width and stays square.
			m = m.FillWidth().AspectRatio(1)
		} else {
			m = m.Size(media, media)
		}
		if p.Image != nil {
			m.Clip()
		}
		iconColor := tk.Foreground
		if p.State == Error {
			m.Background(tk.Destructive.Alpha(0.1))
			iconColor = tk.Destructive
		}
		m.Children(func() {
			switch p.State {
			case Uploading, Processing:
				spinner.Spinner(c)
			default:
				if p.Image != nil {
					ui.Image(c, p.Image).Fill().Fit(ui.Cover)
				} else {
					icon := p.Icon
					if icon == nil {
						icon = fileIcon
					}
					glyph := float32(16)
					if p.Vertical {
						glyph = 24
					}
					ui.Icon(c, icon).FontSize(glyph).TextColor(iconColor)
				}
			}
		})
		col := ui.Column(c).Gap(2).Grow(1).MinWidth(0)
		if p.Vertical {
			col = ui.Column(c).Gap(2).FillWidth().MinWidth(0).PaddingX(4)
		}
		col.Children(func() {
			title := func() ui.Element {
				return ui.Text(c, p.Title).SingleLine().Ellipsis("…").FontSize(titleSize).FontWeight(500)
			}
			if p.State == Uploading || p.State == Processing {
				shimmerTitle(c, tk, title)
			} else {
				title().TextColor(tk.Foreground)
			}
			if p.Description != "" && p.Size != SizeXS {
				dc := tk.MutedForeground
				if p.State == Error {
					dc = tk.Destructive.Alpha(0.8)
				}
				ui.Text(c, p.Description).SingleLine().Ellipsis("…").FontSize(descSize).
					TextColor(dc)
			}
		})
		if p.Vertical {
			// Vertical: the actions overlay the media's top-right corner,
			// as nova's cn-attachment-actions (absolute top-3 right-3,
			// gap-1, above the trigger).
			if p.Actions != nil || p.Removable {
				ui.Row(c).Gap(4).Shrink(0).Absolute().Top(12).Right(12).Children(func() {
					if p.Actions != nil {
						p.Actions()
					}
					if p.Removable {
						removed = Action(c, xIcon, "Remove")
					}
				})
			}
		} else {
			if p.Actions != nil {
				ui.Row(c).Gap(4).Shrink(0).Children(p.Actions)
			}
			if p.Removable {
				removed = Action(c, xIcon, "Remove")
			}
		}
	})
	return e, removed
}

var shimmerFrames = []ui.Keyframe{
	{At: 0, Value: 0},
	{At: 2 * time.Second, Value: 1, Ease: ui.Linear},
}

var shimmerOptions = ui.KeyframeOptions{Repeat: ui.RepeatForever}

// shimmerTitle sweeps a highlight band across the title, as shadcn's
// shimmer. Light: the highlight is currentColor at alpha×0.2 — the text
// FADES where the band passes — so the base is the faded copy and the full
// color rides an inverted mask (a layer can only add ink, not take it away).
// Dark: the highlight brightens, so the base is muted and the bright copy
// rides the band itself.
func shimmerTitle(c *ui.Context, tk *theme.Tokens, title func() ui.Element) {
	wrap := ui.Box(c).Shrink(0)
	wrap.Children(func() {
		var hi ui.Element
		if tk.Dark {
			title().TextColor(tk.MutedForeground)
			hi = title().TextColor(tk.Foreground).Absolute().Left(0).Top(0)
		} else {
			title().TextColor(tk.Foreground.Alpha(0.2))
			hi = title().TextColor(tk.Foreground).Absolute().Left(0).Top(0)
		}
		t := hi.Keyframes("shimmer", shimmerFrames, shimmerOptions)
		// The band is ~90 DIP wide (3ch + 40px), crossing in 2 s. It leans
		// 20° like shadcn's shimmer: calc(90deg + var(--shimmer-angle)),
		// whose --shimmer-angle defaults to 20deg.
		center := -0.3 + 1.6*t
		clamp := func(v float32) float32 { return max(0, min(1, v)) }
		black := ui.RGB(0, 0, 0)
		half := ui.RGBA(0, 0, 0, 0.5)
		if tk.Dark {
			hi.MaskLinearGradient(ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: clamp(center - 0.3)},
				{Color: half, At: clamp(center - 0.15)},
				{Color: black, At: clamp(center)},
				{Color: half, At: clamp(center + 0.15)},
				{Color: ui.Transparent, At: clamp(center + 0.3)},
			}})
		} else {
			hi.MaskLinearGradient(ui.LinearGradient{Angle: 110, Stops: []ui.GradientStop{
				{Color: black, At: 0},
				{Color: black, At: clamp(center - 0.3)},
				{Color: half, At: clamp(center - 0.15)},
				{Color: ui.Transparent, At: clamp(center)},
				{Color: half, At: clamp(center + 0.15)},
				{Color: black, At: clamp(center + 0.3)},
				{Color: black, At: 1},
			}})
		}
	})
}

var (
	fileIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/></svg>`))
	xIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`))
)
