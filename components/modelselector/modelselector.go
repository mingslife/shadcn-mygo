// Package modelselector is the shadcn/ui AI Elements Model Selector component
// for MyGo: a searchable popover picker for selecting an AI model by provider.
package modelselector

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/badge"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/input"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Model struct {
	ID       string
	Name     string
	Provider string
}

type Props struct {
	Models      []Model
	Placeholder string
	Width       float32
}

// ModelSelector renders a trigger button and searchable model list popover.
func ModelSelector(selected *ui.Signal[string], open *ui.Signal[bool], p Props) ui.Element {
	if selected == nil {
		selected = ui.NewSignal("")
	}
	if open == nil {
		open = ui.NewSignal(false)
	}
	query := ui.NewSignal("")
	w := p.Width
	if w <= 0 {
		w = 260
	}
	labelFor := func(id string) string {
		for _, m := range p.Models {
			if m.ID == id {
				return m.Name
			}
		}
		if p.Placeholder != "" {
			return p.Placeholder
		}
		return "Select model"
	}

	wrap := ui.Box()
	wrap.Children(func() {
		trigger := btn.Button("", btn.ButtonProps{Variant: btn.Outline, Size: btn.SizeSM}).OnClick(func() {
			open.Set(!open.Peek())
		})
		trigger.Children(func() {
			ui.Dynamic(func() {
				ui.Text(labelFor(selected.Get())).Style(s.FontSize(13), s.SingleLine(true))
			})
		})

		popover.Popover(trigger, open, popover.Props{Width: w, Padding: 8}, func() {
			ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
				input.Input(query, input.Props{Placeholder: "Search models..."})
				ui.Dynamic(func() {
					q := strings.ToLower(strings.TrimSpace(query.Get()))
					cur := selected.Get()
					found := false
					ui.Column().Style(s.Gap(2), s.Width(s.Fill)).Children(func() {
						for _, m := range p.Models {
							m := m
							if q != "" && !strings.Contains(strings.ToLower(m.Name+" "+m.Provider+" "+m.ID), q) {
								continue
							}
							found = true
							bg := s.Transparent
							if cur == m.ID {
								bg = theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent })
							}
							row := ui.Row().Style(
								s.Align(s.Center), s.Gap(6), s.Padding(6, 8), s.Radius(6),
								s.Cursor(s.CursorPointer), s.Width(s.Fill), s.Background(bg),
								s.Hover(s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Accent }))),
							).FocusRing(false)
							row.Children(func() {
								ui.Text(m.Name).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
								if m.Provider != "" {
									badge.Badge(m.Provider, badge.Props{Variant: badge.Secondary})
								}
							})
							row.OnClick(func() {
								selected.Set(m.ID)
								open.Set(false)
							})
						}
						if !found {
							ui.Text("No models found.").Style(s.FontSize(12), s.Padding(6, 8), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
						}
					})
				})
			})
		})
	})
	return wrap
}
