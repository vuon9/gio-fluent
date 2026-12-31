package main

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"go/types"
	"html"
	"html/template"
	"io/fs"
	"slices"
	"strings"
)

// names is what the comments in rime's code say, by name: "Dialog",
// "Theme.Button", "SetSize".
type names struct {
	pkg   *doc.Package
	say   map[string]string
	lists map[string][]facts // what a type has, by its name
}

// facts are what is in a type: its options, its values or its methods.
type facts struct {
	Title string
	Facts []fact
}

type fact struct {
	Name, Type string
	About      template.HTML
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
	n := names{pkg, map[string]string{}, map[string][]facts{}}
	for _, f := range pkg.Funcs {
		n.say[f.Name] = f.Doc
	}
	for _, t := range pkg.Types {
		n.say[t.Name] = t.Doc
		for _, f := range t.Funcs { // that make one
			n.say[f.Name] = f.Doc
		}
		var methods []fact
		for _, m := range t.Methods {
			n.say[t.Name+"."+m.Name] = m.Doc
			methods = append(methods, fact{Name: m.Name, About: template.HTML(pkg.HTML(m.Doc))})
		}
		if t.Name == "Theme" { // they are the parts themselves
			methods = nil
		}
		for _, l := range []facts{{"option", fieldsOf(t.Decl)}, {"value", constsOf(t.Consts)}, {"method", methods}} {
			if len(l.Facts) == 0 {
				continue
			}
			if l.Title = fmt.Sprintf("%d %s", len(l.Facts), l.Title); len(l.Facts) > 1 {
				l.Title += "s"
			}
			n.lists[t.Name] = append(n.lists[t.Name], l)
		}
	}
	return n, nil
}

// fieldsOf are the fields of a struct, each with the comment on it.
func fieldsOf(d *ast.GenDecl) []fact {
	s, ok := d.Specs[0].(*ast.TypeSpec).Type.(*ast.StructType)
	if !ok {
		return nil
	}
	var out []fact
	for _, f := range s.Fields.List {
		about, typ := remark(f.Doc, f.Comment), types.ExprString(f.Type)
		if f.Names == nil {
			out = append(out, fact{Name: typ, About: "Its options are here too."})
			continue
		}
		var all []string
		for _, name := range f.Names {
			all = append(all, name.Name)
		}
		out = append(out, fact{strings.Join(all, ", "), typ, about})
	}
	return out
}

// constsOf are the constants of a type.
func constsOf(groups []*doc.Value) []fact {
	var out []fact
	for _, g := range groups {
		for _, s := range g.Decl.Specs {
			v := s.(*ast.ValueSpec)
			out = append(out, fact{Name: v.Names[0].Name, About: remark(v.Doc, v.Comment)})
		}
	}
	return out
}

// remark is the comment over or behind a line of code, as a sentence.
func remark(over, behind *ast.CommentGroup) template.HTML {
	s := strings.TrimSpace(over.Text() + behind.Text())
	if s == "" {
		return ""
	}
	return template.HTML(html.EscapeString(strings.ToUpper(s[:1]) + s[1:]))
}

type part struct {
	Name  string
	About template.HTML
	Lists []facts
}

// part is what the docs say about name. A name that is gone from rime stops the
// build.
func (n names) part(name string) (part, error) {
	s := n.say[name]
	if s == "" {
		return part{}, fmt.Errorf("rime has no %s, or no comment on it", name)
	}
	return part{name, template.HTML(n.pkg.HTML(s)), n.lists[name]}, nil
}

type entry struct {
	Name, About string
	Lists       []facts
}

// blocks sort what no example shows. What is new and in none of them is in the
// last, so that it is in the docs by itself.
var blocks = []struct{ title, names string }{
	{"A frame", "Theme.Begin Theme.End Theme.Pointer Theme.MenuOpen Theme.SwapLayer Layer"},
	{"The look of an app", "Theme New Accent NewAccent Scheme Shades Schemes SchemeKinds Theme.SetScheme CodeColors CodeTheme CodeThemes Theme.SetCodeTheme NewShaper Theme.SetFonts SetSize Size SetGap PaneGap SetCorners SetSmoothScroll"},
	{"Icons and colors", "Icon IconNames AddIcons VectorPath ParsePath Hex ParseHex"},
	{"Drawing", "Fill Border Shape Panel Middle Blur Appear Ease"},
	{"Pieces of a pane", "Theme.Sheet Theme.SheetPane Theme.PagePane Theme.Under Theme.Edges Theme.Rim Theme.Frost Theme.Tint Theme.Shadow Theme.Corner Theme.Gap Theme.DropZone"},
	{"Text", "Theme.Editor Theme.TextCard TextPlace"},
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

// rest is what no example shows, so a new part is in the docs by itself.
func (n names) rest() []entry {
	shown := map[string]bool{}
	for _, e := range examples() {
		for _, name := range e.Names() {
			shown[name] = true
		}
	}
	var all []string
	for name := range n.say {
		if of, _, ok := strings.Cut(name, "."); !shown[name] && (!ok || of == "Theme") { // the other methods are with their types
			all = append(all, name)
		}
	}
	slices.Sort(all)
	var out []entry
	for _, name := range all {
		e := entry{name, n.pkg.Synopsis(n.say[name]), n.lists[name]}
		if name == "Theme" { // its options are on the page about the look
			e.Lists = nil
		}
		if e.About != "" {
			out = append(out, e)
		}
	}
	return out
}
