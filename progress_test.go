package rime

import (
	"testing"
	"time"

	"gioui.org/layout"
)

// What stands over the bar, and what a screen reader hears.
func TestProgressSays(t *testing.T) {
	for _, tt := range []struct {
		id   string
		p    Progress
		want string
	}{
		{"nothing done", Progress{Label: "Copying"}, "0%"},
		{"some", Progress{Label: "Copying", Done: .42}, "42%"},
		{"not quite done", Progress{Label: "Copying", Done: .999}, "99%"},
		{"done", Progress{Label: "Copying", Done: 1}, "100%"},
		{"more than all", Progress{Label: "Copying", Done: 1.3}, "100%"},
		{"its own words", Progress{Label: "Copying", Done: .25, Value: "3 of 12"}, "3 of 12"},
		{"no known end", Progress{Label: "Copying", Unknown: true}, "Working"},
	} {
		th := New(true, NewShaper(), Accent{})
		s := &window{th: th, w: func(gtx layout.Context) layout.Dimensions { return th.Progress(gtx, &tt.p) }}
		s.frame()
		got := ""
		for _, n := range s.r.AppendSemantics(nil) {
			if n.Desc.Label == "Copying" && n.Desc.Description != "" {
				got = n.Desc.Description
			}
		}
		if got != tt.want {
			t.Errorf("%s: %q, want %q", tt.id, got, tt.want)
		}
	}
}

// The bar is there at once when it first shows, and glides from then on.
func TestProgressGlides(t *testing.T) {
	th, p := New(true, NewShaper(), Accent{}), &Progress{Done: .5}
	s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions { return th.Progress(gtx, p) }}
	step := func(n int) {
		for range n {
			s.now = s.now.Add(16 * time.Millisecond)
			s.frame()
		}
	}
	step(1)
	if p.bar.V != .5 {
		t.Errorf("at first it is at %v, want 0.5", p.bar.V)
	}
	p.Done = .9
	step(2)
	if p.bar.V <= .5 || p.bar.V >= .8 {
		t.Errorf("soon after it is at %v, want it on its way to 0.9", p.bar.V)
	}
	step(60)
	if p.bar.V != .9 {
		t.Errorf("a second later it is at %v, want 0.9", p.bar.V)
	}
	p.Unknown = true
	step(1)
	p.Unknown, p.Done = false, .1
	step(1)
	if p.bar.V > .1 {
		t.Errorf("once it is known it is at %v, want it to start at the left", p.bar.V)
	}
}

// The piece goes over the whole bar, and is gone where it starts again.
func TestUnknownPiece(t *testing.T) {
	was := -1 << 30
	for ms := range int64(1500) {
		from, to := unknownPiece(time.UnixMilli(1500*1000+ms), 200)
		if to-from != 80 || from < was {
			t.Fatalf("after %d ms it is from %d to %d, and was at %d", ms, from, to, was)
		}
		was = from
	}
	if from, to := unknownPiece(time.UnixMilli(1500*1000), 200); to > 0 || was < 199 {
		t.Errorf("it starts at %d to %d, and ends at %d", from, to, was)
	}
}

// It asks for frames only while something moves in it.
func TestProgressMoves(t *testing.T) {
	for _, tt := range []struct {
		id    string
		p     Progress
		moves bool
	}{
		{"not begun", Progress{}, false},
		{"going on", Progress{Done: .4}, true},
		{"done", Progress{Done: 1}, false},
		{"no known end", Progress{Unknown: true}, true},
		{"how full it is", Progress{Done: .4, Full: true}, false},
	} {
		th := New(true, NewShaper(), Accent{})
		s := &window{th: th, now: time.Unix(1000, 0), w: func(gtx layout.Context) layout.Dimensions { return th.Progress(gtx, &tt.p) }}
		for range 3 {
			s.frame()
			s.r.WakeupTime()
		}
		s.frame()
		if _, moves := s.r.WakeupTime(); moves != tt.moves {
			t.Errorf("%s: it asks for a frame %v, want %v", tt.id, moves, tt.moves)
		}
	}
}
