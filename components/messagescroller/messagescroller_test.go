package messagescroller

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func harness(count *ui.Signal[int]) (*ui.Tester, *ui.ScrollState) {
	s := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() {
			ui.Column().Style(style.Width(300), style.Height(160)).Children(func() {
				Scroller(s, count, func() {
					ui.Column().Style(style.Gap(8), style.Width(style.Fill), style.Padding(8)).Children(func() {
						ui.Dynamic(func() {
							for i := 0; i < count.Get(); i++ {
								ui.Text("Message " + string(rune('A'+i))).Style(style.FontSize(14))
							}
						})
					})
				})
			})
		})
	}, 400, 260)
	return tt, s
}

func TestSticksToFoot(t *testing.T) {
	count := ui.NewSignal(12)
	tt, s := harness(count)
	tt.Advance(400 * time.Millisecond)
	if s.Y() < s.MaxY()-1 {
		t.Fatalf("the feed did not open at the foot: Y=%v MaxY=%v", s.Y(), s.MaxY())
	}
	count.Set(16)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if s.Y() < s.MaxY()-1 {
		t.Fatalf("growth did not keep the foot: Y=%v MaxY=%v", s.Y(), s.MaxY())
	}
}

func TestJumpButton(t *testing.T) {
	count := ui.NewSignal(12)
	tt, s := harness(count)
	tt.Advance(400 * time.Millisecond)
	s.ScrollTo(0, 0)
	tt.Frame()
	if _, ok := tt.Find("Scroll to end"); !ok {
		t.Fatal("the jump button is not shown away from the foot")
	}
	count.Set(16)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if s.Y() > 1 {
		t.Fatalf("the reader was pulled down: Y=%v", s.Y())
	}
	if err := tt.Click("Scroll to end"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if s.Y() < s.MaxY()-1 {
		t.Fatalf("the jump did not reach the foot: Y=%v MaxY=%v", s.Y(), s.MaxY())
	}
	if _, ok := tt.Find("Scroll to end"); ok {
		t.Error("the jump button stayed at the foot")
	}
}
