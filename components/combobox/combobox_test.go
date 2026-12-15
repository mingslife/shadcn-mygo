package combobox

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var frameworks = []string{"Next.js", "SvelteKit", "Nuxt.js", "Remix", "Astro"}

type harness struct {
	tt       *ui.Tester
	open     bool
	selected string
	state    State
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{state: State{Highlighted: -1}}
	h.tt = ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Combobox(c, &h.selected, &h.open, &h.state, Props{
				Options:     frameworks,
				Placeholder: "Select a framework",
				Title:       "Framework",
			})
		})
	}, 400, 320)
	return h
}

// Typing in the field filters the list in place: no second search box.
func TestTypesInPlace(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	if !h.open {
		t.Fatal("pressing the field did not open the list")
	}
	h.tt.Type("nu")
	if got := h.state.Query; got != "nu" {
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

// Clicking an option chooses it and fills the field with it.
func TestClickChooses(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	h.tt.Type("rem")
	if err := h.tt.Click("Remix"); err != nil {
		t.Fatal(err)
	}
	if h.selected != "Remix" {
		t.Fatalf("chose %q, want Remix", h.selected)
	}
	if h.open {
		t.Error("the list stays open after choosing")
	}
	if h.state.Query != "Remix" {
		t.Errorf("the field holds %q, want the option chosen", h.state.Query)
	}
}

// Opening again shows every option, whatever the field held.
func TestReopenShowsAll(t *testing.T) {
	h := newHarness(t)
	h.selected, h.state.Query = "Remix", "Remix"
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	if !h.open {
		t.Fatal("pressing the field did not open the list")
	}
	for _, opt := range frameworks {
		if !h.tt.HasText(opt) {
			t.Errorf("%q is not listed once the list opens", opt)
		}
	}
}

// Enter chooses the highlight, which the arrow keys walk.
func TestKeysChoose(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	h.tt.Key(0, ui.KeyDown)
	h.tt.Key(0, ui.KeyDown)
	if h.state.Highlighted != 1 {
		t.Fatalf("the highlight is at %d, want 1", h.state.Highlighted)
	}
	h.tt.Key(0, ui.KeyEnter)
	if h.selected != "SvelteKit" {
		t.Fatalf("chose %q, want SvelteKit", h.selected)
	}
}

// With nothing matching, the list says so.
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
