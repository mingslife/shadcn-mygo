// Package inputotp is the shadcn/ui Input OTP for MyGo: a row of joined
// one-character cells over a single hidden input, which takes the typing,
// pasting and editing for the whole code.
package inputotp

import (
	"strings"
	"time"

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

// Input draws the cells editing *value; the active cell rings and blinks a
// caret while the input has the focus.
func Input(c *ui.Context, value *string, p Props) ui.Element {
	tk := theme.TokensOf(c)
	n := p.Length
	if n <= 0 {
		n = 6
	}
	title := p.Title
	if title == "" {
		title = "One-time code"
	}
	e := ui.Row(c).Center().Gap(0).Shrink(0).Label(title)
	if p.Disabled {
		e.Opacity(0.5)
	}
	// Drop what the filter refuses, as the pattern of input-otp does: the
	// value never holds it, not even for the frame of a paste.
	if p.Filter != nil {
		prev := ui.Local(e, "prev", func() string { return *value })
		if *value != *prev {
			clean := strings.Map(func(r rune) rune {
				if p.Filter(r) {
					return r
				}
				return -1
			}, *value)
			if clean != *value {
				*value = clean
				c.Invalidate()
			}
			*prev = *value
		}
	}
	// The hidden input covers the cells and takes every press, so a click on
	// any cell focuses the code; its own text draws nowhere (opacity 0).
	e.Children(func() {
		in := ui.TextInputBase(c, value).MaxLength(n).Label(title).
			Absolute().Left(0).Top(0).Right(0).Bottom(0).Opacity(0)
		if p.Disabled {
			in.Disabled(true)
		}
		focused := !p.Disabled && in.Focused()
		caret := 0
		if focused {
			at, _ := in.TextSelection()
			caret = len([]rune((*value)[:at]))
			if caret > n-1 {
				caret = n - 1
			}
		}
		chars := []rune(*value)
		for i := 0; i < n; i++ {
			if p.Separator > 0 && i == p.Separator {
				ui.Icon(c, dash).FontSize(16).TextColor(tk.Foreground).MarginX(8)
			}
			drawSlot(c, i, chars, n, caret, focused, p, tk)
		}
	})
	return e
}

func drawSlot(c *ui.Context, i int, chars []rune, n, caret int, focused bool, p Props, tk *theme.Tokens) {
	first := i == 0 || i == p.Separator
	last := i == n-1 || (p.Separator > 0 && i == p.Separator-1)
	active := focused && i == caret
	border := tk.Input
	ring := tk.Ring.Alpha(0.5)
	if p.Invalid {
		border = tk.Destructive
		ring = tk.Destructive.Alpha(0.2)
		if tk.Dark {
			ring = tk.Destructive.Alpha(0.4)
		}
	}
	if active {
		border = tk.Ring
		if p.Invalid {
			border = tk.Destructive
		}
	}
	e := ui.Box(c).Size(36, 36).Center().Shrink(0).Background(tk.Background)
	if tk.Dark {
		e.Background(theme.Over(tk.Background, tk.Input.Alpha(0.3)))
	}
	switch {
	case first && last:
		e.Radius(6)
	case first:
		e.Radius(6, 0, 0, 6)
	case last:
		e.Radius(0, 6, 6, 0)
	}
	if first || active {
		e.Border(1, border)
	} else {
		e.BorderWidth(1, 1, 1, 0).BorderColor(border)
	}
	if active {
		// The ring draws over the neighbors' borders, as z-10 does.
		e.ZIndex(10)
		e.Draw(func(pt *ui.Painter, r ui.Rect) {
			pt.Stroke(ui.Rect{X: r.X - 1.5, Y: r.Y - 1.5, W: r.W + 3, H: r.H + 3}, ring, 7, 3)
		})
	}
	e.Children(func() {
		if i < len(chars) {
			ui.Text(c, string(chars[i])).SingleLine().FontSize(14).
				TextColor(tk.Foreground)
		} else if active {
			bar := ui.Box(c).Size(1, 16).Background(tk.Foreground)
			bar.Opacity(bar.Keyframes("caret", blinkFrames, blinkOptions))
		}
	})
}
