package combobox

import (
	"testing"
	"time"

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

// The clear button empties the choice.
func TestClear(t *testing.T) {
	selected := "Remix"
	open := false
	s := State{Highlighted: -1, Query: selected}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Combobox(c, &selected, &open, &s, Props{
				Options: frameworks, Title: "Framework", ShowClear: true,
			})
		})
	}, 400, 320)
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if selected != "" || s.Query != "" {
		t.Fatalf("clear left %q", selected)
	}
}

// Multiple toggles chips without closing the list.
func TestMultipleChips(t *testing.T) {
	selected := []string{"Next.js"}
	open := false
	s := State{Highlighted: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Multiple(c, &selected, &open, &s, Props{
				Options: frameworks, Title: "Frameworks",
			})
		})
	}, 400, 360)
	if err := tt.Click("Frameworks"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Fatal("pressing the chips field did not open")
	}
	if err := tt.Click("Astro"); err != nil {
		t.Fatal(err)
	}
	if len(selected) != 2 || selected[1] != "Astro" {
		t.Fatalf("selected=%v, want Next.js and Astro", selected)
	}
	if !open {
		t.Fatal("choosing closed the multi list")
	}
	if err := tt.Click("Remove Next.js"); err != nil {
		t.Fatal(err)
	}
	if len(selected) != 1 || selected[0] != "Astro" {
		t.Fatalf("chip remove left %v", selected)
	}
}

// A long list caps its height and scrolls with the wheel.
func TestLongListScrolls(t *testing.T) {
	opts := make([]string, 40)
	for i := range opts {
		opts[i] = "Option " + string(rune('A'+i/26)) + string(rune('a'+i%26))
	}
	selected := ""
	open := true
	s := State{Highlighted: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Combobox(c, &selected, &open, &s, Props{Options: opts, Title: "Long"})
		})
	}, 400, 420)
	before := tt.Image()
	tt.Wheel(200, 200, 0, 120)
	tt.Advance(time.Second)
	after := tt.Image()
	changed := 0
	b := before.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			r1, g1, b1, _ := before.At(x, y).RGBA()
			r2, g2, b2, _ := after.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("the long list did not scroll")
	}
}

// Groups list their labels and the highlight walks across groups.
func TestGroups(t *testing.T) {
	selected := ""
	open := false
	s := State{Highlighted: -1}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Combobox(c, &selected, &open, &s, Props{
				Groups: []Group{
					{Label: "Americas", Options: []string{"New York", "Chicago"}},
					{Label: "Europe", Options: []string{"London", "Paris"}},
				},
				Title: "Timezone",
			})
		})
	}, 400, 400)
	if err := tt.Click("Timezone"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Americas", "Europe", "New York", "Paris"} {
		if !tt.HasText(want) {
			t.Errorf("%q not drawn", want)
		}
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "London" {
		t.Fatalf("chose %q, want London across the group boundary", selected)
	}
}
