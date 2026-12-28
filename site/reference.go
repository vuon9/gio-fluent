package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"html/template"
	"io/fs"
	"slices"
	"strings"
)

// names is what the comments in rime's code say, by name: "Dialog",
// "Theme.Button".
type names struct {
	pkg *doc.Package
	say map[string]string
}

func reference() (names, error) {
	paths, err := fs.Glob(root, "*.go")
	if err != nil {
		return names{}, err
	}
	fset := token.NewFileSet()
	var parsed []*ast.File
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		b, err := fs.ReadFile(root, p)
		if err != nil {
			return names{}, err
		}
		f, err := parser.ParseFile(fset, p, b, parser.ParseComments)
		if err != nil {
			return names{}, err
		}
		parsed = append(parsed, f)
	}
	pkg, err := doc.NewFromFiles(fset, parsed, "github.com/vuon9/rime")
	if err != nil {
		return names{}, err
	}
	n := names{pkg, map[string]string{}}
	for _, t := range pkg.Types {
		n.say[t.Name] = t.Doc
		for _, m := range t.Methods {
			n.say[t.Name+"."+m.Name] = m.Doc
		}
	}
	return n, nil
}

// about is the comment on name. A name that is gone from rime stops the build.
func (n names) about(name string) (template.HTML, error) {
	s := n.say[name]
	if s == "" {
		return "", fmt.Errorf("rime has no %s, or no comment on it", name)
	}
	return template.HTML(n.pkg.HTML(s)), nil
}

type entry struct{ Name, About string }

// blocks sort what no example shows. What is new and in none of them is in the
// last, so that it is in the docs by itself.
var blocks = []struct{ title, names string }{
	{"A frame", "Begin End Pointer MenuOpen SwapLayer"},
	{"Pieces of a pane", "Sheet SheetPane PagePane Under Edges Rim Frost Tint Shadow Corner Gap DropZone"},
	{"Text", "Editor SetFonts TextCard"},
	{"Others", ""},
}

type block struct {
	Title   string
	Entries []entry
}

func (n names) blocks() []block {
	out := make([]block, len(blocks))
	for i, b := range blocks {
		out[i].Title = b.title
	}
	for _, e := range n.rest() {
		at := len(blocks) - 1
		for i, b := range blocks {
			if slices.Contains(strings.Fields(b.names), e.Name) {
				at = i
			}
		}
		out[at].Entries = append(out[at].Entries, e)
	}
	return out
}

// rest is the methods of Theme that no example shows, so a new part is in
// the docs by itself.
func (n names) rest() []entry {
	shown := map[string]bool{}
	for _, e := range examples() {
		for _, name := range e.Names() {
			shown[strings.TrimPrefix(name, "Theme.")] = true
		}
	}
	var out []entry
	for _, t := range n.pkg.Types {
		if t.Name != "Theme" {
			continue
		}
		for _, m := range t.Methods {
			if s := n.pkg.Synopsis(m.Doc); s != "" && !shown[m.Name] {
				out = append(out, entry{m.Name, s})
			}
		}
	}
	return out
}
