package typography

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

func TestParagraphLineHeight(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Apply(c)
		ui.Column(c).Fill().Children(func() { P(c, "Paragraph") })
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
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Apply(c)
			ui.Column(c).Fill().AlignItems(ui.Start).Children(func() {
				if heading {
					H1(c, text)
				} else {
					ui.Text(c, text).FontSize(36).FontWeight(800)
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
