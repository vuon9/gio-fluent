package widget

import "testing"

func TestExpandTabs(t *testing.T) {
	got, m := expandTabs("a\tb")
	want := "a    b"
	if got != want {
		t.Fatalf("expanded %q, want %q", got, want)
	}
	if len(m) != 7 || m[0] != 0 || m[1] != 1 || m[2] != 1 || m[3] != 1 || m[4] != 1 || m[5] != 2 || m[6] != 3 {
		t.Fatalf("map %v", m)
	}
}
