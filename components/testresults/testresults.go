// Package testresults is the shadcn/ui AI Elements Test Results component for
// MyGo: a summary bar, progress indicator, and collapsible test suites/cases.
package testresults

import (
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	"github.com/mingslife/shadcn-mygo/components/progress"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Status int

const (
	Passed Status = iota
	Failed
	Skipped
)

type Case struct {
	Name     string
	Status   Status
	Duration string
	Error    string
}

type Suite struct {
	Name  string
	Open  *ui.Signal[bool]
	Cases []Case
}

// TestResults renders the test summary bar and all suites.
func TestResults(suites []Suite) ui.Element {
	var passed, failed, skipped int
	for _, su := range suites {
		for _, tc := range su.Cases {
			switch tc.Status {
			case Passed:
				passed++
			case Failed:
				failed++
			default:
				skipped++
			}
		}
	}
	total := passed + failed + skipped
	ratio := 0.0
	if total > 0 {
		ratio = float64(passed) / float64(total)
	}
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Gap(12), s.Padding(14, 16), s.Width(s.Fill),
		s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Card })),
	)
	e.Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text("Test Results").Style(s.FontSize(14), s.FontWeight(600), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
			badge.Badge(strconv.Itoa(passed)+" passed", badge.Props{Variant: badge.Secondary})
			if failed > 0 {
				badge.Badge(strconv.Itoa(failed)+" failed", badge.Props{Variant: badge.Destructive})
			}
			if skipped > 0 {
				badge.Badge(strconv.Itoa(skipped)+" skipped", badge.Props{Variant: badge.Outline})
			}
		})
		progress.Progress(ratio * 100)
		for _, su := range suites {
			su := su
			open := su.Open
			if open == nil {
				open = ui.NewSignal(true)
			}
			ui.Column().Style(s.Gap(4), s.Width(s.Fill)).Children(func() {
				hdr := ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer)).FocusRing(false)
				hdr.Children(func() {
					ui.Text(su.Name).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
				})
				hdr.OnClick(func() { open.Set(!open.Peek()) })
				ui.Show(open, func() {
					ui.Column().Style(s.Gap(4), s.PaddingStart(12), s.Width(s.Fill)).Children(func() {
						for _, tc := range su.Cases {
							mark, fg := "✓", theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })
							if tc.Status == Failed {
								mark, fg = "✗", theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })
							} else if tc.Status == Skipped {
								mark, fg = "○", theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })
							}
							ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
								ui.Text(mark).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(fg))
								ui.Text(tc.Name).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
								if tc.Duration != "" {
									ui.Text(tc.Duration).Style(s.FontSize(12), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
								}
							})
							if tc.Error != "" {
								ui.Text(tc.Error).Style(s.FontSize(12), s.PaddingStart(20), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })))
							}
						}
					})
				})
			})
		}
	})
	return e
}
