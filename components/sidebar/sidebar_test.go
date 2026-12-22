package sidebar

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

// reflow is the sidebar's own width transition, which a test waits out.
const reflow = 250 * time.Millisecond

type harness struct {
	tt        *ui.Tester
	collapsed bool
	page      string
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{page: "Home"}
	props := func() Props { return Props{Collapsed: &h.collapsed} }
	h.tt = ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Row(c).Fill().Children(func() {
			Sidebar(c, props(), func() {
				Header(c, func() {
					HeaderBar(c, props(), "Acme", nil)
				})
				Content(c, func() {
					Group(c, "Platform", func() {
						for _, name := range []string{"Home", "Settings"} {
							name := name
							if _, chosen := Item(c, name, ItemProps{
								Active: h.page == name, Collapsed: &h.collapsed,
							}); chosen {
								h.page = name
							}
						}
					})
					Separator(c)
					Group(c, "", func() {
						Sub(c, func() {
							SubItem(c, "Nested", false)
						})
					})
				})
				Footer(c, func() {
					Item(c, "Account", ItemProps{Collapsed: &h.collapsed})
				})
			})
		})
	}, 700, 400)
	return h
}

// The sidebar draws its header, groups and footer, and a menu button reports
// the click.
func TestDrawsAndReports(t *testing.T) {
	h := newHarness(t)
	for _, want := range []string{"Acme", "Platform", "Home", "Settings", "Nested", "Account"} {
		if !h.tt.HasText(want) {
			t.Errorf("%q is not drawn", want)
		}
	}
	if err := h.tt.Click("Settings"); err != nil {
		t.Fatal(err)
	}
	if h.page != "Settings" {
		t.Errorf("clicking Settings left the page at %q", h.page)
	}
}

// The fold control folds the column to a rail of icons: the labels go, and the
// column narrows from its 240 to the 48 of the rail.
func TestFold(t *testing.T) {
	h := newHarness(t)
	edge := func() float32 {
		// The column's right border is the only full-height rule near its
		// edge: find its column in a row below the header.
		img := h.tt.Image()
		y := img.Bounds().Dy() - 20
		at := float32(0)
		for x := 0; x < 400; x++ {
			if p := img.RGBAAt(x, y); p.R < 250 {
				at = float32(x)
			}
		}
		return at
	}
	open := edge()
	if err := h.tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	if !h.collapsed {
		t.Fatal("the fold control did not fold the sidebar")
	}
	h.tt.Advance(2 * reflow)
	folded := edge()
	if folded <= 0 || folded >= open {
		t.Errorf("the folded rail ends at x=%v, not left of the open column's %v", folded, open)
	}
	// Unfolding brings the labels back.
	if err := h.tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	h.tt.Advance(2 * reflow)
	if h.collapsed {
		t.Fatal("the fold control did not unfold the sidebar")
	}
	if !h.tt.HasText("Home") {
		t.Error("the label does not come back when the sidebar unfolds")
	}
}

// Folded, a menu button paints no label: its name stays only for assistive
// technology, as shadcn's icon mode does.
func TestFoldedItemPaintsNoLabel(t *testing.T) {
	for _, collapsed := range []bool{false, true} {
		collapsed := collapsed
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Row(c).Fill().Children(func() {
				Sidebar(c, Props{Collapsed: &collapsed}, func() {
					Content(c, func() {
						Group(c, "", func() {
							Item(c, "Home", ItemProps{Collapsed: &collapsed})
						})
					})
				})
			})
		}, 400, 200)
		img := tt.Image()
		// The item's row: 32 tall, 8 down from the group's top.
		ink := 0
		for y := 8; y < 40; y++ {
			for x := 8; x < 40; x++ {
				if p := img.RGBAAt(x, y); p.R < 200 {
					ink++
				}
			}
		}
		if collapsed && ink > 0 {
			t.Errorf("the folded button paints %d dark pixels, want none", ink)
		}
		if !collapsed && ink == 0 {
			t.Error("the open button paints no label")
		}
	}
}

// A sub item is indented under its parent.
func TestSubItemIndented(t *testing.T) {
	h := newHarness(t)
	parent, ok := h.tt.Find("Settings")
	if !ok {
		t.Fatal("the parent is not drawn")
	}
	sub, ok := h.tt.Find("Nested")
	if !ok {
		t.Fatal("the sub item is not drawn")
	}
	if sub.X <= parent.X {
		t.Errorf("the sub item is at x=%v, not right of its parent at x=%v", sub.X, parent.X)
	}
}

// A collapsible item toggles its flag on a click, and the Sub list built
// while the flag is true comes and goes with it.
func TestCollapsibleItem(t *testing.T) {
	open := true
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Sidebar(c, Props{}, func() {
			Content(c, func() {
				Group(c, "Platform", func() {
					Item(c, "Playground", ItemProps{Expanded: &open})
					if open {
						Sub(c, func() { SubItem(c, "History", false) })
					}
				})
			})
		})
	}, 400, 300)
	if !tt.HasText("History") {
		t.Fatal("the open parent's sub list is not drawn")
	}
	if err := tt.Click("Playground"); err != nil {
		t.Fatal(err)
	}
	if open || tt.HasText("History") {
		t.Fatalf("clicking the open parent: open=%v, History shown=%v", open, tt.HasText("History"))
	}
	if err := tt.Click("Playground"); err != nil {
		t.Fatal(err)
	}
	if !open || !tt.HasText("History") {
		t.Fatalf("clicking the closed parent: open=%v, History shown=%v", open, tt.HasText("History"))
	}
}

