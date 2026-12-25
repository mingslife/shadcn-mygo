// Package toast is the shadcn/ui Toast (Sonner-style) for MyGo: a Host in
// the view renders the window's toasts at the bottom right; send them with
// Show from anywhere in the view.
package toast

import (
	"cmp"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/spinner"
	"github.com/mingslife/shadcn-mygo/theme"
)

var (
	successIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>`))
	infoIcon    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4m0-4h.01"/></svg>`))
	warningIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 2.4 19.5a1 1 0 0 0 .9 1.5h17.4a1 1 0 0 0 .9-1.5L12 3z"/><path d="M12 9v4m0 4h.01"/></svg>`))
	errorIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2h8l6 6v8l-6 6H8l-6-6V8z"/><path d="m9 9 6 6m0-6-6 6"/></svg>`))
	closeIcon   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M18 6 6 18M6 6l12 12"/></svg>`))
)

// Show queues a toast with title and description.
func Show(title, description string) {
	c := ui.Current()
	c.AddToast(ui.Toast{Title: title, Description: description})
}

const gap = 12

var stackMotion = &ui.Transition{
	Animation: ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)},
	Pose:      true, Position: true,
}

var contentMotion = &ui.Transition{
	Animation: ui.Animation{Duration: 250 * time.Millisecond, Ease: stackMotion.Animation.Ease},
	Opacity:   true,
}

type card struct {
	root ui.Element
	pose *ui.Signal[stackPose]
}

type stackPose struct {
	y, scaleX, scaleY float32
}

// Host renders the toast viewport; call it once in the view.
func Host() ui.Element {
	var cards []*card
	ui.ToastViewportBase(func(viewport ui.Element) {
		// Anchor the expanded layout at the bottom. Only the transformed
		// cards should receive pointer events, not the space above the pile.
		viewport.Group().HitTest(func(x, y float32, r ui.Rect) bool {
			for _, c := range cards {
				b := c.root.Bounds()
				if x >= b.X && x <= b.X+b.W && y >= b.Y && y <= b.Y+b.H+gap {
					return true
				}
			}
			return false
		}).Style(
			s.Position(s.Absolute), s.Right(16), s.Bottom(16), s.Height(s.Fill),
			s.Justify(s.End), s.Align(s.End), s.Gap(gap),
			s.Width(func() s.Length {
				w := ui.Current().Size().Get().Width
				return s.Px(max(0, min(384, w-32)))
			}),
		)
		ui.AfterFrame(func() {
			// A previously hidden toast can reappear behind the others.
			// Use layout order, not creation order or animated positions.
			slices.SortFunc(cards, func(a, b *card) int {
				return cmp.Compare(b.root.LayoutBounds().Y, a.root.LayoutBounds().Y)
			})
			for i, c := range cards {
				front := cards[0].root.LayoutBounds()
				r := c.root.LayoutBounds()
				scale := 1 - 0.1*float32(i)
				c.pose.Set(stackPose{
					y:      front.Y - r.Y - float32(i)*gap,
					scaleX: scale, scaleY: scale * front.H / max(1, r.H),
				})
			}
		})
	}, func(t ui.ToastParts) {
		tk := theme.TokensOf()
		c := &card{t.Root, ui.NewSignal(stackPose{scaleX: 1, scaleY: 1})}
		cards = append(cards, c)
		ui.OnCleanup(func() {
			cards = slices.DeleteFunc(cards, func(item *card) bool { return item == c })
		})
		t.Root.Style(
			s.Width(s.Fill), s.MaxWidth(384), s.MinWidth(0), s.NoShrink(true),
			s.Origin(0.5, 0), s.Y(func() float32 { return c.pose.Get().y }),
			s.ScaleX(func() float32 { return c.pose.Get().scaleX }), s.ScaleY(func() float32 { return c.pose.Get().scaleY }),
			s.GroupHover(s.Y(0), s.ScaleX(1), s.ScaleY(1)),
			s.GroupFocusWithin(s.Y(0), s.ScaleX(1), s.ScaleY(1)),
			ui.Animate(stackMotion), s.Enter(s.TranslatePercent(0, 150)),
			s.Radius(tk.Radius*1.8),
			s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Popover })),
			s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			s.BorderWidth(1),
			s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
			s.Shadow(
				s.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: s.RGBA(0, 0, 0, 0.1)},
				s.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: s.RGBA(0, 0, 0, 0.1)},
			),
		)
		icon, color := iconFor(t.Type)
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(16),
			s.Opacity(func() float32 {
				if c.pose.Get().scaleX < 1 {
					return 0
				}
				return 1
			}), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)), ui.Animate(contentMotion),
		).Children(func() {
			if t.Type == "loading" {
				spinner.Spinner().Style(s.FontSize(16), s.TextColor(color), s.NoShrink(true))
			} else if icon != nil {
				ui.Icon(icon).Style(s.FontSize(16), s.TextColor(color), s.NoShrink(true))
			}
			ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(4)).Children(func() {
				if t.Title != "" {
					ui.Text(t.Title).Style(
						s.FontSize(14), s.FontWeight(500),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
					)
				}
				if t.Description != "" {
					ui.Text(t.Description).Style(
						s.FontSize(14),
						s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
					)
				}
			})
			if t.Action != "" {
				button.StyleButton(t.ActionButton(), t.Action, button.ButtonProps{
					Variant: button.Outline, Size: button.SizeSM,
				}).Style(s.MinWidth(0), s.Shrink(1), s.Overflow(s.Clip))
			}
			closeBtn := button.StyleButton(t.CloseButton(), "", button.ButtonProps{
				Variant: button.Ghost, Size: button.SizeIconSM, Title: "Close toast",
			}).Style(s.NoShrink(true))
			closeBtn.Children(func() {
				ui.Icon(closeIcon).Style(
					s.FontSize(14),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
					s.GroupHover(s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground }))),
				)
			})
		})
	})
	return ui.Element{}
}

func iconFor(kind string) (*ui.SVG, s.Color) {
	ink := theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })
	switch kind {
	case "success":
		return successIcon, ink
	case "info":
		return infoIcon, ink
	case "warning":
		return warningIcon, ink
	case "error":
		return errorIcon, theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
	default:
		return nil, ink
	}
}
