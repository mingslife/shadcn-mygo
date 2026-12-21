// Package promptinput is the shadcn/ui AI Elements Prompt Input component for
// MyGo: a rounded composer card with multiline textarea, toolbar slot, and submit/stop button.
package promptinput

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/textarea"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Props struct {
	Placeholder string
	Streaming   bool
	Disabled    bool
	OnSubmit    func(text string)
	OnStop      func()
	Toolbar     func()
}

var (
	sendIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 7-7 7 7"/><path d="M12 19V5"/></svg>`))
	stopIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor"><rect width="12" height="12" x="6" y="6" rx="2"/></svg>`))
)

// PromptInput renders the AI prompt composer bound to value.
func PromptInput(value *ui.Signal[string], p Props) ui.Element {
	if value == nil {
		value = ui.NewSignal("")
	}
	ph := p.Placeholder
	if ph == "" {
		ph = "Ask anything..."
	}
	tk := theme.TokensOf()
	e := ui.Column().Style(
		s.Gap(8), s.Padding(10, 12), s.Width(s.Fill),
		s.Radius(tk.Radius+4), s.BorderWidth(1),
		s.BorderColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })),
		s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Background })),
	)
	e.Children(func() {
		textarea.Textarea(value, textarea.Props{
			Placeholder: ph,
			Disabled:    p.Disabled,
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
			if p.Toolbar != nil {
				p.Toolbar()
			}
			ui.Box().Style(s.Grow(1))
			if p.Streaming {
				btn.Button("Stop", btn.ButtonProps{Variant: btn.Secondary, Size: btn.SizeSM, Icon: stopIcon}).OnClick(func() {
					if p.OnStop != nil {
						p.OnStop()
					}
				})
			} else {
				btn.Button("Send", btn.ButtonProps{Size: btn.SizeSM, Icon: sendIcon, Disabled: p.Disabled}).OnClick(func() {
					text := value.Peek()
					if p.OnSubmit != nil && text != "" {
						p.OnSubmit(text)
					}
				})
			}
		})
	})
	return e
}
