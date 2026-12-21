package promptinput

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestPromptInputSubmit(t *testing.T) {
	val := ui.NewSignal("Hello AI")
	got := ""
	tt := ui.NewTester(func() {
		theme.Apply()
		PromptInput(val, Props{OnSubmit: func(s string) { got = s }})
	}, 420, 180)
	if err := tt.Click("Send"); err != nil {
		t.Fatal(err)
	}
	if got != "Hello AI" {
		t.Fatalf("submitted=%q, want Hello AI", got)
	}
}
