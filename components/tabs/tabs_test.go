package tabs

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestClickChoosesTab(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Children(func() {
			Tabs(c, &selected, []string{"Account", "Password"})
		})
	}, 320, 200)
	if err := tt.Click("Password"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Errorf("selected = %d, want 1", selected)
	}
}

func TestNavigationAndAccessibility(t *testing.T) {
	for _, tc := range []struct {
		name                string
		props               Props
		dir                 ui.Direction
		forward, back, skip ui.Key
	}{
		{"horizontal", Props{}, ui.LeftToRight, ui.KeyRight, ui.KeyLeft, ui.KeyDown},
		{"rtl", Props{Line: true}, ui.RightToLeft, ui.KeyLeft, ui.KeyRight, ui.KeyDown},
		{"vertical", Props{Vertical: true}, ui.LeftToRight, ui.KeyDown, ui.KeyUp, ui.KeyRight},
		{"vertical rtl", Props{Vertical: true, Line: true}, ui.RightToLeft, ui.KeyDown, ui.KeyUp, ui.KeyLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := 0
			items := []Item{{Label: "One"}, {Label: "Two", Disabled: true}, {Label: "Three"}, {Label: "Four", Disabled: true}}
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Direction(tc.dir).Padding(12).Children(func() {
					WithProps(c, &selected, items, tc.props)
				})
			}, 400, 200)
			if err := tt.Click("One"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, tc.skip)
			if selected != 0 || !tt.Focused("One") {
				t.Fatalf("cross-axis key changed selection or focus: %d", selected)
			}
			tt.Key(0, tc.forward)
			if selected != 2 || !tt.Focused("Three") {
				t.Fatalf("forward should skip disabled: selected=%d, focused=%v", selected, tt.Focused("Three"))
			}
			tt.Key(0, tc.forward)
			if selected != 0 || !tt.Focused("One") {
				t.Fatalf("forward should wrap: selected=%d", selected)
			}
			tt.Key(0, tc.back)
			if selected != 2 || !tt.Focused("Three") {
				t.Fatalf("back should wrap: selected=%d", selected)
			}
			tt.Key(0, ui.KeyHome)
			if selected != 0 || !tt.Focused("One") {
				t.Fatalf("Home: selected=%d", selected)
			}
			tt.Key(0, ui.KeyEnd)
			if selected != 2 || !tt.Focused("Three") {
				t.Fatalf("End: selected=%d", selected)
			}
			_ = tt.Click("Two")
			if selected != 2 {
				t.Fatalf("disabled click selected %d", selected)
			}
			tab, ok := tt.AccessByRole(ui.RoleTab, "Three")
			if !ok || !tab.Selected || tab.Checked {
				t.Errorf("selected tab accessibility: %+v, found %v", tab, ok)
			}
			one, ok := tt.AccessByRole(ui.RoleTab, "One")
			if !ok || one.Selected {
				t.Errorf("unselected tab accessibility: %+v, found %v", one, ok)
			}
			disabled, ok := tt.AccessByRole(ui.RoleTab, "Two")
			if !ok || !disabled.Disabled || disabled.Selected {
				t.Errorf("disabled tab accessibility: %+v, found %v", disabled, ok)
			}
			list, ok := tt.AccessByRole(ui.RoleTabList, "")
			if !ok || list.Vertical != tc.props.Vertical || list.Horizontal == tc.props.Vertical {
				t.Errorf("list orientation: %+v, found %v", list, ok)
			}
		})
	}
}

