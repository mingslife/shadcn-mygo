package progress

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func render(t *testing.T, build func(c *ui.Context), w, h int) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Center().Background(theme.TokensOf(c).Background).Children(func() {
			build(c)
		})
	}, w, h)
	tt.Advance(time.Second)
	return tt
}

// The bar fills from the start and leaves the rest of the track in the muted
// color.
func TestFillAtHalf(t *testing.T) {
	tt := render(t, func(c *ui.Context) {
		Progress(c, 50).Width(200)
	}, 320, 100)
	img := tt.Image()
	s := float32(img.Bounds().Dx()) / 320
	y := int((50 - 2) * s)
	// Sample a quarter in (filled) and three quarters in (empty).
	filled := img.RGBAAt(int(150*s), y)
	empty := img.RGBAAt(int(250*s), y)
	gotFill := ui.RGB(filled.R, filled.G, filled.B)
	gotEmpty := ui.RGB(empty.R, empty.G, empty.B)
	tk := theme.Light()
	d := func(x, y uint8) bool { v := int(x) - int(y); return v >= -3 && v <= 3 }
	if !d(gotFill.R, tk.Primary.R) || !d(gotFill.G, tk.Primary.G) || !d(gotFill.B, tk.Primary.B) {
		t.Errorf("filled = %+v, want Primary %+v", gotFill, tk.Primary)
	}
	if !d(gotEmpty.R, tk.Muted.R) || !d(gotEmpty.G, tk.Muted.G) || !d(gotEmpty.B, tk.Muted.B) {
		t.Errorf("empty = %+v, want Muted %+v", gotEmpty, tk.Muted)
	}
}

// The label row sits above the track: label at the start, percentage at the
// end.
func TestLabelAndValue(t *testing.T) {
	tt := render(t, func(c *ui.Context) {
		With(c, 56, Props{Label: "Upload progress", ShowValue: true}).Width(320)
	}, 360, 120)
	if !tt.HasText("Upload progress") {
		t.Fatal("label not drawn")
	}
	if !tt.HasText("56%") {
		t.Fatal("value not drawn")
	}
	label, _ := tt.Find("Upload progress")
	value, _ := tt.Find("56%")
	if value.X <= label.X {
		t.Errorf("value at x=%v is not after label at x=%v", value.X, label.X)
	}
}

// ValueText replaces the formatted percentage, as localized numerals do.
func TestValueText(t *testing.T) {
	tt := render(t, func(c *ui.Context) {
		With(c, 56, Props{Label: "تقدم الرفع", ShowValue: true, ValueText: "٥٦%"}).Width(320)
	}, 360, 120)
	if !tt.HasText("٥٦%") {
		t.Fatal("custom value text not drawn")
	}
	if tt.HasText("56%") {
		t.Fatal("default percentage shown beside the custom text")
	}
}

// The track exposes its range and current value to assistive technology.
func TestAccessibleProgress(t *testing.T) {
	tt := render(t, func(c *ui.Context) {
		With(c, 40, Props{Label: "Upload progress", ShowValue: true}).Width(320)
	}, 360, 120)
	info, ok := tt.AccessByRole(ui.RoleProgress, "Upload progress")
	if !ok {
		t.Fatal("no progress element named Upload progress")
	}
	if info.Now != 40 || info.Max != 100 {
		t.Errorf("range = %v..%v now %v, want 0..100 now 40", info.Min, info.Max, info.Now)
	}
}
