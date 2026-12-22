package popover

import (
	"testing"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestTriggerTogglesPanel(t *testing.T) {
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			b := btn.Button(c, "Open", btn.ButtonProps{Variant: btn.Outline, Title: "Open"})
			Popover(c, b, &open, Props{}, func() {
				ui.Text(c, "Dimensions")
			})
		})
	}, 400, 300)
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if !open {
		t.Fatal("clicking the trigger did not open")
	}
	if _, ok := tt.AccessByRole(ui.RolePopup, ""); !ok {
		t.Errorf("no popup exposed; texts %q", tt.Texts())
	}
	if err := tt.Click("Open"); err != nil {
		t.Fatal(err)
	}
	if open {
		t.Error("clicking the trigger again did not close")
	}
}

func TestAnchors(t *testing.T) {
	tests := []struct {
		side     Side
		align    ui.Align
		dir      ui.Direction
		at, self ui.Anchor
	}{
		{SideBottom, ui.Start, ui.LeftToRight, ui.AnchorBottomStart, ui.AnchorTopStart},
		{SideBottom, ui.Center, ui.LeftToRight, ui.AnchorBottom, ui.AnchorTop},
		{SideBottom, ui.End, ui.RightToLeft, ui.AnchorBottomEnd, ui.AnchorTopEnd},
		{SideTop, ui.Start, ui.LeftToRight, ui.AnchorTopStart, ui.AnchorBottomStart},
		{SideTop, ui.Center, ui.LeftToRight, ui.AnchorTop, ui.AnchorBottom},
		{SideTop, ui.End, ui.LeftToRight, ui.AnchorTopEnd, ui.AnchorBottomEnd},
		{SideLeft, ui.Start, ui.LeftToRight, ui.AnchorTopLeft, ui.AnchorTopRight},
		{SideLeft, ui.Center, ui.RightToLeft, ui.AnchorLeft, ui.AnchorRight},
		{SideLeft, ui.End, ui.LeftToRight, ui.AnchorBottomLeft, ui.AnchorBottomRight},
		{SideRight, ui.Start, ui.LeftToRight, ui.AnchorTopRight, ui.AnchorTopLeft},
		{SideRight, ui.Center, ui.RightToLeft, ui.AnchorRight, ui.AnchorLeft},
		{SideRight, ui.End, ui.LeftToRight, ui.AnchorBottomRight, ui.AnchorBottomLeft},
		{SideInlineStart, ui.Center, ui.LeftToRight, ui.AnchorLeft, ui.AnchorRight},
		{SideInlineStart, ui.Center, ui.RightToLeft, ui.AnchorRight, ui.AnchorLeft},
		{SideInlineEnd, ui.Center, ui.LeftToRight, ui.AnchorRight, ui.AnchorLeft},
		{SideInlineEnd, ui.Center, ui.RightToLeft, ui.AnchorLeft, ui.AnchorRight},
	}
	for _, tt := range tests {
		at, self := anchors(tt.side, tt.align, tt.dir)
		if at != tt.at || self != tt.self {
			t.Errorf("anchors(%v,%v,%v) = %v,%v; want %v,%v", tt.side, tt.align, tt.dir, at, self, tt.at, tt.self)
		}
	}
}

func TestDismissAndPlacement(t *testing.T) {
	for _, side := range []Side{SideBottom, SideTop, SideLeft, SideRight} {
		t.Run(string(rune('0'+side)), func(t *testing.T) {
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Fill().Center().Children(func() {
					b := btn.Button(c, "Open", btn.ButtonProps{Variant: btn.Outline})
					Popover(c, b, &open, Props{Width: 120, Side: side, Align: ui.Center}, func() { ui.Text(c, "Panel") })
				})
			}, 800, 600)
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			trigger, ok := tt.Find("Open")
			if !ok {
				t.Fatal("missing trigger")
			}
			panel, ok := tt.AccessByRole(ui.RolePopup, "")
			if !ok {
				t.Fatal("missing popup")
			}
			r := panel.Bounds
			switch side {
			case SideBottom:
				if r.Y < trigger.Y+trigger.H {
					t.Errorf("panel not below trigger: %+v %+v", trigger, r)
				}
			case SideTop:
				if r.Y+r.H > trigger.Y {
					t.Errorf("panel not above trigger: %+v %+v", trigger, r)
				}
			case SideLeft:
				if r.X+r.W > trigger.X {
					t.Errorf("panel not left of trigger: %+v %+v", trigger, r)
				}
			case SideRight:
				if r.X < trigger.X+trigger.W {
					t.Errorf("panel not right of trigger: %+v %+v", trigger, r)
				}
			}
			tt.Key(0, ui.KeyEscape)
			if open {
				t.Fatal("Escape did not close popup")
			}
			if err := tt.Click("Open"); err != nil {
				t.Fatal(err)
			}
			tt.ClickAt(10, 10)
			if open {
				t.Fatal("outside click did not close popup")
			}
		})
	}
}
