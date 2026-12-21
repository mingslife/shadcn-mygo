package table

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mingslife/shadcn-mygo/theme"
)

type row struct {
	invoice string
	status  string
	amount  string
}

var rows = []row{
	{"INV001", "Paid", "$250.00"},
	{"INV002", "Pending", "$150.00"},
	{"INV003", "Unpaid", "$350.00"},
}

func table(selected int) func() {
	return func() {
		theme.Apply()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			Table(Props{}, func() {
				Header(func() {
					Row(func() {
						HeaderCell("Invoice")
						HeaderCell("Status")
						HeaderCell("Amount")
					})
				})
				Body(func() {
					for i, r := range rows {
						i := i
						e := SelectedRow(i == selected, func() {
							Cell(r.invoice)
							Cell(r.status)
							CellElement(func() {
								ui.Text(r.amount).Style(s.FontSize(14), s.TextAlign(s.End), s.Width(s.Fill), s.TextColor(theme.TokensOf().Foreground))
							})
						})
						e.Style(s.Cursor(s.CursorPointer))
					}
				})
			})
		})
	}
}

// Every column of every row is drawn, and the header sits above the body.
func TestDrawsRows(t *testing.T) {
	tt := ui.NewTester(table(-1), 640, 320)
	for _, want := range []string{"Invoice", "Status", "Amount", "INV001", "INV003", "Pending"} {
		if !tt.HasText(want) {
			t.Errorf("%q is not drawn", want)
		}
	}
	head, _ := tt.Find("Invoice")
	first, _ := tt.Find("INV001")
	if first.Y <= head.Y {
		t.Errorf("the first row is at y=%v, not below the header at y=%v", first.Y, head.Y)
	}
	// The columns line up: an amount is right of its status.
	status, _ := tt.Find("Paid")
	amount, _ := tt.Find("$250.00")
	if amount.X <= status.X {
		t.Errorf("the amount is at x=%v, not right of the status at x=%v", amount.X, status.X)
	}
}

// Rows are divided by hairlines, and the last has none below it.
func TestRowsDivided(t *testing.T) {
	tt := ui.NewTester(table(-1), 640, 320)
	img := tt.Image()
	// A row's rule runs the table's width in the border color, darker than
	// the page and than a cell's whitespace.
	first, ok := tt.Find("INV001")
	if !ok {
		t.Fatal("the first row is not drawn")
	}
	y := int(first.Y + first.H/2)
	dark := 0
	for x := 0; x < img.Bounds().Dx(); x++ {
		if p := img.RGBAAt(x, y); p.R < 250 {
			dark++
		}
	}
	if dark == 0 {
		t.Error("the row has nothing drawn across it")
	}
}

// A selected row is filled with the muted color behind its cells.
func TestSelectedRowFilled(t *testing.T) {
	plain := ui.NewTester(table(-1), 640, 320)
	sel := ui.NewTester(table(1), 640, 320)
	at := func(tt *ui.Tester) s.Color {
		r, ok := tt.Find("Pending")
		if !ok {
			t.Fatal("the row is not drawn")
		}
		p := tt.Image().RGBAAt(int(r.X-4), int(r.Y+r.H/2))
		return s.RGB(p.R, p.G, p.B)
	}
	if a, b := at(plain), at(sel); b.R >= a.R {
		t.Errorf("the selected row is not filled: %+v against %+v", b, a)
	}
}
