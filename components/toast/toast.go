// Package toast is the shadcn/ui Toast (Sonner-style) for MyGo: a Host in
// the view renders the window's toasts at the bottom right; send them with
// Show from anywhere in the view.
package toast

import (
	"math"
	"time"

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

var stackMotion = ui.Animation{Duration: 500 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

// swipeState belongs to the keyed toast, not its position in the stack.
type swipeState struct {
	x, y float32
}

type stackState struct {
	frontID     string
	frontHeight float32
}

// Show queues a toast with title and description.
func Show(c *ui.Context, title, description string) {
	c.AddToast(ui.Toast{Title: title, Description: description})
}

// Host renders the toast viewport; call it once in the view.
func Host(c *ui.Context) ui.Element {
	tk := theme.TokensOf(c)
	return ui.ToastViewportBase(c, func(viewport ui.Element, toasts []ui.Toast) {
		viewport.Padding(16).AlignItems(ui.End).Gap(12)
		expanded := viewport.Hovered() || viewport.FocusWithin()
		stack := ui.Local(viewport, "toast-stack", func() stackState { return stackState{} })
		if len(toasts) == 0 || stack.frontID != toasts[len(toasts)-1].ID {
			stack.frontHeight = 0
			stack.frontID = ""
			if len(toasts) > 0 {
				stack.frontID = toasts[len(toasts)-1].ID
			}
		}
		for i, t := range toasts {
			toast := ui.ToastBase(c, t)
			depth := len(toasts) - 1 - i
			height := toast.Root.LayoutBounds().H
			if depth == 0 && height > 0 && stack.frontHeight != height {
				stack.frontHeight = height
				c.AnimationFrame()
			}
			// Until layout has measured this toast, ask for another frame.
			// A negative bottom margin leaves just the 12 DIP peek visible.
			if depth > 0 && height == 0 {
				c.AnimationFrame()
			}
			margin := float32(0)
			scale := float32(1)
			if !expanded && depth > 0 {
				margin = -height
				if stack.frontHeight > 0 {
					margin = -stack.frontHeight
				}
				scale = max(0.1, 1-float32(depth)*0.1)
			}
			// Animate the resulting position, not the margin: a newly inserted
			// sibling otherwise pushes existing toasts up before they overlap.
			scale = toast.Root.AnimateTo("stack-scale", scale, stackMotion)
			contentOpacity := float32(1)
			if !expanded && depth > 0 {
				contentOpacity = 0
			}
			contentOpacity = toast.Root.AnimateTo("content-opacity", contentOpacity, ui.Animation{
				Duration: 250 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1), NonMotion: true,
			})
			swipe := ui.Local(toast.Root, "swipe", func() swipeState { return swipeState{} })
			dx, dy, held := toast.Root.Dragged()
			if held {
				swipe.x += dx
				swipe.y += dy
			}
			vx, vy, ended := toast.Root.DragEnded()
			canceled := toast.Root.PressCanceled()
			exit := ui.Motion{YPercent: 150, Opacity: 1}
			if math.Abs(float64(swipe.x)) > math.Abs(float64(swipe.y)) {
				if swipe.x < 0 {
					exit = ui.Motion{XPercent: -150, Opacity: 1}
				} else {
					exit = ui.Motion{XPercent: 150, Opacity: 1}
				}
			} else if swipe.y < 0 {
				exit = ui.Motion{YPercent: -150, Opacity: 1}
			}
			if ended || canceled {
				if !canceled && (math.Abs(float64(swipe.x+vx*0.12)) > 80 || math.Abs(float64(swipe.y+vy*0.12)) > 80) {
					c.CloseToast(t.ID)
				}
				swipe.x, swipe.y = 0, 0
			}
			var x, y float32
			if held {
				x = toast.Root.Jump("swipe-x", swipe.x)
				y = toast.Root.Jump("swipe-y", swipe.y)
			} else {
				x = toast.Root.AnimateTo("swipe-x", 0, stackMotion)
				y = toast.Root.AnimateTo("swipe-y", 0, stackMotion)
			}
			root := toast.Root.Row().AlignItems(ui.Center).Gap(12).Padding(16).
				FillWidth().MaxWidth(384).MinWidth(0).Shrink(0).
				Margin(0, 0, margin, 0).ZIndex(i+1).
				TransformOrigin(0.5, 1).Scale(scale, scale).Translate(x, y-(1-scale)*height).
				Transition(ui.ElementTransition{
					Duration: 500 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1),
					Position: true, Colors: true, Height: true,
					Enter: &ui.Motion{YPercent: 150, Opacity: 1},
					Exit:  &exit,
				}).
				Radius(tk.Radius*1.8).Background(tk.Popover).TextColor(tk.Foreground).
				Border(1, tk.Border).
				Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).
				Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
			if !expanded && depth > 0 && stack.frontHeight > 0 {
				root.Height(stack.frontHeight)
			}
			toast.Root.Children(func() {
				bridge := float32(0)
				if depth > 0 {
					// Bridge the gap so moving between expanded cards does not
					// collapse the stack or resume their timers.
					bridge = 12
				}
				ui.Box(c).Absolute().Left(0).Right(0).Bottom(-12).Height(bridge).Hovered()
				content := ui.Row(c).Grow(1).Shrink(1).MinWidth(0).AlignItems(ui.Center).Gap(12).Opacity(contentOpacity)
				if !expanded && depth > 0 && stack.frontHeight > 0 {
					content.MaxHeight(max(0, stack.frontHeight-32)).Clip()
				}
				content.Children(func() {
					icon, color := iconFor(t.Type, tk)
					if t.Type == "loading" {
						c.Key("icon")
						spinner.Spinner(c).FontSize(16).TextColor(color).Shrink(0)
					} else if icon != nil {
						c.Key("icon")
						ui.Icon(c, icon).FontSize(16).TextColor(color).Shrink(0)
					}
					c.Key("content")
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4).Children(func() {
						if t.Title != "" {
							ui.Text(c, t.Title).FontSize(14).FontWeight(500).TextColor(tk.Foreground)
						}
						if t.Description != "" {
							ui.Text(c, t.Description).FontSize(14).TextColor(tk.MutedForeground)
						}
					})
					if t.Action != "" {
						c.Key("action")
						button.StyleButton(c, toast.ActionButton(), t.Action, button.ButtonProps{
							Variant: button.Outline, Size: button.SizeSM,
						}).MinWidth(0).Shrink(1).Clip()
					}
					c.Key("close")
					close := button.StyleButton(c, toast.CloseButton(), "", button.ButtonProps{
						Variant: button.Ghost, Size: button.SizeIconSM, Title: "Close toast",
					}).Shrink(0)
					closeColor := tk.MutedForeground
					if close.Hovered() || close.Pressed() {
						closeColor = tk.Foreground
					}
					close.Children(func() { ui.Icon(c, closeIcon).FontSize(14).TextColor(closeColor) })
				})
			})
		}
	})
}

func iconFor(kind string, tk *theme.Tokens) (*ui.SVG, ui.Color) {
	switch kind {
	case "success":
		return successIcon, tk.Foreground
	case "info":
		return infoIcon, tk.Foreground
	case "warning":
		return warningIcon, tk.Foreground
	case "error":
		return errorIcon, tk.Destructive
	default:
		return nil, tk.Foreground
	}
}
