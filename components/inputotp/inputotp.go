// Package inputotp is the shadcn/ui Input OTP for MyGo: a row of joined
// one-character cells over a single hidden input, which takes the typing,
// pasting and editing for the whole code.
package inputotp

import (
	"strings"
	"time"
	"unicode/utf16"

	"github.com/egoist/mygo/style"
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
	// Separators draws a dash after each listed cell count, splitting the
	// cells into more groups, as several InputOTPSeparator; it overrides
	// Separator.
	Separators []int
	// CellWidth and CellHeight size each cell; 0 uses 36×36.
	CellWidth, CellHeight float32
	// FontSize sizes the digits; 0 uses 14.
	FontSize float32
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

// separators selects the separator positions, with Separators taking precedence.
func (p Props) separators() []int {
	if len(p.Separators) > 0 {
		return p.Separators
	}
	if p.Separator > 0 {
		return []int{p.Separator}
	}
	return nil
}

func (p Props) hasSep(seps []int, i int) bool {
	if i <= 0 {
		return false
	}
	for _, s := range seps {
		if s == i {
			return true
		}
	}
	return false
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

	rowAttrs := []style.Attr{
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(0),
		style.NoShrink(true),
	}
	if p.Disabled {
		rowAttrs = append(rowAttrs, style.Opacity(0.5))
	}
	e := ui.Row().Style(rowAttrs...).Label(title)

	// Drop what the filter refuses, as the pattern of input-otp does.
	if p.Filter != nil {
		ui.Watch(value.Get, func(cur, _ string) {
			clean := strings.Map(func(r rune) rune {
				if p.Filter(r) {
					return r
				}
				return -1
			}, cur)
			if clean != cur {
				value.Set(clean)
			}
		})
	}

	focusedSig := ui.NewSignal(false)
	caretSig := ui.NewSignal(0)

	// The hidden input covers the cells and takes every press, so a click on
	// any cell focuses the code; its own text draws nowhere (opacity 0).
	e.Children(func() {
		in := ui.TextInputBase(value).MaxLength(n)
		in.Label(title).Style(
			style.Position(style.Absolute),
			style.Left(0),
			style.Top(0),
			style.Right(0),
			style.Bottom(0),
			style.Opacity(0),
		)
		updateCaret := func() {
			_, end := in.TextSelection()
			if end > n-1 {
				end = n - 1
			}
			if end < 0 {
				end = 0
			}
			caretSig.Set(end)
		}
		in.OnFocus(func(f bool) {
			focusedSig.Set(!p.Disabled && f)
			if f {
				updateCaret()
			}
		})
		in.OnChange(func() {
			updateCaret()
		})
		if p.Filter != nil {
			in.OnPaste(func(text string) bool {
				filtered := strings.Map(func(r rune) rune {
					if p.Filter(r) {
						return r
					}
					return -1
				}, text)
				start, end := in.TextSelection()
				runes := []rune(value.Peek())
				start, end = min(start, len(runes)), min(end, len(runes))
				remaining := n - len(utf16.Encode(runes[:start])) - len(utf16.Encode(runes[end:]))
				var insert strings.Builder
				for _, r := range filtered {
					size := 1
					if r > 0xffff {
						size = 2
					}
					if remaining < size {
						break
					}
					insert.WriteRune(r)
					remaining -= size
				}
				if insert.Len() > 0 {
					in.ReplaceText(start, end, insert.String())
					updateCaret()
				}
				return true
			})
		}
		if p.Disabled {
			in.Disabled(true)
		}
		seps := p.separators()
		for i := 0; i < n; i++ {
			if p.hasSep(seps, i) {
				ui.Icon(dash).Style(
					style.FontSize(16),
					style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
					style.Margin(0, 8, 0, 8),
				)
			}
			drawSlot(i, value, n, caretSig, focusedSig, p, seps)
		}
	})
	return e
}

func drawSlot(i int, value *ui.Signal[string], n int, caretSig *ui.Signal[int], focusedSig *ui.Signal[bool], p Props, seps []int) {
	c := ui.Current()
	first := i == 0 || p.hasSep(seps, i)
	last := i == n-1 || p.hasSep(seps, i+1)
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		first, last = last, first
	}
	cw, ch := p.CellWidth, p.CellHeight
	if cw <= 0 {
		cw = 36
	}
	if ch <= 0 {
		ch = 36
	}
	fs := p.FontSize
	if fs <= 0 {
		fs = 14
	}
	isActive := func() bool {
		if !focusedSig.Get() {
			return false
		}
		caret := caretSig.Get()
		runes := []rune(value.Get())
		if caret == 0 && len(runes) > 0 && len(runes) < n {
			caret = len(runes)
		}
		if caret > n-1 {
			caret = n - 1
		}
		return i == caret
	}

	attrs := []style.Attr{
		style.Width(cw),
		style.Height(ch),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.NoShrink(true),
		style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color {
			if t.Dark {
				return theme.Over(t.Background, t.Input.Alpha(0.3))
			}
			return t.Background
		})),
		style.Dynamic(func() style.Attr {
			active := isActive()
			border := theme.Adaptive(func(t *theme.Tokens) style.Color {
				if p.Invalid {
					return t.Destructive
				}
				if active {
					return t.Ring
				}
				return t.Input
			})
			var list []style.Attr
			if first || active {
				list = append(list, style.BorderWidth(1), style.BorderColor(border))
			} else {
				list = append(list, style.BorderWidth(1, 1, 1, 0), style.BorderColor(border))
			}
			if active {
				ring := theme.Adaptive(func(t *theme.Tokens) style.Color {
					if p.Invalid {
						if t.Dark {
							return t.Destructive.Alpha(0.4)
						}
						return t.Destructive.Alpha(0.2)
					}
					return t.Ring.Alpha(0.5)
				})
				list = append(list, style.ZIndex(10), style.Shadow(style.BoxShadow{Spread: 3, Color: ring}))
			}
			return style.Of(list...)
		}),
	}
	switch {
	case first && last:
		attrs = append(attrs, style.Radius(6))
	case first:
		attrs = append(attrs, style.Radius(6, 0, 0, 6))
	case last:
		attrs = append(attrs, style.Radius(0, 6, 6, 0))
	}

	e := ui.Box().Style(attrs...)
	e.Children(func() {
		ui.Show(func() bool { return i < len([]rune(value.Get())) }, func() {
			ui.Text(func() string {
				chars := []rune(value.Get())
				if i < len(chars) {
					return string(chars[i])
				}
				return ""
			}).Style(
				style.SingleLine(true),
				style.FontSize(fs),
				style.TextColor(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
			)
		})
		ui.Show(func() bool { return i >= len([]rune(value.Get())) && isActive() }, func() {
			blink := ui.Keyframes(blinkFrames, blinkOptions)
			ui.Box().Style(
				style.Width(1),
				style.Height(16),
				style.Background(theme.Adaptive(func(t *theme.Tokens) style.Color { return t.Foreground })),
				style.Opacity(blink.Get),
			)
		})
	})
}
