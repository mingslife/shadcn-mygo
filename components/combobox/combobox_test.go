package combobox

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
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
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Combobox(h.selected, h.open, h.state, Props{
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
	if !h.open.Peek() {
		t.Fatal("pressing the field did not open the list")
	}
	h.tt.Type("nu")
	if got := h.state.Query.Peek(); got != "nu" {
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
	if h.selected.Peek() != "Remix" {
		t.Fatalf("chose %q, want Remix", h.selected.Peek())
	}
	if h.open.Peek() {
		t.Error("the list stays open after choosing")
	}
	if h.state.Query.Peek() != "Remix" {
		t.Errorf("the field holds %q, want the option chosen", h.state.Query.Peek())
	}
}

// Opening again shows every option, whatever the field held.
func TestReopenShowsAll(t *testing.T) {
	h := newHarness(t)
	h.selected.Set("Remix")
	h.state.Query.Set("Remix")
	if err := h.tt.Click("Framework"); err != nil {
		t.Fatal(err)
	}
	if !h.open.Peek() {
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
	if h.state.Highlighted.Peek() != 1 {
		t.Fatalf("the highlight is at %d, want 1", h.state.Highlighted.Peek())
	}
	h.tt.Key(0, ui.KeyEnter)
	if h.selected.Peek() != "SvelteKit" {
		t.Fatalf("chose %q, want SvelteKit", h.selected.Peek())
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
	selected := ui.NewSignal("Remix")
	open := ui.NewSignal(false)
	s := NewState()
	s.Query.Set("Remix")
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
			Combobox(selected, open, s, Props{
				Options: frameworks, Title: "Framework", ShowClear: true,
			})
		})
	}, 400, 320)
	if err := tt.Click("Clear"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != "" || s.Query.Peek() != "" {
		t.Fatalf("clear left %q", selected.Peek())
	}
}

// Multiple toggles chips without closing the list.
func TestMultipleChips(t *testing.T) {
	selected := ui.NewSignalFunc([]string{"Next.js"}, slices.Equal)
	open := ui.NewSignal(false)
	s := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			Multiple(selected, open, s, Props{
				Options: frameworks, Title: "Frameworks",
			})
		})
	}, 400, 360)
	if err := tt.Click("Frameworks"); err != nil {
		t.Fatal(err)
	}
	if !open.Peek() {
		t.Fatal("pressing the chips field did not open")
	}
	if err := tt.Click("Astro"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Peek(); len(got) != 2 || got[1] != "Astro" {
		t.Fatalf("selected=%v, want Next.js and Astro", got)
	}
	if !open.Peek() {
		t.Fatal("choosing closed the multi list")
	}
	if err := tt.Click("Remove Next.js"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Peek(); len(got) != 1 || got[0] != "Astro" {
		t.Fatalf("chip remove left %v", got)
	}
}

// A long list caps its height and scrolls with the wheel.
func TestLongListScrolls(t *testing.T) {
	opts := make([]string, 40)
	for i := range opts {
		opts[i] = "Option " + string(rune('A'+i/26)) + string(rune('a'+i%26))
	}
	selected := ui.NewSignal("")
	open := ui.NewSignal(true)
	s := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			Combobox(selected, open, s, Props{Options: opts, Title: "Long"})
		})
	}, 400, 420)
	before := tt.Image()
	tt.Scroll(ui.Point{X: 200, Y: 200}, 0, 120)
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
	selected := ui.NewSignal("")
	open := ui.NewSignal(false)
	s := NewState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			Combobox(selected, open, s, Props{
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
	if selected.Peek() != "London" {
		t.Fatalf("chose %q, want London across the group boundary", selected.Peek())
	}
}
