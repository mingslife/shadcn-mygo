// Package inputotp is the shadcn/ui Input OTP for MyGo: a row of joined
// one-character cells over a single hidden input, which takes the typing,
// pasting and editing for the whole code.
package inputotp

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Props configures the cells.
type Props struct {
	// Length is the number of cells; 0 uses 6.
	Length int
	// Separator draws a dash after this many cells, splitting them into two
	// groups; 0 draws none.
	Separator int
	// Disabled fades the cells to 50% and stops the input responding.
	Disabled bool
	// Invalid borders the cells with the destructive color, as aria-invalid.
	Invalid bool
	// Filter keeps only the runes it accepts, as the pattern of input-otp
	// does; nil keeps everything typed.
	Filter func(rune) bool
	// Title names the input for assistive technology; "" uses "One-time code".
	Title string
}

// Digits accepts 0-9 only, as the digits pattern of the docs' demo.
func Digits(r rune) bool { return r >= '0' && r <= '9' }

// blink matches CSS animate-caret-blink: visible half the second, gone the
// rest, forever.
var blinkFrames = []ui.Keyframe{
	{At: 0, Value: 1},
	{At: 500 * time.Millisecond, Value: 1},
	{At: 500*time.Millisecond + time.Nanosecond, Value: 0},
	{At: time.Second, Value: 0},
}

var blinkOptions = ui.KeyframeOptions{Repeat: ui.RepeatForever, NonMotion: true}

var dash = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/></svg>`))

// Input draws the cells editing value; the active cell rings and blinks a
// caret while the input has the focus.
func Input(value *ui.Signal[string], p Props) ui.Element {
	n := p.Length
	if n <= 0 {
		n = 6
	}
	title := p.Title
	if title == "" {
		title = "One-time code"
	}

	// Drop what the filter refuses, as the pattern of input-otp does.
	if p.Filter != nil {
		ui.Watch(value.Get, func(v, _ string) {
			clean := strings.Map(func(r rune) rune {
				if p.Filter(r) {
					return r
				}
				return -1
			}, v)
			if clean != v {
				value.Set(clean)
			}
		})
	}

	attrs := []s.Attr{s.Align(s.Center), s.Justify(s.Center), s.Gap(0), s.NoShrink(true)}
	if p.Disabled {
		attrs = append(attrs, s.Opacity(0.5))
	}
	e := ui.Row().Style(attrs...).Label(title)

	focused := ui.NewSignal(false)
	caret := ui.NewSignal(0)

	// The hidden input covers the cells and takes every press, so a click on
	// any cell focuses the code; its own text draws nowhere (opacity 0).
	e.Children(func() {
		ti := ui.TextInputBase(value).MaxLength(n)
		updateCaret := func() {
			v := value.Peek()
			at, _ := ti.TextSelection()
			if at > len(v) {
				at = len(v)
			}
			c := len([]rune(v[:at]))
			if c > n-1 {
				c = n - 1
			}
			caret.Set(c)
		}
		ti.OnChange(updateCaret)
		in := ti.Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Opacity(0)).Label(title)
		if p.Disabled {
			in.Disabled(true)
		}
		in.OnFocus(func(inFocus bool) {
			focused.Set(!p.Disabled && inFocus)
			if inFocus {
				updateCaret()
			}
		})
		in.OnKey(func(ev ui.KeyEvent) bool {
			updateCaret()
			return false
		})

		blink := ui.Keyframes(blinkFrames, blinkOptions)
		for i := 0; i < n; i++ {
			if p.Separator > 0 && i == p.Separator {
				ui.Icon(dash).Style(
					s.FontSize(16),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
					s.Margin(0, 8, 0, 8),
				)
			}
			drawSlot(i, value, n, caret, focused, p, blink)
		}
	})
	return e
}

func drawSlot(i int, value *ui.Signal[string], n int, caret *ui.Signal[int], focused *ui.Signal[bool], p Props, blink *ui.Animated) {
	first := i == 0 || i == p.Separator
	last := i == n-1 || (p.Separator > 0 && i == p.Separator-1)
	isActive := func() bool { return focused.Get() && caret.Get() == i }

	attrs := []s.Attr{
		s.Width(36), s.Height(36), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return t.Background
		})),
		s.BorderColor(func() s.Color {
			active := isActive()
			return theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					return t.Destructive
				}
				if active {
					return t.Ring
				}
				return t.Input
			})
		}),
		s.BorderWidth(1, 1, 1, 1),
		s.Dynamic(func() s.Attr {
			if first || isActive() {
				return s.BorderWidth(1, 1, 1, 1)
			}
			return s.BorderWidth(1, 1, 1, 0)
		}),
		s.ZIndex(func() int {
			if isActive() {
				return 10
			}
			return 0
		}),
		s.Shadow(func() []s.BoxShadow {
			if !isActive() {
				return nil
			}
			ring := theme.Adaptive(func(t *theme.Tokens) s.Color {
				if p.Invalid {
					if t.Dark {
						return t.Destructive.Alpha(0.4)
					}
					return t.Destructive.Alpha(0.2)
				}
				return t.Ring.Alpha(0.5)
			})
			return []s.BoxShadow{{X: 0, Y: 0, Blur: 0, Spread: 3, Color: ring}}
		}),
	}
	switch {
	case first && last:
		attrs = append(attrs, s.Radius(6))
	case first:
		attrs = append(attrs, s.Radius(6, 0, 0, 6))
	case last:
		attrs = append(attrs, s.Radius(0, 6, 6, 0))
	}

	e := ui.Box().Style(attrs...)
	e.Children(func() {
		ui.Show(func() bool {
			return i < len([]rune(value.Get()))
		}, func() {
			ui.Text(func() string {
				chars := []rune(value.Get())
				if i < len(chars) {
					return string(chars[i])
				}
				return ""
			}).Style(
				s.SingleLine(true), s.FontSize(14),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
		}, func() {
			ui.Show(isActive, func() {
				ui.Box().Style(
					s.Width(1), s.Height(16),
					s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
					ui.LiveOpacity(blink),
				)
			})
		})
	})
}
