package tooltip

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	btn "github.com/mingslife/shadcn-mygo/components/button"
	"github.com/mingslife/shadcn-mygo/theme"
)

// Hover in and out across several frames: the Exit copy repaints the tip
// after its element expired; the Draw closure must not touch it then.
func TestExitDoesNotPanic(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			b := btn.Button(c, "Hover", btn.ButtonProps{Variant: btn.Outline, Title: "Tip"})
			Tooltip(c, b, "Add to library")
		})
	}, 320, 200)
	info, ok := tt.AccessByRole(ui.RoleButton, "Tip")
	if !ok {
		t.Fatal("no button")
	}
	b := info.Bounds
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(300 * time.Millisecond)
	tt.Move(5, 5)
	tt.Advance(500 * time.Millisecond) // Exit copy painting
	tt.Move(b.X+b.W/2, b.Y+b.H/2)
	tt.Advance(300 * time.Millisecond)
}

func TestSidesAndFlips(t *testing.T) {
	tests := []struct {
		name       string
		side, want Side
		x, y       float32
		custom     bool
	}{
		{"top", SideTop, SideTop, 180, 130, false},
		{"bottom", SideBottom, SideBottom, 180, 130, true},
		{"left", SideLeft, SideLeft, 180, 130, false},
		{"right", SideRight, SideRight, 180, 130, true},
		{"top flips", SideTop, SideBottom, 180, 5, true},
		{"bottom flips", SideBottom, SideTop, 180, 265, false},
		{"left flips", SideLeft, SideRight, 5, 130, true},
		{"right flips", SideRight, SideLeft, 355, 130, false},
		{"top shifted at left edge", SideTop, SideTop, 5, 130, false},
		{"bottom shifted at right edge", SideBottom, SideBottom, 355, 130, true},
		{"left shifted at top edge", SideLeft, SideLeft, 180, 5, false},
		{"right shifted at bottom edge", SideRight, SideRight, 180, 265, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				b := ui.ButtonBase(c).Absolute().Left(tc.x).Top(tc.y).
					Size(40, 30).Label("anchor").Description("tip description")
				if tc.custom {
					TooltipWithSide(c, b, tc.side, func() { ui.Text(c, "Tooltip text") })
				} else {
					TooltipSide(c, b, "Tooltip text", tc.side)
				}
			}, 400, 300)
			tt.Move(tc.x+20, tc.y+15)
			tt.Advance(500 * time.Millisecond)
			b, ok := tt.AccessByRole(ui.RoleButton, "anchor")
			if !ok || b.Description != "tip description" {
				t.Fatalf("anchor accessibility: %+v, found %v", b, ok)
			}
			tip := tooltipBounds(t, tt)
			assertSide(t, b.Bounds, tip, tc.want)
			assertArrow(t, tt, b.Bounds, tip, tc.want)
			tt.Move(200, 290)
			tt.Advance(500 * time.Millisecond) // Exercise exit painting for each side.
		})
	}
}

func TestDefaultAndKeyboardFocus(t *testing.T) {
	for _, custom := range []bool{false, true} {
		t.Run(fmt.Sprint("custom=", custom), func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				b := ui.ButtonBase(c).Absolute().Left(180).Top(130).
					Size(40, 30).Label("anchor").Description("tip description")
				if custom {
					TooltipWith(c, b, func() { ui.Text(c, "Tooltip text") })
				} else {
					Tooltip(c, b, "Tooltip text")
				}
			}, 400, 300)
			tt.Key(0, ui.KeyTab)
			tt.Advance(300 * time.Millisecond)
			b, ok := tt.AccessByRole(ui.RoleButton, "anchor")
			if !ok || !b.Focused || b.Description != "tip description" {
				t.Fatalf("focused anchor accessibility: %+v, found %v", b, ok)
			}
			assertSide(t, b.Bounds, tooltipBounds(t, tt), SideTop)
			tt.Key(0, ui.KeyEscape)
			tt.Advance(300 * time.Millisecond)
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleTooltip {
					t.Fatal("Escape did not dismiss tooltip")
				}
			}
		})
	}
}

func TestSideMotions(t *testing.T) {
	for _, tc := range []struct {
		side Side
		x, y float32
	}{
		{SideTop, 0, 8}, {SideBottom, 0, -8},
		{SideLeft, 8, 0}, {SideRight, -8, 0},
	} {
		_, _, m := sidePlacement(tc.side)
		if m.X != tc.x || m.Y != tc.y || !m.Flip || m.Opacity != 0 || m.Scale != 0.95 {
			t.Errorf("side %v motion = %+v", tc.side, m)
		}
	}
}

