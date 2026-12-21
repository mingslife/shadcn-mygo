package testresults

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTestResultsSummary(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		TestResults([]Suite{
			{
				Name: "components/drawer",
				Cases: []Case{
					{Name: "TestDrawerOpens", Status: Passed, Duration: "12ms"},
					{Name: "TestDrawerDrag", Status: Failed, Duration: "4ms", Error: "expected close"},
				},
			},
		})
	}, 460, 220)
	if !tt.HasText("1 passed") || !tt.HasText("1 failed") || !tt.HasText("TestDrawerOpens") {
		t.Fatal("test results summary missing")
	}
}
