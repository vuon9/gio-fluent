package rime

import (
	"fmt"
	"image"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/layout"
)

// TestManyItems lays out the parts that hold a lot with 10,000 items. A frame of
// each has to be ready for a screen of 60 frames a second. check.sh runs it, as
// a computer that does other work too is slower.
func TestManyItems(t *testing.T) {
	if os.Getenv("CHECK") == "" {
		t.Skip("check.sh runs it")
	}
	const n = 10_000
	most := 16 * time.Millisecond
	if os.Getenv("GITHUB_ACTIONS") != "" { // its Macs are a few times slower
		most = 33 * time.Millisecond
	}
	items := make([]MenuItem, n)
	all := make([]string, n)
	tree := Tree{Open: map[string]bool{"all": true}, Items: []TreeItem{{ID: "all", Name: "All", Folder: true}}}
	var notes Toasts
	for i := range items {
		all[i] = fmt.Sprint("Town ", i)
		items[i] = MenuItem{Label: all[i], Hint: "Country"}
		tree.Items[0].Items = append(tree.Items[0].Items, TreeItem{ID: all[i], Name: all[i]})
		if i < 1000 {
			notes.Add(Toast{Title: all[i]})
		}
	}
	cell := func(th *Theme) func(gtx layout.Context, row, col int) layout.Dimensions {
		return func(gtx layout.Context, row, col int) layout.Dimensions {
			return th.Line(Body, th.Fg1, fmt.Sprint(row*100+col)).Layout(gtx)
		}
	}
	none := func(int) bool { return false }
	fit := make([]Column, 12)
	for i := range fit {
		fit[i] = Column{Title: "Sum", Fit: true}
	}
	var (
		closed, open  = Menu{Field: true}, Menu{Field: true, Open: true}
		one, several  = Listbox{}, Listbox{Several: true, Ticks: true, Picked: all}
		combo, chips  = Combobox{}, Combobox{Several: true, Picked: all[:1000]}
		palette       Palette
		spot          = Spotlight{all: true, Open: true}
		plain, fitted Table
		code          Code
		line          = Chart{Series: []Series{{Name: "a", Values: make([]float64, n)}}, Height: 300}
	)
	palette.Show()
	code.Fold = true
	code.SetText(strings.Repeat("if x {\n\ty()\n", n/2))
	for _, tt := range []struct {
		name string
		w    func(gtx layout.Context, th *Theme)
	}{
		{"Table, 12 columns", func(gtx layout.Context, th *Theme) { th.Table(gtx, &plain, make([]Column, 12), n, none, cell(th)) }},
		{"Table, 12 columns with Fit", func(gtx layout.Context, th *Theme) { th.Table(gtx, &fitted, fit, n, none, cell(th)) }},
		{"Listbox", func(gtx layout.Context, th *Theme) { th.Listbox(gtx, &one, items) }},
		{"Listbox, all picked", func(gtx layout.Context, th *Theme) { th.Listbox(gtx, &several, items) }},
		{"Select, closed", func(gtx layout.Context, th *Theme) { th.Menu(gtx, &closed, "", "Pick", items, false) }},
		{"Select, open", func(gtx layout.Context, th *Theme) { th.Menu(gtx, &open, "", "Pick", items, false) }},
		{"Combobox", func(gtx layout.Context, th *Theme) { th.Combobox(gtx, &combo, items) }},
		{"Combobox, 1,000 picked", func(gtx layout.Context, th *Theme) { th.Combobox(gtx, &chips, items) }},
		{"Command palette", func(gtx layout.Context, th *Theme) { th.Palette(gtx, &palette, items) }},
		{"Spotlight", func(gtx layout.Context, th *Theme) { th.Spotlight(gtx, &spot, items) }},
		{"Tree", func(gtx layout.Context, th *Theme) { th.Tree(gtx, &tree) }},
		{"Code", func(gtx layout.Context, th *Theme) { th.CodeView(gtx, &code) }},
		{"Line chart", func(gtx layout.Context, th *Theme) { th.LineChart(gtx, &line) }},
		{"Notifications, 1,000", func(gtx layout.Context, th *Theme) { th.ToastStack(gtx, &notes) }},
	} {
		th := New(true, NewShaper(), Accent{})
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints = layout.Constraints{Max: image.Pt(1200, 800)}
			tt.w(gtx, th)
			return layout.Dimensions{Size: gtx.Constraints.Max}
		}}
		for range 3 {
			s.frame()
		}
		took := make([]time.Duration, 21)
		for i := range took {
			start := time.Now()
			s.frame()
			took[i] = time.Since(start)
		}
		slices.Sort(took)
		mid := took[len(took)/2]
		t.Logf("%-28s %6.2f ms a frame", tt.name, mid.Seconds()*1000)
		if mid > most {
			t.Errorf("%s: a frame takes %v, more than %v", tt.name, mid, most)
		}
	}
}
