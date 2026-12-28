// Package gocode finds the colors of Go code, for the gallery.
package gocode

import (
	"go/scanner"
	"go/token"
	"strings"

	"github.com/vuon9/rime"
)

var names = map[string]rime.CodeKind{
	"true": rime.CodeConstant, "false": rime.CodeConstant, "nil": rime.CodeConstant, "iota": rime.CodeConstant,
	"string": rime.CodeType, "bool": rime.CodeType, "byte": rime.CodeType, "rune": rime.CodeType, "error": rime.CodeType,
	"any": rime.CodeType, "int": rime.CodeType, "int64": rime.CodeType, "float32": rime.CodeType, "float64": rime.CodeType,
}

// Of is a Code of Go source, in colors.
func Of(src string) *rime.Code {
	c := new(rime.Code)
	c.SetText(src)
	c.Colors = colors(src)
	return c
}

func colors(src string) [][]rime.CodeToken {
	lines, at := [][]rime.CodeToken{nil}, 0
	add := func(text string, kind rime.CodeKind) {
		at += len(text)
		for i, part := range strings.Split(text, "\n") {
			if i > 0 {
				lines = append(lines, nil)
			}
			lines[len(lines)-1] = append(lines[len(lines)-1], rime.CodeToken{Len: len(part), Kind: kind})
		}
	}
	var s scanner.Scanner
	files := token.NewFileSet()
	file := files.AddFile("", -1, len(src))
	s.Init(file, []byte(src), nil, scanner.ScanComments)
	before := token.ILLEGAL
	for {
		pos, tok, text := s.Scan()
		if tok == token.EOF {
			add(src[at:], rime.CodePlain)
			return lines
		}
		if tok == token.SEMICOLON { // often one that is not in the text
			before = tok
			continue
		}
		from := file.Offset(pos)
		add(src[at:from], rime.CodePlain)
		kind := rime.CodePlain
		switch {
		case tok == token.COMMENT:
			kind = rime.CodeComment
		case tok.IsKeyword():
			kind = rime.CodeKeyword
		case tok == token.STRING || tok == token.CHAR:
			kind = rime.CodeString
		case tok == token.INT || tok == token.FLOAT:
			kind = rime.CodeConstant
		case tok == token.IDENT && names[text] != rime.CodePlain:
			kind = names[text]
		case tok == token.IDENT && before == token.TYPE:
			kind = rime.CodeType
		case tok == token.IDENT && strings.HasPrefix(src[from+len(text):], "("):
			kind = rime.CodeFunction
		case tok.IsOperator():
			text = tok.String()
		}
		add(text, kind)
		before = tok
	}
}
