package chat

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestChatLayout(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		Chat(Props{Height: 300, Width: 400}, func() {
			Header(func() { ui.Text("Assistant") })
			Body(func() { ui.Text("Hello!") })
			Footer(func() { ui.Text("Composer") })
		})
	}, 420, 320)
	if !tt.HasText("Assistant") || !tt.HasText("Hello!") || !tt.HasText("Composer") {
		t.Fatal("chat sections missing")
	}
}
