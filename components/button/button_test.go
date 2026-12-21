package button

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type harness struct {
	t       *testing.T
	tt      *ui.Tester
	clicked bool
}

func newHarness(t *testing.T, p ButtonProps) *harness {
	h := &harness{t: t}
	h.tt = ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			Button("Save", p).OnClick(func() {
				h.clicked = true
			})
		})
	}, 320, 200)
	return h
}

func (h *harness) bounds() ui.Rect {
	h.t.Helper()
	info, ok := h.tt.AccessByRole(ui.RoleButton, "Save")
	if !ok {
		h.t.Fatalf("no button named Save; texts %q", h.tt.Texts())
	}
	return info.Bounds
}

func (h *harness) fill() s.Color {
	h.t.Helper()
	b := h.bounds()
	img := h.tt.Image()
	scale := float32(img.Bounds().Dx()) / 320
	px := img.RGBAAt(int((b.X+5)*scale), int((b.Y+b.H/2)*scale))
	return s.RGB(px.R, px.G, px.B)
}

func (h *harness) center() (float32, float32) {
	b := h.bounds()
	return b.X + b.W/2, b.Y + b.H/2
}

func near(a, b s.Color) bool {
	d := func(x, y uint8) bool {
		diff := int(x) - int(y)
		return diff >= -2 && diff <= 2
	}
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}

// above samples the pixel d DIPs above the button's top edge.
func (h *harness) above(d float32) s.Color {
	h.t.Helper()
	b := h.bounds()
	img := h.tt.Image()
	scale := float32(img.Bounds().Dx()) / 320
	px := img.RGBAAt(int((b.X+b.W/2)*scale), int((b.Y-d)*scale))
	return s.RGB(px.R, px.G, px.B)
}

func TestMouseClickDrawsNoFocusRing(t *testing.T) {
	h := newHarness(t, ButtonProps{})
	x, y := h.center()
	h.tt.MoveTo(ui.Point{X: x, Y: y})
	h.tt.Press(ui.Point{X: x, Y: y}, 0)
	h.tt.Advance(time.Second)
	if got, want := h.above(2), theme.Light().Background; !near(got, want) {
		t.Errorf("after click, above edge = %+v, want background %+v (no ring)", got, want)
	}
}

func TestDefaultPaintsPrimary(t *testing.T) {
	h := newHarness(t, ButtonProps{})
	if got, want := h.fill(), theme.Light().Primary; !near(got, want) {
		t.Errorf("fill = %+v, want Primary %+v", got, want)
	}
}

func TestDefaultFollowsDarkAppearance(t *testing.T) {
	h := newHarness(t, ButtonProps{})
	h.tt.SetDark(true)
	h.tt.Advance(time.Second)
	if got, want := h.fill(), theme.Dark().Primary; !near(got, want) {
		t.Errorf("dark fill = %+v, want dark Primary %+v", got, want)
	}
}

func TestDefaultHoverFadesTo90Percent(t *testing.T) {
	h := newHarness(t, ButtonProps{})
	x, y := h.center()
	h.tt.MoveTo(ui.Point{X: x, Y: y})
	h.tt.Advance(time.Second)
	lt := theme.Light()
	want := theme.Over(lt.Background, lt.Primary.Alpha(0.8))
	if got := h.fill(); !near(got, want) {
		t.Errorf("hover fill = %+v, want primary/80 over background %+v", got, want)
	}
}

func TestGhostHoverPaintsAccent(t *testing.T) {
	h := newHarness(t, ButtonProps{Variant: Ghost})
	x, y := h.center()
	h.tt.MoveTo(ui.Point{X: x, Y: y})
	h.tt.Advance(time.Second)
	if got, want := h.fill(), theme.Light().Muted; !near(got, want) {
		t.Errorf("ghost hover = %+v, want Muted %+v", got, want)
	}
}

func TestSecondaryHoverMixesForeground(t *testing.T) {
	h := newHarness(t, ButtonProps{Variant: Secondary})
	x, y := h.center()
	h.tt.MoveTo(ui.Point{X: x, Y: y})
	h.tt.Advance(time.Second)
	lt := theme.Light()
	want := lt.Secondary.MixOklab(lt.Foreground, 0.05)
	if got := h.fill(); !near(got, want) {
		t.Errorf("secondary hover = %+v, want secondary mixed with foreground 5%% %+v", got, want)
	}
}

func TestHeightsMatchShadcnSizes(t *testing.T) {
	for _, c := range []struct {
		size   Size
		height float32
	}{
		{SizeDefault, 32},
		{SizeXS, 24},
		{SizeSM, 28},
		{SizeLG, 36},
		{SizeIcon, 32},
		{SizeIconXS, 24},
		{SizeIconSM, 28},
		{SizeIconLG, 36},
	} {
		h := newHarness(t, ButtonProps{Size: c.size})
		if got := h.bounds().H; got != c.height {
			t.Errorf("size %v height = %v, want %v", c.size, got, c.height)
		}
	}
}

func TestIconSizesAreSquare(t *testing.T) {
	h := newHarness(t, ButtonProps{Size: SizeIcon})
	b := h.bounds()
	if b.W != 32 || b.H != 32 {
		t.Errorf("icon box = %v×%v, want 32×32", b.W, b.H)
	}
}

func TestReportsClicked(t *testing.T) {
	h := newHarness(t, ButtonProps{})
	if err := h.tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if !h.clicked {
		t.Error("Clicked() did not report the click")
	}
}

func TestDisabledIgnoresPress(t *testing.T) {
	h := newHarness(t, ButtonProps{Disabled: true})
	x, y := h.center()
	h.tt.MoveTo(ui.Point{X: x, Y: y})
	h.tt.Press(ui.Point{X: x, Y: y}, 0)
	h.tt.Advance(time.Second)
	if h.clicked {
		t.Error("disabled button reported a click")
	}
}
