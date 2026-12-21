package inlinecitation

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestInlineCitationCard(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		InlineCitation(open, "", []Source{
			{Title: "go.dev", URL: "https://go.dev", Description: "Official Go docs", Quote: "Build simple, secure, scalable systems."},
			{Title: "mygo", URL: "https://github.com/egoist/mygo"},
		})
	}, 420, 200)
	if !tt.HasText("go.dev +1") || !tt.HasText("Official Go docs") {
		t.Fatal("inline citation badge or card missing")
	}
}
