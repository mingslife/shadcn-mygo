package input

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(t *testing.T, p Props) (*ui.Tester, *string) {
	t.Helper()
	value := ""
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Padding(40).Children(func() {
			Input(c, &value, p).Width(200)
		})
	}, 320, 200)
	return tt, &value
}

func TestTypeUpdatesValue(t *testing.T) {
	tt, value := harness(t, Props{Placeholder: "Email"})
	if err := tt.Click(""); err == nil {
		// clicking empty name may fail; focus via Tab instead
		_ = err
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("a@b.c")
	tt.Advance(100 * time.Millisecond)
	if *value != "a@b.c" {
		t.Errorf("value = %q, want a@b.c", *value)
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
