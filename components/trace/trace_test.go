package trace

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

var dot = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/></svg>`))

// The collapsible step hides its children until clicked, then shows them.
func TestCollapsible(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(16).Children(func() {
			Trace(c, func() {
				Line(c, dot, "Retrieved documents", "120ms", Done)
				Collapsible(c, &open, dot, "Generated answer", "1.2s", Done, func() {
					Line(c, dot, "Thought for 2 seconds", "", Done)
				})
				Line(c, nil, "Failed step", "", Error)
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
	if !open || !tt.HasText("Thought for 2 seconds") {
		t.Fatalf("open=%v, children shown=%v", open, tt.HasText("Thought for 2 seconds"))
	}
	if err := tt.Click("Generated answer"); err != nil {
		t.Fatal(err)
	}
	if open || tt.HasText("Thought for 2 seconds") {
		t.Fatal("the second click did not close the group")
	}
}
