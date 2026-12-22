package alertdialog

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerOpensDialog(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			button.Button("Show Dialog", button.ButtonProps{Variant: button.Outline}).OnClick(func() {
				open.Set(true)
			})
			AlertDialog(open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					button.Button("Cancel", button.ButtonProps{Variant: button.Outline}).OnClick(func() {
						open.Set(false)
					})
					button.Button("Continue", button.ButtonProps{}).OnClick(func() {
						open.Set(false)
					})
				})
		})
	}, 480, 400)
	if err := tt.Click("Show Dialog"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if !open.Get() {
		t.Fatal("the trigger did not open the dialog")
	}
	if !tt.HasText("Are you absolutely sure?") || !tt.HasText("Continue") {
		t.Fatal("the dialog's title or action is not drawn")
	}
	if err := tt.Click("Cancel"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if open.Get() {
		t.Error("Cancel did not close the dialog")
	}
}

// A backdrop click does not dismiss an alert; Escape does, as Cancel.
func TestBackdropKeepsOpenEscapeCloses(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			AlertDialog(open, "Are you absolutely sure?",
				"This action cannot be undone.", func() {
					button.Button("Cancel", button.ButtonProps{Variant: button.Outline})
					button.Button("Continue", button.ButtonProps{})
				})
		})
	}, 480, 400)
	tt.Advance(200 * time.Millisecond)
	tt.ClickAt(ui.Point{X: 10, Y: 10}) // the backdrop, far from the panel
	tt.Advance(200 * time.Millisecond)
	if !open.Get() {
		t.Error("a backdrop click closed the alert dialog")
	}
	tt.KeyPress(0, ui.KeyEscape)
	tt.KeyUp(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if open.Get() {
		t.Error("Escape did not close the alert dialog")
	}
}

func TestSmallMediaDraws(t *testing.T) {
	open := ui.NewSignal(true)
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="m7 7 10 10-5 5V2l5 5L7 17" fill="none" stroke="currentColor" stroke-width="2"/></svg>`))
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			With(open, "Allow accessory to connect?",
				"Do you want to allow the USB accessory to connect to this device?",
				func() {
					button.Button("Don't allow", button.ButtonProps{Variant: button.Outline}).Style(s.Grow(1))
					button.Button("Allow", button.ButtonProps{}).Style(s.Grow(1))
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
	if allow.X-deny.X < 100 {
		t.Errorf("the footer buttons did not grow: labels at %v and %v", deny.X, allow.X)
	}
}
