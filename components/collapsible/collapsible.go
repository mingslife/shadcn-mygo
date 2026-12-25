// Package collapsible is the shadcn/ui Collapsible for MyGo: a trigger
// that shows or hides a panel, bound to the caller's open signal. New gives
// the parts to compose freely — style the Trigger as any button and place
// the Content wherever the panel belongs, as CollapsibleTrigger's render
// prop and CollapsibleContent do.
package collapsible

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var chevron = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>`))

var chevronMotion = ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(0.4, 0, 0.2, 1)}

// Parts are the pieces of one collapsible: the Trigger button, the
// Content panel and the animated Progress between closed and open.
type Parts struct {
	p        *ui.CollapsibleParts
	progress *ui.Animated
}

// New creates a collapsible open while open is true. The Trigger builds where
// New is called — style it with button.StyleButton, as the docs'
// CollapsibleTrigger render={<Button/>}; Content builds the panel wherever it
// is called, showing while open.
func New(open *ui.Signal[bool]) Parts {
	prog := ui.AnimateTo(func() float32 {
		if open.Get() {
			return 1
		}
		return 0
	}, chevronMotion)
	return Parts{p: ui.CollapsibleBase(open), progress: prog}
}

// Trigger is the disclosure button: a click, Enter or Space toggles the open
// signal. Give it the look of a button and children.
func (p Parts) Trigger() ui.Element { return p.p.Trigger }

// Content builds fn in the panel while it is open; style gives the panel
// attributes, applied before its children.
func (p Parts) Content(fn func(), style ...s.Attr) {
	p.p.Panel(func(panel ui.Element) {
		if len(style) > 0 {
			panel.Style(style...)
		}
		panel.Children(fn)
	})
}

// Progress is how far the panel is open, 0 closed to 1 open: turn a chevron
// from it. Read it in a binding or drawing; the value follows open.
func (p Parts) Progress() float32 { return p.progress.Get() }

// Collapsible draws the simple disclosure: a label row with a chevron that
// turns as the panel opens, and the content below while open is true.
func Collapsible(open *ui.Signal[bool], label string, content func()) {
	p := New(open)
	p.Trigger().Style(s.Cursor(s.CursorPointer))
	p.Trigger().Children(func() {
		row := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(8), s.Width(s.Fill))
		row.Children(func() {
			ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.FontSize(14), s.FontWeight(500),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
			ui.Icon(chevron).Style(
				s.FontSize(16),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
				ui.LivePose(func() s.Transform { return s.Transform{Rotate: 180 * p.progress.Get()} }),
			)
		})
	})
	p.Content(content)
}
