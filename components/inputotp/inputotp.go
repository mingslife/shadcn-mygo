// Package inputotp is the shadcn/ui Input OTP for MyGo: a row of cells
// editing a one-time code, built on MyGo's OneTimeCodeInput.
package inputotp

import (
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
	// Separators draws a dash after each listed cell count, splitting the
	// cells into more groups, as several InputOTPSeparator; it overrides
	// Separator.
	Separators []int
	// CellWidth and CellHeight size each cell; 0 uses 36×36. The 1.0 one-time
	// code field sizes its boxes by the font, so these are kept for API
	// compatibility.
	CellWidth, CellHeight float32
	// FontSize sizes the digits; 0 uses 20 (boxes about 36 DIPs).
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
	tk := theme.TokensOf()
	n := p.Length
	if n <= 0 {
		n = 6
	}
	title := p.Title
	if title == "" {
		title = "One-time code"
	}
	in := ui.OneTimeCodeInput(value)
	seps := p.separators()
	if len(seps) > 0 {
		var groups []int
		last := 0
		for _, sep := range seps {
			if sep > last {
				groups = append(groups, sep-last)
				last = sep
			}
		}
		if last < n {
			groups = append(groups, n-last)
		}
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
		fs = 20
	}
	in.Style(
		s.Gap(0),
		s.Radius(6),
		s.FontSize(fs),
		s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
	).Label(title).FocusRing(false)
	if p.Disabled {
		in.Disabled(true)
	}
	if p.Invalid {
		in.Invalid(true)
	}
	_ = tk
	return in.Element
}
