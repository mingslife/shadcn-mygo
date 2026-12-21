// Package confirmation is the shadcn/ui AI Elements Confirmation component
// for MyGo: an approval banner for tool calls with Pending, Approved, and Rejected states.
package confirmation

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

type State int

const (
	Pending State = iota
	Approved
	Rejected
)

type Props struct {
	Title       string
	Description string
	OnApprove   func()
	OnReject    func()
}

// Confirmation renders a stateful tool-execution approval card.
func Confirmation(state *ui.Signal[State], p Props) ui.Element {
	if state == nil {
		state = ui.NewSignal(Pending)
	}
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Gap(10), s.Padding(14, 16), s.Width(s.Fill),
		s.Radius(tk.Radius), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Card })),
	)
	e.Children(func() {
		if p.Title != "" {
			ui.Text(p.Title).Style(
				s.FontSize(14), s.FontWeight(600),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })),
			)
		}
		if p.Description != "" {
			ui.Text(p.Description).Style(
				s.FontSize(13),
				s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })),
			)
		}
		ui.Dynamic(func() {
			switch state.Get() {
			case Approved:
				ui.Text("Approved").Style(
					s.FontSize(13), s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Primary })),
				)
			case Rejected:
				ui.Text("Rejected").Style(
					s.FontSize(13), s.FontWeight(500),
					s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Destructive })),
				)
			default:
				ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Width(s.Fill)).Children(func() {
					btn.Button("Reject", btn.ButtonProps{Variant: btn.Outline, Size: btn.SizeSM}).OnClick(func() {
						state.Set(Rejected)
						if p.OnReject != nil {
							p.OnReject()
						}
					})
					btn.Button("Approve", btn.ButtonProps{Size: btn.SizeSM}).OnClick(func() {
						state.Set(Approved)
						if p.OnApprove != nil {
							p.OnApprove()
						}
					})
				})
			}
		})
	})
	return e
}
