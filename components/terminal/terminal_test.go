package terminal

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTerminalCopyAndClear(t *testing.T) {
	cleared := false
	tt := ui.NewTester(func() {
		theme.Apply()
		Terminal("$ go test ./...\nPASS", Props{Title: "Shell", OnClear: func() { cleared = true }})
	}, 420, 220)
	if !tt.HasText("PASS") {
		t.Fatal("terminal output missing")
	}
	if err := tt.Click("Copy"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "$ go test ./...\nPASS" {
		t.Fatalf("clipboard=%q", tt.Clipboard())
	}
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if !cleared {
		t.Fatal("clear callback not called")
	}
}
