package rime

import (
	"slices"
	"testing"
)

// Clicks on the box over a group go from some to all, to none, and back to the same
// some, until someone changes one of them.
func TestCheckGroup(t *testing.T) {
	const some, all, none = "x-x", "xxx", "---"
	on := func(s string) (out []bool) {
		for _, r := range s {
			out = append(out, r == 'x')
		}
		return out
	}
	for _, tt := range []struct {
		id   string
		do   []string // what someone sets by hand, or "" for a click
		want string
	}{
		{"some to all", []string{some, ""}, all},
		{"to none", []string{some, "", ""}, none},
		{"back to some", []string{some, "", "", ""}, some},
		{"and around", []string{some, "", "", "", "", "", ""}, some},
		{"from none, with nothing to remember", []string{none, ""}, all},
		{"all to none", []string{all, ""}, none},
		{"and back to all", []string{all, "", ""}, all},
		{"another some", []string{some, "", "x--", "", "", ""}, "x--"},
		{"cleared by hand", []string{some, "", none, ""}, all},
	} {
		g, got := new(CheckGroup), []bool{}
		for _, s := range tt.do {
			if s != "" {
				got = on(s)
			} else {
				g.Click(got)
			}
		}
		if !slices.Equal(got, on(tt.want)) {
			t.Errorf("%s: %v, want %s", tt.id, got, tt.want)
		}
	}
}