// While the column folds, the content beside it moves in step: the content's
// left edge follows the animated width frame by frame, not a jump to the
// rail while the column is still wide.
func TestFoldMovesContentInStep(t *testing.T) {
	collapsed := false
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Row(c).Fill().Children(func() {
			Sidebar(c, Props{Collapsed: &collapsed}, func() {
				Header(c, func() { HeaderBar(c, Props{Collapsed: &collapsed}, "Acme", nil) })
			})
			ui.Column(c).Grow(1).FillHeight().Background(ui.RGBA(255, 0, 0, 1))
		})
	}, 700, 400)
	edge := func() int {
		img := tt.Image()
		for x := 0; x < 700; x++ {
			if p := img.RGBAAt(x, 200); p.R > 200 && p.G < 80 {
				return x
			}
		}
		return -1
	}
	open := edge()
	if open < 230 {
		t.Fatalf("the open column ends at %d, want ~240", open)
	}
	if err := tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	mid := edge()
	if mid <= railWidth+2 || mid >= open-2 {
		t.Fatalf("mid-fold the content starts at %d, want between the rail and %d", mid, open)
	}
	tt.Advance(300 * time.Millisecond)
	done := edge()
	if done > railWidth+2 {
		t.Fatalf("folded, the content starts at %d, want the rail's %d", done, railWidth)
	}
}

func TestCollapseModesAndShortcut(t *testing.T) {
	for _, mode := range []string{"icon", "offcanvas", "none"} {
		t.Run(mode, func(t *testing.T) {
			collapsed := false
			p := Props{Collapsed: &collapsed, Collapsible: mode}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				Shortcut(c, p)
				ui.Row(c).Fill().Children(func() {
					Sidebar(c, p, func() {})
					ui.Column(c).Grow(1).FillHeight().Background(ui.RGBA(255, 0, 0, 1))
				})
			}, 600, 200)
			tt.Key(ui.Cmd, ui.KeyB)
			tt.Advance(300 * time.Millisecond)
			if collapsed != (mode != "none") {
				t.Fatalf("shortcut: collapsed=%v, mode=%s", collapsed, mode)
			}
			img := tt.Image()
			edge := -1
			for x := 0; x < 600; x++ {
				if p := img.RGBAAt(x, 100); p.R > 200 && p.G < 80 {
					edge = x
					break
				}
			}
			want := map[string]int{"icon": 48, "offcanvas": 0, "none": 240}[mode]
			if edge < want-2 || edge > want+2 {
				t.Fatalf("%s content starts at %d, want %d", mode, edge, want)
			}
		})
	}
}

func TestContentScrollKeepsFooterVisible(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		Sidebar(c, Props{}, func() {
			Header(c, func() { ui.Text(c, "Header") })
			Content(c, func() {
				for i := 0; i < 30; i++ {
					Item(c, "Row", ItemProps{})
				}
				Item(c, "Last row", ItemProps{})
			})
			Footer(c, func() { ui.Text(c, "Footer") })
		})
	}, 300, 240)
	footer, ok := tt.Find("Footer")
	if !ok || footer.Y+footer.H > 240 {
		t.Fatalf("footer not visible: %+v", footer)
	}
	tt.Wheel(100, 100, 0, 2000)
	tt.Advance(500 * time.Millisecond)
	last, ok := tt.Find("Last row")
	if !ok || last.Y < 0 || last.Y+last.H > footer.Y {
		t.Fatalf("last row not scrolled into the content: %+v, footer %+v", last, footer)
	}
}

func TestRTLSubItemIndentation(t *testing.T) {
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Direction(dir).Fill().Children(func() {
				Sidebar(c, Props{}, func() {
					Content(c, func() {
						Group(c, "", func() {
							Item(c, "Parent", ItemProps{})
							Sub(c, func() { SubItem(c, "Child", false) })
						})
					})
				})
			})
		}, 400, 200)
		parent, ok := tt.AccessByRole(ui.RoleButton, "Parent")
		if !ok {
			t.Fatal("missing parent")
		}
		child, ok := tt.AccessByRole(ui.RoleButton, "Child")
		if !ok {
			t.Fatal("missing child")
		}
		if dir == ui.LeftToRight && child.Bounds.X <= parent.Bounds.X {
			t.Fatalf("LTR child is not indented: %+v %+v", parent.Bounds, child.Bounds)
		}
		if dir == ui.RightToLeft && child.Bounds.X+child.Bounds.W >= parent.Bounds.X+parent.Bounds.W {
			t.Fatalf("RTL child is not indented: %+v %+v", parent.Bounds, child.Bounds)
		}
	}
}

func TestRTLTriggerIconMirrors(t *testing.T) {
	imageFor := func(dir ui.Direction) (*image.RGBA, ui.Rect) {
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Direction(dir).Fill().Children(func() {
				Trigger(c, Props{})
			})
		}, 100, 50)
		trigger, ok := tt.AccessByRole(ui.RoleButton, "Toggle sidebar")
		if !ok {
			t.Fatal("missing trigger")
		}
		return tt.Image(), trigger.Bounds
	}
	ltr, left := imageFor(ui.LeftToRight)
	rtl, right := imageFor(ui.RightToLeft)
	mismatch, ink := 0, 0
	for y := 0; y < 28; y++ {
		for x := 0; x < 28; x++ {
			a := ltr.RGBAAt(int(left.X)+x, int(left.Y)+y).R < 180
			b := rtl.RGBAAt(int(right.X)+27-x, int(right.Y)+27-y).R < 180
			if a || b {
				ink++
			}
			if a != b {
				mismatch++
			}
		}
	}
	if ink == 0 || mismatch*4 > ink {
		t.Fatalf("RTL trigger did not mirror its icon: %d mismatches among %d ink pixels", mismatch, ink)
	}
}
