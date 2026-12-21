package confirmation

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestConfirmationApprove(t *testing.T) {
	st := ui.NewSignal(Pending)
	tt := ui.NewTester(func() {
		theme.Apply()
		Confirmation(st, Props{
			Title:       "Run shell command",
			Description: "go test ./...",
		})
	}, 420, 140)
	if err := tt.Click("Approve"); err != nil {
		t.Fatal(err)
	}
	if st.Get() != Approved || !tt.HasText("Approved") {
		t.Fatalf("state=%v, want Approved", st.Get())
	}
}
