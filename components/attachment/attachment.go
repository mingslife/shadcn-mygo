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
	Icon  *ui.SVG
	State State
	Size  Size
	// Vertical stacks the media above the content, as orientation="vertical":
	// a 120 wide card whose media fills its width.
	Vertical bool
	// Removable shows the × action on hover; the click reports through
	// Attachment's second result.
	Removable bool
	// Actions builds extra action buttons beside the × (e.g. retry or copy).
	Actions func()
}

// Group lays the cards on a horizontally scrollable row, gap 12, as
// AttachmentGroup.
func Group(c *ui.Context, content func()) ui.Element {
	e := ui.ScrollHorizontal(c).PaddingY(4)
	row := ui.Row(c).Gap(12)
	row.Children(content)
	return e
}

// Action draws one icon-only action button (24 square), as AttachmentAction;
// clicked reports its press. Give label for assistive technology.
func Action(c *ui.Context, icon *ui.SVG, label string) bool {
	tk := theme.TokensOf(c)
	x := ui.Row(c).Size(24, 24).Center().Radius(tk.Radius - 4).
		Cursor(ui.CursorPointer).FocusRing(false).Shrink(0).Label(label)
	if x.Hovered() {
		x.Background(tk.Muted)
	}
	x.Children(func() {
		ui.Icon(c, icon).FontSize(14).TextColor(tk.MutedForeground)
	})
	return x.Clicked()
}

// Attachment draws the file card; removed reports the × click. The returned
// element's Clicked is the full-card trigger (AttachmentTrigger): actions sit
// above it and take their own clicks.
func Attachment(c *ui.Context, p Props) (ui.Element, bool) {
	tk := theme.TokensOf(c)
	pad, padX, media, radius := float32(8), float32(10), float32(40), tk.Radius*1.8
	titleSize, descSize, gap := float32(14), float32(12), float32(8)
	switch p.Size {
	case SizeSM:
		pad, padX, media = 6, 8, 32
		titleSize = 12
	case SizeXS:
		pad, padX, media, radius, gap = 4, 6, 28, tk.Radius+4, 6
		titleSize = 12
	}
	build := ui.Column
	if !p.Vertical {
		build = ui.Row
	}
	e := build(c).AlignItems(ui.Center).Gap(gap).Padding(pad, padX).
		Radius(radius).Background(tk.Background).MinWidth(160).Shrink(0).
		Cursor(ui.CursorPointer).Focusable().Label(p.Title)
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
		if p.Actions != nil {
			ui.Row(c).Gap(4).Shrink(0).Children(p.Actions)
		}
		if p.Removable && e.Hovered() {
			removed = Action(c, xIcon, "Remove")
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
		// The band is ~90 DIP wide (3ch + 40px), crossing in 2 s.
		center := -0.3 + 1.6*t
		clamp := func(v float32) float32 { return max(0, min(1, v)) }
		black := ui.RGB(0, 0, 0)
		half := ui.RGBA(0, 0, 0, 0.5)
		if tk.Dark {
			hi.MaskLinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: clamp(center - 0.3)},
				{Color: half, At: clamp(center - 0.15)},
				{Color: black, At: clamp(center)},
				{Color: half, At: clamp(center + 0.15)},
				{Color: ui.Transparent, At: clamp(center + 0.3)},
			}})
		} else {
			hi.MaskLinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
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
