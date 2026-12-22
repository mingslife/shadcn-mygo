package sidebar

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

const reflow = 250 * time.Millisecond

type harness struct {
	tt        *ui.Tester
	collapsed *ui.Signal[bool]
	page      *ui.Signal[string]
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	h := &harness{
		collapsed: ui.NewSignal(false),
		page:      ui.NewSignal("Home"),
	}
	props := Props{Collapsed: h.collapsed}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Sidebar(props, func() {
				Header(func() {
					HeaderBar(props, "Acme", nil)
				})
				Content(func() {
					Group("Platform", func() {
						for _, name := range []string{"Home", "Settings"} {
							name := name
							Item(name, ItemProps{
								Active: h.page.Get() == name, Collapsed: h.collapsed,
							}).OnClick(func() {
								h.page.Set(name)
							})
						}
					})
					Separator()
					Group("", func() {
						Sub(func() {
							SubItem("Nested", false)
						})
					})
				})
				Footer(func() {
					Item("Account", ItemProps{Collapsed: h.collapsed})
				})
			})
		})
	}, 700, 400)
	return h
}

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
	if h.page.Get() != "Settings" {
		t.Errorf("clicking Settings left the page at %q", h.page.Get())
	}
}

func TestFold(t *testing.T) {
	h := newHarness(t)
	edge := func() float32 {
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
	if !h.collapsed.Get() {
		t.Fatal("the fold control did not fold the sidebar")
	}
	h.tt.Advance(2 * reflow)
	folded := edge()
	if folded <= 0 || folded >= open {
		t.Errorf("the folded rail ends at x=%v, not left of the open column's %v", folded, open)
	}
	if err := h.tt.Click("Toggle sidebar"); err != nil {
		t.Fatal(err)
	}
	h.tt.Advance(2 * reflow)
	if h.collapsed.Get() {
		t.Fatal("the fold control did not unfold the sidebar")
	}
	if !h.tt.HasText("Home") {
		t.Error("the label does not come back when the sidebar unfolds")
	}
}

func TestFoldedItemPaintsNoLabel(t *testing.T) {
	for _, c := range []bool{false, true} {
		collapsed := ui.NewSignal(c)
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				Sidebar(Props{Collapsed: collapsed}, func() {
					Content(func() {
						Group("", func() {
							Item("Home", ItemProps{Collapsed: collapsed})
						})
					})
				})
			})
		}, 400, 200)
		img := tt.Image()
		ink := 0
		for y := 8; y < 40; y++ {
			for x := 8; x < 40; x++ {
				if p := img.RGBAAt(x, y); p.R < 200 {
					ink++
				}
			}
		}
		if c && ink > 0 {
			t.Errorf("the folded button paints %d dark pixels, want none", ink)
		}
		if !c && ink == 0 {
			t.Error("the open button paints no label")
		}
	}
}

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

func TestCollapsibleItem(t *testing.T) {
	open := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		theme.Apply()
		Sidebar(Props{}, func() {
			Content(func() {
				Group("Platform", func() {
					Item("Playground", ItemProps{Expanded: open})
					ui.Show(open, func() {
						Sub(func() { SubItem("History", false) })
					})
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
	if open.Get() || tt.HasText("History") {
		t.Fatalf("clicking the open parent: open=%v, History shown=%v", open.Get(), tt.HasText("History"))
	}
	if err := tt.Click("Playground"); err != nil {
		t.Fatal(err)
	}
	if !open.Get() || !tt.HasText("History") {
		t.Fatalf("clicking the closed parent: open=%v, History shown=%v", open.Get(), tt.HasText("History"))
	}
}

func TestFoldMovesContentInStep(t *testing.T) {
	collapsed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Sidebar(Props{Collapsed: collapsed}, func() {
				Header(func() { HeaderBar(Props{Collapsed: collapsed}, "Acme", nil) })
			})
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Background(s.RGBA(255, 0, 0, 1)))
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
