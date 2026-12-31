package gocode

import (
	"strings"
	"testing"

	"github.com/vuon9/rime"
)

func TestColors(t *testing.T) {
	src := "package a // é\n\ntype T struct{}\n\nvar s = `one\ntwo`; var n = 1\n\nfunc f() bool { return s != \"\" }"
	c, got := Of(src), map[string]rime.CodeKind{}
	lines := strings.Split(src, "\n")
	if len(c.Colors) != len(lines) {
		t.Fatalf("%d lines of colors, not %d", len(c.Colors), len(lines))
	}
	for i, tokens := range c.Colors {
		at := 0
		for _, tok := range tokens {
			got[lines[i][at:at+tok.Len]] = tok.Kind
			at += tok.Len
		}
		if at != len(lines[i]) {
			t.Errorf("line %d has %d bytes of colors, not %d", i+1, at, len(lines[i]))
		}
	}
	for text, kind := range map[string]rime.CodeKind{"package": rime.CodeKeyword, "// é": rime.CodeComment, "T": rime.CodeType, "`one": rime.CodeString,
		"two`": rime.CodeString, "1": rime.CodeConstant, "f": rime.CodeFunction, "bool": rime.CodeBuiltin, "s": rime.CodeVariable, "(": rime.CodePlain} {
		if k, ok := got[text]; !ok || k != kind {
			t.Errorf("%q is %d, not %d", text, k, kind)
		}
	}
}
