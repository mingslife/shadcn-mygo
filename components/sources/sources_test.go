package sources

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestSourcesExpandAndSelect(t *testing.T) {
	open := ui.NewSignal(false)
	var picked Source
	tt := ui.NewTester(func() {
		theme.Apply()
		Sources(open, []Source{
			{Title: "Go Docs", URL: "https://go.dev"},
			{Title: "MyGo", URL: "https://github.com/egoist/mygo"},
		}, func(s Source) { picked = s })
	}, 400, 160)
	if tt.HasText("Go Docs") {
		t.Fatal("sources should start collapsed")
	}
	if err := tt.Click("Used 2 sources"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Go Docs") {
		t.Fatal("sources did not expand")
	}
	if err := tt.Click("Go Docs"); err != nil {
		t.Fatal(err)
	}
	if picked.URL != "https://go.dev" {
		t.Fatalf("picked=%+v, want Go Docs", picked)
	}
}
