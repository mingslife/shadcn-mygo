// Package drawer is the shadcn/ui Drawer for MyGo: a draggable panel that
// slides in from a window edge over a frosted backdrop.
package drawer

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/internal/modal"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Side is the edge the drawer slides in from.
type Side int

const (
	Bottom Side = iota
	Top
	Left
	Right
)

type Props struct {
	// Side picks the edge; Bottom by default.
	Side Side
	// Size is the panel height (Bottom/Top) or width (Left/Right) in DIPs.
	Size float32
	// Title names the drawer for assistive technology.
	Title string
	// HideHandle hides the drag handle bar.
	HideHandle bool
}

const (
	slideOffset   = 48
	slideDuration = 220 * time.Millisecond
	closeDrag     = 72
)

// Drawer displays a draggable drawer while open is true.
func Drawer(open *ui.Signal[bool], p Props, content func()) {
	size := p.Size
	if size == 0 {
		if p.Side == Left || p.Side == Right {
			size = 360
		} else {
			size = 340
		}
	}
	drag := ui.NewSignal(float32(0))
	var startPos float32
	var dragging bool

	modal.Show(open, slideDuration, func(panel ui.Element, away func() float32) {
		borderColor := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })
		attrs := []s.Attr{
			s.Gap(16),
			s.Padding(16, 24, 24, 24),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.FontSize(14),
			s.BorderColor(borderColor),
			ui.LiveOpacity(func() float32 { return 1 - away() }),
			ui.LivePose(func() s.Transform {
				a := away()
				d := drag.Get()
				switch p.Side {
				case Top:
					return s.Transform{Y: -a*slideOffset - d}
				case Left:
					return s.Transform{X: -a*slideOffset - d}
				case Right:
					return s.Transform{X: a*slideOffset + d}
				default:
					return s.Transform{Y: a*slideOffset + d}
				}
			}),
		}
		switch p.Side {
		case Top:
			attrs = append(attrs, s.Height(size), s.Width(s.Fill), s.AlignSelf(s.Start), s.BorderWidth(0, 0, 1, 0), s.Radius(0, 0, 12, 12))
		case Left:
			attrs = append(attrs, s.Width(size), s.Height(s.Fill), s.AlignSelf(s.Start), s.BorderWidth(0, 1, 0, 0), s.Radius(0, 12, 12, 0))
		case Right:
			attrs = append(attrs, s.Width(size), s.Height(s.Fill), s.AlignSelf(s.End), s.BorderWidth(0, 0, 0, 1), s.Radius(12, 0, 0, 12))
		default:
			attrs = append(attrs, s.Height(size), s.Width(s.Fill), s.AlignSelf(s.End), s.BorderWidth(1, 0, 0, 0), s.Radius(12, 12, 0, 0))
		}
		panel.Style(attrs...)
		if p.Title != "" {
			panel.Label(p.Title)
		}
		panel.Children(func() {
			if !p.HideHandle && (p.Side == Bottom || p.Side == Top) {
				handleWrap := ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center), s.Padding(4, 0), s.Cursor(s.CursorGrab))
				handleWrap.OnPointer(func(ev ui.PointerEvent) {
					switch ev.Kind {
					case ui.PointerPress:
						if ev.Button != 0 {
							return
						}
						dragging = true
						startPos = ev.Y
						drag.Set(0)
					case ui.PointerMove:
						if !dragging {
							return
						}
						delta := ev.Y - startPos
						if p.Side == Top {
							delta = -delta
						}
						if delta < 0 {
							delta = 0
						}
						drag.Set(delta)
					case ui.PointerRelease, ui.PointerCancel:
						if !dragging {
							return
						}
						dragging = false
						if drag.Peek() >= closeDrag {
							drag.Set(0)
							open.Set(false)
						} else {
							drag.Set(0)
						}
					}
				})
				handleWrap.Children(func() {
					ui.Box().Style(
						s.Width(80), s.Height(6), s.Radius(999),
						s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Muted })),
					)
				})
			}
			content()
		})
	})
}

// Header draws the drawer title and description.
func Header(title, description string) ui.Element {
	e := ui.Column().Style(s.Gap(4), s.Width(s.Fill))
	e.Children(func() {
		if title != "" {
			ui.Text(title).Style(
				s.FontSize(18), s.FontWeight(600),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
		}
		if description != "" {
			ui.Text(description).Style(
				s.FontSize(14),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		}
	})
	return e
}

// Footer lays out action buttons at the bottom of the drawer.
func Footer(content func()) ui.Element {
	e := ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Width(s.Fill), s.MarginTop(8))
	e.Children(content)
	return e
}
