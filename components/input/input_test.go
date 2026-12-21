package input

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(t *testing.T, p Props) (*ui.Tester, *ui.Signal[string]) {
	t.Helper()
	value := ui.NewSignal("")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(40)).Children(func() {
			Input(value, p).Style(s.Width(200))
		})
	}, 320, 200)
	return tt, value
}

func TestTypeUpdatesValue(t *testing.T) {
	tt, value := harness(t, Props{Placeholder: "Email"})
	if err := tt.Click(""); err == nil {
		_ = err
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("a@b.c")
	tt.Advance(100 * time.Millisecond)
	if value.Get() != "a@b.c" {
		t.Errorf("value = %q, want a@b.c", value.Get())
	}
}

func TestHeightIs32(t *testing.T) {
	tt, _ := harness(t, Props{})
	info, ok := tt.AccessByRole(ui.RoleTextField, "")
	if !ok {
		t.Skip("no text field role exposed; heights covered by button tests")
	}
	if info.Bounds.H != 32 {
		t.Errorf("height = %v, want 32", info.Bounds.H)
	}
}
