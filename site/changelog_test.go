package main

import (
	"reflect"
	"testing"
	"testing/fstest"
)

// The newest version comes first, by its date and not by its name, and what is
// not out yet is over all others.
func TestReleases(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	root = fstest.MapFS{
		"site/changelog/v0.9.0.html":  file("2027-01-02 Nine\n<p>9</p>"),
		"site/changelog/v0.9.0.txt":   file("A fix\n"),
		"site/changelog/v0.9.1.html":  file("2027-01-02 Nine again\n<p>9.1</p>"),
		"site/changelog/v0.9.1.txt":   file(""),
		"site/changelog/v0.10.0.html": file("2027-02-03 Ten\n<p>10</p>"),
		"site/changelog/v0.10.0.txt":  file("Menus (all of them) (#12)\nA drawer (#11)\n"),
		"site/changelog/v0.11.0.html": file("draft Eleven\n<p>11</p>"),
		"site/changelog/v0.11.0.txt":  file(""),
	}
	got, err := releases()
	if err != nil {
		t.Fatal(err)
	}
	want := []published{
		{"v0.11.0", "Eleven", "", "<p>11</p>", nil},
		{"v0.10.0", "Ten", "February 3, 2027", "<p>10</p>", []change{{"Menus (all of them)", "12"}, {"A drawer", "11"}}},
		{"v0.9.1", "Nine again", "January 2, 2027", "<p>9.1</p>", nil},
		{"v0.9.0", "Nine", "January 2, 2027", "<p>9</p>", []change{{"A fix", ""}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got:\n%v\nwant:\n%v", got, want)
	}
	if v := latest(got); v != "v0.10.0" { // the header has it
		t.Errorf("the latest that is out is %s, not v0.10.0", v)
	}
}
