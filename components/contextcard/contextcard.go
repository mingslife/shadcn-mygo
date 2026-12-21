// Package contextcard is the shadcn/ui AI Elements Context component for MyGo:
// a token-usage indicator button with a popover detailing context window usage.
package contextcard

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/components/popover"
	"github.com/mingslife/shadcn-mygo/components/progress"
	"github.com/mingslife/shadcn-mygo/theme"
)

type Usage struct {
	UsedTokens      int
	MaxTokens       int
	InputTokens     int
	OutputTokens    int
	ReasoningTokens int
	CachedTokens    int
	EstimatedCost   string
}

func formatTokens(n int) string {
	if n >= 1_000_000 {
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	}
	if n >= 1_000 {
		return fmt.Sprintf("%.1fk", float64(n)/1_000)
	}
	return fmt.Sprintf("%d", n)
}

// Context renders a compact context-window usage trigger and detail popover.
func Context(open *ui.Signal[bool], u Usage) ui.Element {
	if open == nil {
		open = ui.NewSignal(false)
	}
	ratio := 0.0
	if u.MaxTokens > 0 {
		ratio = min(1.0, float64(u.UsedTokens)/float64(u.MaxTokens))
	}
	pct := fmt.Sprintf("%.0f%%", ratio*100)
	trigger := btn.Button(pct+" · "+formatTokens(u.UsedTokens)+"/"+formatTokens(u.MaxTokens), btn.ButtonProps{
		Variant: btn.Outline,
		Size:    btn.SizeXS,
	}).OnClick(func() {
		open.Set(!open.Peek())
	})

	popover.Popover(trigger, open, popover.Props{Width: 240, Padding: 12}, func() {
		ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text("Context Window").Style(s.FontSize(13), s.FontWeight(600), s.Grow(1), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
				ui.Text(pct).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
			})
			progress.Progress(ratio * 100)
			statRow("Input", formatTokens(u.InputTokens))
			statRow("Output", formatTokens(u.OutputTokens))
			if u.ReasoningTokens > 0 {
				statRow("Reasoning", formatTokens(u.ReasoningTokens))
			}
			if u.CachedTokens > 0 {
				statRow("Cache", formatTokens(u.CachedTokens))
			}
			if u.EstimatedCost != "" {
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Border })))
				statRow("Total cost", u.EstimatedCost)
			}
		})
	})
	return trigger
}

func statRow(label, val string) {
	ui.Row().Style(s.Align(s.Center), s.Width(s.Fill)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.Grow(1), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.MutedForeground })))
		ui.Text(val).Style(s.FontSize(12), s.Font("monospace"), s.TextColor(theme.Adaptive(func(t *theme.Tokens) s.Color { return t.Foreground })))
	})
}
