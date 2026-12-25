// Package inputotp is the shadcn/ui Input OTP for MyGo: a row of cells
// editing a one-time code, built on MyGo's OneTimeCodeInput.
package inputotp

import (
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/direction"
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
	// CellWidth and CellHeight size each cell; 0 uses 32×32.
	CellWidth, CellHeight float32
	// FontSize sizes the digits; 0 uses 14.
	FontSize float32
	// Disabled fades the cells to 50% and stops the input responding.
	Disabled bool
	// Invalid borders the cells with the destructive color, as aria-invalid.
	Invalid bool
	// Filter keeps only the runes it accepts, as the pattern of input-otp
	// does; nil keeps letters and digits.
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

// groups turns the selected separator positions into the cell counts between
// them, ending with the cells after the last one.
func (p Props) groups(n int) []int {
	seps := p.separators()
	var out []int
	last := 0
	for _, sep := range seps {
		if sep > last && sep < n {
			out = append(out, sep-last)
			last = sep
		}
	}
	if last < n {
		out = append(out, n-last)
	}
	return out
}

// Digits accepts 0-9 only, as the digits pattern of the docs' demo.
func Digits(r rune) bool { return r >= '0' && r <= '9' }

// Input draws the cells editing value. The active cell rings and blinks a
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
	tk := theme.TokensOf()
	bg := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if t.Dark {
			return t.Input.Alpha(0.3)
		}
		return s.Transparent
	})
	line := tk.Input
	focus := theme.Adaptive(func(t *theme.Tokens) s.Color {
		if !p.Invalid {
			return t.Ring.Alpha(0.5)
		}
		if t.Dark {
			return t.Destructive.Alpha(0.4)
		}
		return t.Destructive.Alpha(0.2)
	})
	if p.Invalid {
		line = tk.Destructive
	}
	// Native cells have four identical corners. Paint the active outline
	// separately, keeping native text, selection and blinking caret.
	ctx := ui.Current()
	frame := ui.Themed(func() *ui.Theme {
		local := *ctx.Theme()
		local.Surface = s.Transparent
		local.Accent = s.Transparent
		local.Danger = s.Transparent
		local.Focus = s.Transparent
		return &local
	}).Style(s.Background(s.Transparent), s.Align(s.Start))
	var in *ui.OneTimeCodeElement
	frame.Children(func() { in = ui.OneTimeCodeInput(value) })
	groups := p.groups(n)
	if len(groups) > 1 {
		in.Groups(groups...)
	} else {
		in.Length(n)
	}
	if p.Filter != nil {
		in.Accept(func(r rune) (rune, bool) {
			if p.Filter(r) {
				return r, true
			}
			return 0, false
		})
	} else {
		in.Alphanumeric()
	}
	fs := p.FontSize
	if fs <= 0 {
		fs = 14
	}
	width, height := p.CellWidth, p.CellHeight
	if width <= 0 {
		width = 32
	}
	if height <= 0 {
		height = 32
	}
	separators := len(groups) - 1
	const separatorWidth = 8
	totalWidth := float32(n)*width + float32(separators)*separatorWidth
	radius := min(tk.Radius-2, width/2, height/2)
	clearBorder := s.BorderColor(s.RGBA(0, 0, 0, 0))
	in.Style(
		s.Gap(0),
		s.Radius(radius),
		clearBorder, s.Hover(clearBorder), s.Invalid(clearBorder),
		s.Width(totalWidth),
		s.Height(height),
		s.FontSize(fs),
		s.TextColor(tk.Foreground),
	).Label(title).FocusRing(false)
	rtl := direction.RTL()
	if rtl {
		// OneTimeCodeInput forces LTR. Mirror its hit testing, selection,
		// caret and ring, but paint upright glyphs on the unscaled frame.
		in.Style(s.ScaleX(-1), s.TextColor(s.Transparent))
		frame.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			x := r.X + r.W
			text := value.Peek()
			for _, count := range groups {
				for range count {
					if text == "" {
						return
					}
					_, size := utf8.DecodeRuneInString(text)
					glyph := ctx.ShapeText(text[:size], s.FontSize(fs), 0)
					text = text[size:]
					x -= width
					pt.Text(glyph, x+(width-glyph.Width)/2, r.Y+(r.H-glyph.Height)/2, tk.Foreground)
				}
				x -= separatorWidth
			}
		})
	}
	if p.Disabled {
		in.Disabled(true).DimDisabled(false)
		frame.Style(s.Opacity(0.5))
	}
	if p.Invalid {
		in.Invalid(true)
	}
	frame.Style(s.Width(totalWidth), s.Height(height), s.NoShrink(true))
	// The native OTP editor doesn't expose its caret index. Mirror slot
	// navigation for the focus ring.
	last := func() int { return min(n-1, utf8.RuneCountInString(value.Peek())) }
	active := last()
	clickedLast := false
	in.OnPointer(func(e ui.PointerEvent) {
		if e.Kind == ui.PointerMove {
			clickedLast = false
		}
		if e.Kind != ui.PointerPress {
			return
		}
		x, index := e.X, 0
		for _, count := range groups {
			if x < float32(count)*width {
				break
			}
			x -= float32(count)*width + separatorWidth
			index += count
		}
		slot := index + max(0, int(x/width))
		active = min(last(), slot)
		clickedLast = slot == utf8.RuneCountInString(value.Peek())-1
		in.Repaint()
	})
	in.OnKey(func(e ui.KeyEvent) bool {
		// A click puts the native caret BEFORE the digit. Remove the
		// clicked final digit once, leaving the caret at the new end.
		removeLast := clickedLast && e.Key == ui.KeyBackspace && e.Mods == 0
		clickedLast = false
		if removeLast {
			code := value.Peek()
			_, size := utf8.DecodeLastRuneInString(code)
			value.Set(code[:len(code)-size])
			return true
		}
		switch e.Key {
		case ui.KeyLeft:
			active = max(0, active-1)
		case ui.KeyRight:
			active = min(last(), active+1)
		case ui.KeyHome:
			active = 0
		case ui.KeyEnd:
			active = last()
		}
		in.Repaint()
		return false
	})
	ui.Watch(value.Get, func(next, prev string) {
		if rtl {
			frame.Repaint()
		}
		clickedLast = false
		a, b := []rune(next), []rune(prev)
		// The OTP editor overwrites occupied slots. Growing the code moves
		// the caret to its end, even when the appended digits repeat.
		if len(a) <= len(b) {
			for len(a) > active && a[len(a)-1] == b[len(b)-1] {
				a, b = a[:len(a)-1], b[:len(b)-1]
			}
		}
		active = min(len(a), n-1)
		in.Repaint()
	})
	in.OnFocus(func(on bool) {
		if !on {
			clickedLast = false
			active = last()
		}
		in.Repaint()
	})
	frame.Draw(func(pt *ui.Painter, r ui.Rect) {
		cell := max(0, r.W-float32(separators)*separatorWidth) / float32(n)
		x := r.X
		for _, count := range groups {
			box := ui.Rect{X: x, Y: r.Y, W: float32(count) * cell, H: r.H}
			if rtl {
				box.X = r.X + r.W - (x - r.X) - box.W
			}
			if p.Invalid {
				pt.Border(ui.Rect{X: box.X - 3, Y: r.Y - 3, W: box.W + 6, H: r.H + 6}, focus, 3, radius+3)
			}
			pt.Fill(box, bg, radius)
			for i := 1; i < count; i++ {
				join := box.X + float32(i)*cell
				pt.Fill(ui.Rect{X: join - 1, Y: r.Y + 1, W: 1, H: r.H - 2}, line, 0)
			}
			pt.Border(box, line, 1, radius)
			x += box.W + separatorWidth
		}
	})
	in.DrawOver(func(pt *ui.Painter, r ui.Rect) {
		if !in.Focused() || p.Disabled {
			return
		}
		x, i := r.X, active
		for _, count := range groups {
			if i < count {
				box := ui.Rect{X: x + float32(i)*width, Y: r.Y, W: width, H: r.H}
				border := tk.Ring
				if p.Invalid {
					border = tk.Destructive
				}
				drawActive(pt, box, i == 0, i == count-1, radius, border, focus)
				return
			}
			x += float32(count)*width + separatorWidth
			i -= count
		}
	})
	return in.Element
}

func drawActive(pt *ui.Painter, box ui.Rect, first, last bool, radius float32, border, ring s.Color) {
	outer := ui.Rect{X: box.X - 3, Y: box.Y - 3, W: box.W + 6, H: box.H + 6}
	for side, rounded := range [2]bool{first, last} {
		half := outer
		half.W /= 2
		half.X += float32(side) * half.W
		pt.Clip(half, 0, func() {
			var innerRadius, outerRadius float32
			if rounded {
				innerRadius, outerRadius = radius, radius+3
			}
			pt.Border(outer, ring, 3, outerRadius)
			pt.Border(box, border, 1, innerRadius)
		})
	}
}