func TestLayoutIconsAndLine(t *testing.T) {
	icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/></svg>`))
	render := func(p Props, dir ui.Direction, withIcon bool) (*ui.Tester, ui.Rect, ui.Rect) {
		selected := 0
		items := []Item{{Label: "One"}, {Label: "Three"}}
		if withIcon {
			items[0].Icon = icon
		}
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Direction(dir).Padding(16).Children(func() {
				WithProps(c, &selected, items, p)
			})
		}, 400, 200)
		a, _ := tt.Find("One")
		b, _ := tt.Find("Three")
		return tt, a, b
	}
	plain, a, b := render(Props{}, ui.LeftToRight, false)
	if b.X <= a.X {
		t.Errorf("horizontal layout: %+v, %+v", a, b)
	}
	_, a, b = render(Props{}, ui.RightToLeft, false)
	if b.X >= a.X {
		t.Errorf("RTL layout: %+v, %+v", a, b)
	}
	_, a, b = render(Props{Vertical: true}, ui.LeftToRight, false)
	if b.Y <= a.Y {
		t.Errorf("vertical layout: %+v, %+v", a, b)
	}
	withIcon, _, _ := render(Props{}, ui.LeftToRight, true)
	line, _, _ := render(Props{Line: true}, ui.LeftToRight, false)
	if bytes.Equal(plain.Image().Pix, withIcon.Image().Pix) {
		t.Error("icon did not affect rendering")
	}
	if bytes.Equal(plain.Image().Pix, line.Image().Pix) {
		t.Error("line variant did not affect rendering")
	}
}

func TestEmptyAndDisabledSelection(t *testing.T) {
	selected := 99
	items := []Item{{Label: "Disabled", Disabled: true}, {Label: "Also disabled", Disabled: true}}
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		WithProps(c, &selected, items, Props{})
	}, 300, 100)
	if selected != 1 {
		t.Fatalf("out-of-range selection = %d, want 1", selected)
	}
	_ = tt.Click("Disabled")
	tt.Key(0, ui.KeyRight)
	if selected != 1 {
		t.Fatalf("all-disabled list changed selection to %d", selected)
	}
	selected = 7
	ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		WithProps(c, &selected, nil, Props{})
	}, 300, 100)
	if selected != 7 {
		t.Fatalf("empty list changed selection to %d", selected)
	}
}

func TestChangedAndTabFocus(t *testing.T) {
	selected, changes, callbacks := 0, 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Children(func() {
			list := Tabs(c, &selected, []string{"One", "Two", "Three"})
			list.OnChange(func() { callbacks++ })
			if list.Changed() {
				changes++
			}
			ui.ButtonBase(c).Label("After").Children(func() { ui.Text(c, "After") })
		})
	}, 400, 120)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("One") {
		t.Fatal("Tab should focus the selected tab")
	}
	tt.Key(0, ui.KeyRight)
	if selected != 1 || changes != 1 || !tt.Focused("Two") {
		t.Fatalf("arrow: selected=%d changes=%d focused=%v", selected, changes, tt.Focused("Two"))
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Fatal("Tab should leave the tab list")
	}
	if err := tt.Click("Three"); err != nil {
		t.Fatal(err)
	}
	if selected != 2 || changes != 2 {
		t.Fatalf("click: selected=%d changes=%d", selected, changes)
	}
	if callbacks != 2 {
		t.Errorf("OnChange callbacks = %d, want 2", callbacks)
	}
	tt.Click("Three")
	if changes != 2 {
		t.Fatalf("clicking selected tab reported a change: %d", changes)
	}
}

func TestVerticalTabsFillList(t *testing.T) {
	selected := 0
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Padding(12).Children(func() {
			WithProps(c, &selected, []Item{{Label: "A"}, {Label: "Longer label"}}, Props{Vertical: true})
		})
	}, 300, 160)
	a, _ := tt.AccessByRole(ui.RoleTab, "A")
	b, _ := tt.AccessByRole(ui.RoleTab, "Longer label")
	if a.Bounds.W < b.Bounds.W-1 || a.Bounds.W <= 0 {
		t.Errorf("vertical tab widths differ: %+v, %+v", a.Bounds, b.Bounds)
	}
}

func TestLineIndicator(t *testing.T) {
	for _, tc := range []struct {
		name string
		p    Props
		dir  ui.Direction
	}{
		{"horizontal", Props{Line: true}, ui.LeftToRight},
		{"vertical", Props{Line: true, Vertical: true}, ui.LeftToRight},
		{"vertical rtl", Props{Line: true, Vertical: true}, ui.RightToLeft},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := 0
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Apply(c)
				ui.Column(c).Direction(tc.dir).Padding(20).Children(func() {
					WithProps(c, &selected, []Item{{Label: "One"}, {Label: "Two"}}, tc.p)
				})
			}, 300, 180)
			tab, ok := tt.AccessByRole(ui.RoleTab, "One")
			if !ok {
				t.Fatal("tab missing")
			}
			r := tab.Bounds
			x, y := int(r.X+r.W/2), int(r.Y+r.H+4)
			if tc.p.Vertical {
				x, y = int(r.X+r.W+3), int(r.Y+r.H/2)
				if tc.dir == ui.RightToLeft {
					x = int(r.X - 4)
				}
			}
			img := tt.Image()
			if img.RGBAAt(x, y) == img.RGBAAt(1, 1) {
				t.Errorf("selected line missing at %d,%d, tab %+v", x, y, r)
			}
		})
	}
}
