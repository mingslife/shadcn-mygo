package trace

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var dot = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/></svg>`))

func TestTraceRowSpacing(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Trace(func() {
			Line(dot, "First", "120ms", Done)
			Collapsible(open, dot, "Group", "", Done, func() {
				Line(dot, "Child", "", Done)
			})
			Line(nil, "Last", "", Error)
		})
	}, 480, 220)
	var previous ui.Rect
	for i, label := range []string{"First", "Group", "Child", "Last"} {
		row, ok := tt.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		if i > 0 {
			want := []float32{0, 28, 28, 32}[i]
			if delta := row.Center().Y - previous.Center().Y; delta != want {
				t.Errorf("%s center spacing = %v, want %v (%+v -> %+v)", label, delta, want, previous, row)
			}
		}
		previous = row
	}
}

func TestCollapsible(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Trace(func() {
				Line(dot, "Retrieved documents", "120ms", Done)
				Collapsible(open, dot, "Generated answer", "1.2s", Done, func() {
					Line(dot, "Thought for 2 seconds", "", Done)
				})
				Line(nil, "Failed step", "", Error)
			})
		})
	}, 480, 220)
	if !tt.HasText("Retrieved documents") || !tt.HasText("120ms") {
		t.Fatal("the plain lines are not drawn")
	}
	if tt.HasText("Thought for 2 seconds") {
		t.Fatal("the closed group shows its children")
	}
	if err := tt.Click("Generated answer"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !tt.HasText("Thought for 2 seconds") {
		t.Fatalf("open=%v, children shown=%v", open.Get(), tt.HasText("Thought for 2 seconds"))
	}
	if err := tt.Click("Generated answer"); err != nil {
		t.Fatal(err)
	}
	if open.Get() || tt.HasText("Thought for 2 seconds") {
		t.Fatal("the second click did not close the group")
	}
}
