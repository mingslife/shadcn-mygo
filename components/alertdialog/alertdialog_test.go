package alertdialog

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerOpensDialog(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			if button.Button(c, "Show Dialog", button.ButtonProps{Variant: button.Outline}).Clicked() {
				open = true
			}
			AlertDialog(c, &open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					if button.Button(c, "Cancel", button.ButtonProps{Variant: button.Outline}).Clicked() {
						open = false
					}
					if button.Button(c, "Continue", button.ButtonProps{}).Clicked() {
						open = false
					}
				})
		})
	}, 480, 400)
	if err := tt.Click("Show Dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open {
		t.Fatal("the trigger did not open the dialog")
	}
	if !tt.HasText("Are you absolutely sure?") || !tt.HasText("Continue") {
		t.Fatal("the dialog's title or action is not drawn")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if open {
		t.Error("Cancel did not close the dialog")
	}
}

// A backdrop click does not dismiss an alert; Escape does, as Cancel.
func TestBackdropKeepsOpenEscapeCloses(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			AlertDialog(c, &open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					button.Button(c, "Cancel", button.ButtonProps{Variant: button.Outline})
					button.Button(c, "Continue", button.ButtonProps{})
				})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	tt.ClickAt(10, 10) // the backdrop, far from the panel
	tt.Advance(200 * time.Millisecond)
	if !open {
		t.Error("a backdrop click closed the alert dialog")
	}
	tt.KeyDown(ui.KeyEscape)
	tt.KeyUp(ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if open {
		t.Error("Escape did not close the alert dialog")
	}
}

func TestSmallMediaDraws(t *testing.T) {
	open := true
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="m7 7 10 10-5 5V2l5 5L7 17" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Padding(20).Children(func() {
			With(c, &open, "Allow accessory to connect?",
				"Do you want to allow the USB accessory to connect to this device?",
				func() {
					button.Button(c, "Don't allow", button.ButtonProps{Variant: button.Outline}).Grow(1)
					button.Button(c, "Allow", button.ButtonProps{}).Grow(1)
				}, Props{Small: true, Media: icon, MediaDestructive: true})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("Allow accessory to connect?") {
		t.Fatal("the small dialog's title is not drawn")
	}
	deny, ok := tt.Find("Don't allow")
	if !ok {
		t.Fatal("the cancel button is not drawn")
	}
	allow, _ := tt.Find("Allow")
	// Find returns the label's rect; Grow(1) splits the footer, so the two
	// centered labels sit far apart, each mid its half of the panel.
	if allow.X-deny.X < 100 {
		t.Errorf("the footer buttons did not grow: labels at %v and %v", deny.X, allow.X)
	}
}
