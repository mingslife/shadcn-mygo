// Package spinner is the shadcn/ui Spinner for MyGo: a rotating arc showing
// a loading state, sized by FontSize on the returned element (16 default).
package spinner

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var arc = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>`))

// Spinner draws the rotating arc in the muted color, as an svg inheriting
// its context's text color; set TextColor to override it.
func Spinner() ui.Element {
	return With(arc)
}

// With is Spinner turning icon instead of the default arc: replace the
// glyph to customize the loading indicator, as editing Spinner's icon.
func With(icon *ui.SVG) ui.Element {
	tk := theme.TokensOf()
	// One linear turn a second, forever, as CSS animate-spin.
	spin := ui.Loop(time.Second, ui.Linear)
	return ui.Icon(icon).Style(
		s.FontSize(16),
		s.TextColor(tk.MutedForeground),
		s.Rotate(func() float32 { return 360 * spin.Get() }),
	).Role(ui.RoleStatus).Label("Loading")
}
