// Command site writes the pages of rimeui.dev, but for the gallery, to the
// folder given. Run it from the root of the repository: go run ./site <folder>
package main

import (
	"fmt"
	"go/scanner"
	"go/token"
	"html"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

// root is the repository.
var root = os.DirFS(".")

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: site <folder>")
	}
	if err := write(os.Args[1]); err != nil {
		log.Fatal(err)
	}
}

// write writes the pages to out.
func write(out string) error {
	first, err := fs.ReadFile(root, "site/first/main.go")
	if err != nil {
		return err
	}
	ref, err := reference()
	if err != nil {
		return err
	}
	logo, err := fs.ReadFile(root, "images/rime.svg")
	if err != nil {
		return err
	}
	_, window, _ := strings.Cut(string(first), "\n") // without its comment
	page := template.Must(template.New("").Funcs(template.FuncMap{"code": code, "icon": icon, "about": ref.about}).ParseFS(root, "site/*.html"))
	for path, name := range map[string]string{"index.html": "intro.html", "docs/index.html": "docs.html"} {
		var b strings.Builder
		if err := page.ExecuteTemplate(&b, name, map[string]any{"Slides": slides, "Examples": examples, "First": window, "Rest": ref.rest()}); err != nil {
			return err
		}
		if err := put(out, path, []byte(b.String())); err != nil {
			return err
		}
	}
	if err := put(out, "rime.svg", logo); err != nil {
		return err
	}
	for _, dir := range []string{"style.css", "analytics.js", "pictures"} {
		err := fs.WalkDir(root, "site/"+dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			b, err := fs.ReadFile(root, path)
			if err != nil {
				return err
			}
			return put(out, strings.TrimPrefix(path, "site/"), b)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// slides are the gallery's pages on the home page, after the video. pictures.sh
// draws them.
var slides = []slide{
	{"Agent chat", "agent-chat", "A chat with steps, code, and a question that waits for an answer"},
	{"Table", "table", "A table with search, a filter, and rows to pick"},
	{"Code", "code", "A file to read, in colors, with line numbers"},
	{"Form", "form", "A form with fields, choices, and a menu"},
	{"Settings", "settings", "Settings in groups, with switches, menus, and the status of each connection"},
	{"Command palette", "command-palette", "A palette that finds a command by a part of its name"},
}

type slide struct{ Title, ID, Alt string }

func put(out, path string, b []byte) error {
	path = filepath.Join(out, path)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// icon is one of rime's own icons, icons.txt.
func icon(name string) (template.HTML, error) {
	all, err := fs.ReadFile(root, "icons.txt")
	if err != nil {
		return "", err
	}
	_, path, ok := strings.Cut(string(all), "\n"+name+" ")
	if !ok {
		return "", fmt.Errorf("icons.txt has no %s", name)
	}
	path, _, _ = strings.Cut(path, "\n")
	return template.HTML(`<svg viewBox="0 0 20 20" aria-hidden="true"><path d="` + path + `"/></svg>`), nil
}

// Source is the code of an example.
func (e example) Source() string {
	all, err := fs.ReadFile(root, "site/examples.go")
	if err != nil {
		panic(err)
	}
	_, s, ok := strings.Cut(string(all), "//doc:"+e.id+"\n")
	if !ok {
		panic("no code for " + e.id)
	}
	s, _, _ = strings.Cut(s, "\n//doc:end")
	return s
}

func (e example) ID() string      { return e.id }
func (e example) Title() string   { return e.title }
func (e example) Names() []string { return strings.Fields(e.names) }
func (e example) Width() int      { return e.size.X }
func (e example) Height() int     { return e.size.Y }

// code is Go code as HTML, its keywords, strings and comments marked.
func code(src string) template.HTML {
	var s scanner.Scanner
	fset := token.NewFileSet()
	f := fset.AddFile("", -1, len(src))
	s.Init(f, []byte(src), nil, scanner.ScanComments)
	var b strings.Builder
	at := 0
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		class := ""
		switch {
		case tok.IsKeyword():
			class = "k"
		case tok == token.STRING || tok == token.CHAR || tok == token.INT || tok == token.FLOAT:
			class = "s"
		case tok == token.COMMENT:
			class = "c"
		}
		if class == "" {
			continue
		}
		start := f.Offset(pos)
		b.WriteString(html.EscapeString(src[at:start]))
		b.WriteString(`<span class="` + class + `">` + html.EscapeString(lit) + `</span>`)
		at = start + len(lit)
	}
	b.WriteString(html.EscapeString(src[at:]))
	return template.HTML(strings.ReplaceAll(strings.TrimSpace(b.String()), "\t", "    "))
}
