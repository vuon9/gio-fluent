package rime

import (
	"slices"
	"testing"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget"
)

// A group of choices is one stop for Tab, and the arrows go through it. With
// one picked, they pick the next. Tabs wait for Enter.
func TestArrows(t *testing.T) {
	const tab, left, right, up, down, home, end = key.NameTab, key.NameLeftArrow, key.NameRightArrow, key.NameUpArrow, key.NameDownArrow, key.NameHome, key.NameEnd
	labels := []string{"One", "Two", "Three", "Four"}
	const loops, stops = false, true
	type group struct {
		bs     []*widget.Clickable
		ts     Tabs
		picked int
	}
	segmented := func(th *Theme, g *group, gtx layout.Context) { th.Segmented(gtx, g.bs, labels, nil, g.picked) }
	fill := func(th *Theme, g *group, gtx layout.Context) { th.SegmentedFill(gtx, g.bs, labels, nil, g.picked) }
	chips := func(th *Theme, g *group, gtx layout.Context) { th.Chips(gtx, g.bs, labels, g.picked, nil) }
	upright := func(th *Theme, g *group, gtx layout.Context) { th.SegmentedUpright(gtx, g.bs, labels, nil, g.picked) }
	tabs := func(th *Theme, g *group, gtx layout.Context) {
		if i := g.ts.Clicked(gtx, 4); i >= 0 {
			g.picked = i
		}
		th.TabRow(gtx, &g.ts, []Tab{{Label: "One"}, {Label: "Two", Off: true}, {Label: "Three", Close: true}, {Label: "Four"}}, g.picked)
		g.bs = []*widget.Clickable{&g.ts.tabs[0], &g.ts.tabs[1], &g.ts.tabs[2], &g.ts.tabs[3]}
	}
	for _, tt := range []struct {
		id     string
		noLoop bool
		tabs   bool
		draw   func(th *Theme, g *group, gtx layout.Context)
		start  int
		keys   []key.Name
		at     int // what has the keys after, -1 for what is after the group
		picked int
	}{
		{"Tab comes in at the picked one", loops, false, segmented, 2, []key.Name{tab}, 2, 2},
		{"and goes out after it", loops, false, segmented, 1, []key.Name{tab, tab}, -1, 1},
		{"right picks the next", loops, false, segmented, 0, []key.Name{tab, right}, 1, 1},
		{"and Tab goes out from there", loops, false, segmented, 0, []key.Name{tab, right, tab}, -1, 1},
		{"left goes around", loops, false, fill, 0, []key.Name{tab, left}, 3, 3},
		{"down and up do too", loops, false, fill, 3, []key.Name{tab, down, down, up}, 0, 0},
		{"End and Home", loops, false, chips, 1, []key.Name{tab, end, home}, 0, 0},
		{"with none picked, only the keys move", loops, false, chips, -1, []key.Name{tab, right, right}, 2, -1},
		{"tabs go past one that is off", loops, true, tabs, 0, []key.Name{tab, right}, 2, 0},
		{"and Enter picks", loops, true, tabs, 0, []key.Name{tab, right, key.NameReturn}, 2, 2},
		{"from the top down", loops, false, upright, 0, []key.Name{tab, down, down}, 2, 2},
		{"NoLoop: stays at the first", stops, false, segmented, 0, []key.Name{tab, left}, 0, 0},
		{"NoLoop: stays at the last", stops, false, chips, 3, []key.Name{tab, right}, 3, 3},
		{"NoLoop: goes on between them", stops, false, segmented, 0, []key.Name{tab, right, right}, 2, 2},
		{"NoLoop: tabs", stops, true, tabs, 3, []key.Name{tab, right}, 3, 3},
		{"Tab goes on to the X of a tab, and out", loops, true, tabs, 2, []key.Name{tab, tab, tab}, -1, 2},
	} {
		t.Run(tt.id, func(t *testing.T) {
			th, after := New(true, NewShaper(), Accent{}), new(widget.Clickable)
			th.NoLoop = tt.noLoop
			g := &group{picked: tt.start}
			for range labels {
				g.bs = append(g.bs, new(widget.Clickable))
			}
			s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions {
				for i, b := range g.bs {
					if !tt.tabs && b.Clicked(gtx) {
						g.picked = i
					}
				}
				return layout.Flex{}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						gtx.Constraints.Max.X = 400
						tt.draw(th, g, gtx)
						return layout.Dimensions{Size: gtx.Constraints.Max}
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Button(gtx, after, Standard, "", "After") }))
			}}
			s.frame()
			s.frame()
			for _, k := range tt.keys {
				s.keys(k)
				s.r.Queue(key.Event{Name: k, State: key.Release})
				s.frame()
			}
			at := slices.IndexFunc(g.bs, func(b *widget.Clickable) bool { return s.r.Source().Focused(b) })
			if at < 0 && !s.r.Source().Focused(after) {
				t.Fatal("the keys are nowhere")
			}
			if at != tt.at || g.picked != tt.picked {
				t.Errorf("the keys are at %d and %d is picked, want %d and %d", at, g.picked, tt.at, tt.picked)
			}
		})
	}
}
