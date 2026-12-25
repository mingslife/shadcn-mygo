package typography

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestParagraphLineHeight(t *testing.T) {
	tt := ui.NewTester(func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { P("Paragraph") })
	}, 300, 100)
	b, ok := tt.Find("Paragraph")
	if !ok {
		t.Fatal("paragraph not found")
	}
	if b.H != 28 {
		t.Fatalf("paragraph line height = %v, want 28", b.H)
	}
}

func TestHeadingTightSpacing(t *testing.T) {
	const text = "Heading spacing"
	measure := func(heading bool) float32 {
		tt := ui.NewTester(func() {
			theme.Apply()
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Start)).Children(func() {
				if heading {
					H1(text)
				} else {
					ui.Text(text).Style(s.FontSize(36), s.FontWeight(800))
				}
			})
		}, 500, 100)
		b, ok := tt.Find(text)
		if !ok {
			t.Fatal("heading not found")
		}
		return b.W
	}
	tight, normal := measure(true), measure(false)
	if tight >= normal {
		t.Fatalf("tight heading width = %v, normal width = %v", tight, normal)
	}
}
