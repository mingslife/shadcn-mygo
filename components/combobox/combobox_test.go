package combobox

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var frameworks = []string{"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro"}

type harness struct {
	tt       *ui.Tester
	open     *ui.Signal[bool]
	selected *ui.Signal[string]
	state    *State
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		open:     ui.NewSignal(false),
		selected: ui.NewSignal(""),
		state:    NewState(),
	}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Combobox(h.selected, h.open, h.state, Props{
				Options:     frameworks,
				Placeholder: "Select a framework",
				Title:       "Framework",
			})
		})
	}, 400, 320)
	return h
}

func TestTypesInPlace(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	if !h.open.Get() {
		t.Fatal("pressing the field did not open the list")
	}
	h.tt.Type("nu")
	if got := h.state.Query.Get(); got != "nu" {
		t.Fatalf("the field holds %q, want %q", got, "nu")
	}
	if !h.tt.HasText("Nuxt.js") {
		t.Error("the option typed for is not listed")
	}
	for _, gone := range []string{"Next.js", "SvelteKit", "Remix", "Astro"} {
		if h.tt.HasText(gone) {
			t.Errorf("%q is listed though it does not match", gone)
		}
	}
}

func TestClickChooses(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("rem")
	if err := h.tt.Click("Remix"); err != nil {
		t.Fatal(err)
	}
	if h.selected.Get() != "Remix" {
		t.Fatalf("chose %q, want Remix", h.selected.Get())
	}
	if h.open.Get() {
		t.Error("the list stays open after choosing")
	}
	if h.state.Query.Get() != "Remix" {
		t.Errorf("the field holds %q, want the option chosen", h.state.Query.Get())
	}
}

func TestReopenShowsAll(t *testing.T) {
	h := newHarness(t)
	h.selected.Set("Remix")
	h.state.Query.Set("Remix")
	h.tt.Frame()
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	if !h.open.Get() {
		t.Fatal("pressing the field did not open the list")
	}
	for _, opt := range frameworks {
		if !h.tt.HasText(opt) {
			t.Errorf("%q is not listed once the list opens", opt)
		}
	}
}

func TestKeysChoose(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyDown)
	h.tt.Key(0, ui.KeyDown)
	if h.state.Highlighted.Get() != 1 {
		t.Fatalf("the highlight is at %d, want 1", h.state.Highlighted.Get())
	}
	h.tt.Key(0, ui.KeyEnter)
	if h.selected.Get() != "SvelteKit" {
		t.Fatalf("chose %q, want SvelteKit", h.selected.Get())
	}
}

func TestEmpty(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("zzz")
	if !h.tt.HasText("No items found.") {
		t.Error("the list does not say that nothing matches")
	}
}
