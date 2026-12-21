package queue

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestQueueSection(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Queue(func() {
			Section(open, "Queued", 2, func() {
				Item("Build project", "go build ./...", false)
				Item("Run tests", "go test ./...", true)
			})
		})
	}, 400, 160)
	if !tt.HasText("Queued (2)") || !tt.HasText("Build project") {
		t.Fatal("queue items missing")
	}
}
