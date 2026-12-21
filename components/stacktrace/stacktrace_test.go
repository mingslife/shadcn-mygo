package stacktrace

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestStackTraceRenders(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		StackTrace(open, Props{
			ErrorType: "PanicError",
			Message:   "nil pointer dereference",
			Frames: []Frame{
				{Function: "main.handler", File: "main.go", Line: 42},
				{Function: "runtime.gopanic", File: "runtime/panic.go", Line: 770, Internal: true},
			},
		})
	}, 480, 180)
	if !tt.HasText("nil pointer dereference") || !tt.HasText("at main.handler") {
		t.Fatal("stacktrace frames missing")
	}
}