func TestEntranceMovesFromAnchor(t *testing.T) {
	for _, tc := range []struct {
		name       string
		side, want Side
		x, y       float32
	}{
		{"top", SideTop, SideTop, 180, 130},
		{"bottom", SideBottom, SideBottom, 180, 130},
		{"left", SideLeft, SideLeft, 180, 130},
		{"right", SideRight, SideRight, 180, 130},
		{"top flipped", SideTop, SideBottom, 180, 5},
		{"bottom flipped", SideBottom, SideTop, 180, 265},
		{"left flipped", SideLeft, SideRight, 5, 130},
		{"right flipped", SideRight, SideLeft, 355, 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				b := ui.ButtonBase(c).Absolute().Left(tc.x).Top(tc.y).
					Size(40, 30).Label("anchor")
				TooltipSide(c, b, "Tooltip text", tc.side)
			}, 400, 300)
			tt.Move(tc.x+20, tc.y+15)
			tt.Advance(35 * time.Millisecond)
			start := tooltipBounds(t, tt)
			tt.Advance(300 * time.Millisecond)
			end := tooltipBounds(t, tt)
			dx := start.X + start.W/2 - end.X - end.W/2
			dy := start.Y + start.H/2 - end.Y - end.H/2
			switch tc.want {
			case SideTop:
				if dy <= 0 {
					t.Errorf("entrance should move up from anchor: %v", dy)
				}
			case SideBottom:
				if dy >= 0 {
					t.Errorf("entrance should move down from anchor: %v", dy)
				}
			case SideLeft:
				if dx <= 0 {
					t.Errorf("entrance should move left from anchor: %v", dx)
				}
			case SideRight:
				if dx >= 0 {
					t.Errorf("entrance should move right from anchor: %v", dx)
				}
			}
		})
	}
}

func TestArrowTracksAnchorDuringEntrance(t *testing.T) {
	for _, tc := range []struct {
		name string
		side Side
		x, y float32
	}{
		{"top", SideTop, 180, 130},
		{"bottom", SideBottom, 180, 130},
		{"left", SideLeft, 180, 130},
		{"right", SideRight, 180, 130},
		{"top near left edge", SideTop, 5, 130},
		{"bottom near right edge", SideBottom, 355, 130},
		{"left near top edge", SideLeft, 180, 5},
		{"right near bottom edge", SideRight, 180, 265},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				b := ui.ButtonBase(c).Absolute().Left(tc.x).Top(tc.y).Size(40, 30).Label("anchor")
				TooltipSide(c, b, "Tooltip text", tc.side)
			}, 400, 300)
			tt.Move(tc.x+20, tc.y+15)
			tt.Advance(35 * time.Millisecond)
			for i := 0; i < 8; i++ {
				b, ok := tt.AccessByRole(ui.RoleButton, "anchor")
				if !ok {
					t.Fatal("anchor missing")
				}
				assertArrow(t, tt, b.Bounds, tooltipBounds(t, tt), tc.side)
				tt.Advance(16 * time.Millisecond)
			}
		})
	}
}

func tooltipBounds(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleTooltip {
			return a.Bounds
		}
	}
	t.Fatal("tooltip not present in accessibility tree")
	return ui.Rect{}
}

func assertSide(t *testing.T, anchor, tip ui.Rect, side Side) {
	t.Helper()
	var gap float32
	switch side {
	case SideTop:
		gap = anchor.Y - (tip.Y + tip.H)
	case SideBottom:
		gap = tip.Y - (anchor.Y + anchor.H)
	case SideLeft:
		gap = anchor.X - (tip.X + tip.W)
	case SideRight:
		gap = tip.X - (anchor.X + anchor.W)
	}
	if gap < 8 || gap > 10 {
		t.Errorf("side %v: gap %v, anchor %+v, tip %+v", side, gap, anchor, tip)
	}
}

func assertArrow(t *testing.T, tt *ui.Tester, anchor, tip ui.Rect, side Side) {
	t.Helper()
	cx, cy := int(anchor.X+anchor.W/2), int(anchor.Y+anchor.H/2)
	var x, y, bgX, bgY int
	switch side {
	case SideTop:
		x, y, bgX, bgY = cx, int(tip.Y+tip.H)+2, cx+10, int(tip.Y+tip.H)+2
	case SideBottom:
		x, y, bgX, bgY = cx, int(tip.Y)-3, cx+10, int(tip.Y)-3
	case SideLeft:
		x, y, bgX, bgY = int(tip.X+tip.W)+2, cy, int(tip.X+tip.W)+2, cy+10
	case SideRight:
		x, y, bgX, bgY = int(tip.X)-3, cy, int(tip.X)-3, cy+10
	}
	img := tt.Image()
	if img.RGBAAt(x, y) == img.RGBAAt(bgX, bgY) {
		t.Errorf("side %v: no arrow at (%v,%v)", side, x, y)
	}
}
