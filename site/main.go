// Command site writes the pages of rimeui.dev, but for the gallery, to the
// folder given. Run it from the root of the repository: go run ./site <folder>
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/scanner"
	"go/token"
	"html"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"slices"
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
	big, err := fs.ReadFile(root, "site/window/main.go")
	if err != nil {
		return err
	}
	_, whole, _ := strings.Cut(string(big), "\n")
	see, err := fs.ReadFile(root, "site/window/main_test.go")
	if err != nil {
		return err
	}
	test := string(see)
	versions, err := releases()
	if err != nil {
		return err
	}
	page := template.Must(template.New("").Funcs(template.FuncMap{"code": code, "icon": icon, "stylesheet": stylesheet, "video": video, "part": ref.part, "example": shown}).ParseFS(root, "site/*.html"))
	for _, p := range pages {
		var b strings.Builder
		if err := page.ExecuteTemplate(&b, p.file, map[string]any{"Page": p.name, "Version": latest(versions), "Title": p.title, "Tab": p.tab, "About": p.about, "Address": address + p.path, "Moved": moved,
			"ExamplePages": examplePages, "Groups": groups, "Finds": finds, "Helpers": source("helpers"), "First": window, "Whole": whole, "Test": test, "IconNames": iconNames(), "Look": source("look"), "SizeSwitch": source("size-switch"), "Blocks": ref.blocks(), "Releases": versions}); err != nil {
			return err
		}
		if err := put(out, p.path+"index.html", []byte(b.String())); err != nil {
			return err
		}
		md, err := markdown(b.String(), address+p.path)
		if err != nil {
			return err
		}
		if p.name == "components" {
			err = componentPages(out, p.path, md, ref)
		} else {
			err = put(out, p.path+"index.md", []byte(md))
		}
		if err != nil {
			return err
		}
	}
	for _, r := range versions { // for the release on GitHub
		var b strings.Builder
		if err := page.ExecuteTemplate(&b, "notes", r); err != nil {
			return err
		}
		at := address + "changelog/"
		md, err := markdown("<main><p><a href=\"#"+r.Version+"\">See it with pictures</a></p>"+b.String()+"</main>", at)
		if err != nil {
			return err
		}
		if err := put(out, "changelog/"+r.Version+".md", []byte(md)); err != nil {
			return err
		}
	}
	if err := put(out, "rime.svg", logo); err != nil {
		return err
	}
	if err := put(out, "robots.txt", []byte("User-agent: *\nContent-Signal: ai-train=no, search=yes, ai-input=yes\nAllow: /\n\nSitemap: "+address+"sitemap.xml\n")); err != nil {
		return err
	}
	if err := put(out, "sitemap.xml", []byte(sitemap())); err != nil {
		return err
	}
	if err := put(out, "llms.txt", []byte(llms())); err != nil {
		return err
	}
	skills, err := skillIndex()
	if err != nil {
		return err
	}
	if err := put(out, ".well-known/agent-skills/index.json", skills); err != nil {
		return err
	}
	for _, dir := range []string{"style.css", "analytics.js", "webmcp.js", "pictures", ".well-known", "search.openapi.json"} {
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

// skillIndex lists the skills for coding agents, each with the checksum of its
// file: https://github.com/cloudflare/agent-skills-discovery-rfc
func skillIndex() ([]byte, error) {
	files, err := fs.Glob(root, "site/.well-known/agent-skills/*/SKILL.md")
	if err != nil {
		return nil, err
	}
	type skill struct {
		Name        string `json:"name"`
		Type        string `json:"type"`
		Description string `json:"description"`
		URL         string `json:"url"`
		Digest      string `json:"digest"`
	}
	var skills []skill
	for _, file := range files {
		b, err := fs.ReadFile(root, file)
		if err != nil {
			return nil, err
		}
		_, about, _ := strings.Cut(string(b), "\ndescription: ")
		about, _, _ = strings.Cut(about, "\n")
		skills = append(skills, skill{path.Base(path.Dir(file)), "skill-md", about, strings.TrimPrefix(file, "site"), fmt.Sprintf("sha256:%x", sha256.Sum256(b))})
	}
	return json.MarshalIndent(map[string]any{"$schema": "https://schemas.agentskills.io/discovery/0.2.0/schema.json", "skills": skills}, "", "  ")
}

const address = "https://rimeui.dev/"

// sitemap lists the pages and the gallery for search engines.
func sitemap() string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range pages {
		b.WriteString("\t<url><loc>" + address + p.path + "</loc></url>\n")
	}
	b.WriteString("\t<url><loc>" + address + "gallery/</loc></url>\n</urlset>\n")
	return b.String()
}

// llms lists the pages as Markdown for agents: https://llmstxt.org
func llms() string {
	var b strings.Builder
	b.WriteString(`# rime

> UI components on frosted glass for desktop apps written in Go with Gio. rime is new: names still change, and it is tested on macOS only.

- Keep the replace line for gioui.org in go.mod. rime does not build without it.
- Look names up with "go doc github.com/vuon9/rime". Do not guess them.

## Docs

`)
	for _, p := range pages[1:] { // the home page has nothing more
		about := p.about
		if p.name == "components" {
			about = "The list of all components: the name of each, what it is, and its own page with the code and the options. Read the list, then only the pages you need."
		}
		b.WriteString("- [" + p.title + "](" + address + p.path + "index.md): " + about + "\n")
	}
	b.WriteString(`
## More

- [All components on one page](` + address + `docs/components/all.md): Everything the list links to. It is long.
- [Skill](` + address + `.well-known/agent-skills/rime-ui/SKILL.md): The steps and rules for a coding agent that adds rime to an app.
- [Gallery](` + address + `gallery/): Every component to try in the browser. It is drawn on a canvas, so it has no text to read.
- [Reference](https://pkg.go.dev/github.com/vuon9/rime): Every name of the Go package.
- [Source](https://github.com/vuon9/rime): The code, under the MIT License.
`)
	return b.String()
}

// title is over the page, and tab is its name in a browser, a search and a link.
var pages = []struct{ path, file, name, title, tab, about string }{
	{"", "intro.html", "", "", "rime: UI components for Go desktop apps", "A set of UI components for desktop apps written in Go with Gio. Frosted glass in dark and light, drawn by the GPU, and fast with tables of 500,000 rows."},
	{"docs/", "docs.html", "start", "Start", "Get started: rime docs for Go desktop apps", "How to add rime to a Go app, a first window, and how it works."},
	{"docs/window/", "docs.html", "window", "A whole window", "A whole window: rime docs", "How the parts of a rime app go together: a side column, a page, drawers, dialogs, notifications, and the keyboard."},
	{"docs/look/", "docs.html", "look", "Look and size", "Look and size: rime docs", "Dark and light, the accent, the glass, the corners, and the three sizes of rime."},
	{"docs/components/", "docs.html", "components", "Components", "Components: rime docs", "Every component of rime, with a picture, its code, and its options."},
	{"docs/examples/", "docs.html", "examples", "Examples", "Examples: rime docs", "Whole pages made of rime's components, with their code."},
	{"changelog/", "changelog.html", "changelog", "Changelog", "Changelog: what's new in rime for Go", "What is new in each version of rime, and what to change in your app."},
}

// moved are the places that were on the first page of the docs when it was
// the only one, and where each is on the components page.
var moved = map[string]string{
	"parts": "controls", "rest": "blocks", "chat": "messages",
	"buttons": "buttons", "fields": "fields", "choices": "choices", "menu": "menu", "settings": "settings", "list": "list",
	"table": "table", "alerts": "alerts", "toasts": "toasts", "dialog": "dialog", "palette": "palette",
}

// examplePages are the gallery's pages on the examples page of the docs.
// pictures.sh draws them.
var examplePages = []examplePage{
	{"Agent chat", "agent-chat", "A chat with steps, code, and a question that waits for an answer", "agent.go",
		"Sessions beside a conversation. The agent asks before it runs a command, and the box to write in stays at the bottom."},
	{"Table", "table", "A table of 500,000 rows with search, a filter, and a box to pick each row", "table.go",
		"500,000 rows, with search, a filter, and columns to sort by. Pick rows with their boxes: Shift-click for a range, or the box over them for all."},
	{"Code viewer", "code", "A file to read, in colors, with line numbers", "code.go",
		"A file to read, with a switch between files and a button to copy."},
	{"Form", "form", "A form with fields, choices, and a menu", "form.go",
		"Fields that say what is wrong with them, a template to start from, and a question before typed text is lost."},
	{"Settings", "settings", "Settings in groups, with switches, menus, and the status of each connection", "settings.go",
		"Groups of settings, and connections that open to show more."},
	{"Command palette", "command-palette", "A palette that finds a command by a part of its name", "palette.go",
		"Every command of an app, one shortcut away."},
}

type examplePage struct{ Title, ID, Alt, File, About string }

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

// iconNames are the names of all of rime's own icons.
func iconNames() []string {
	all, err := fs.ReadFile(root, "icons.txt")
	if err != nil {
		panic(err)
	}
	var names []string
	for _, l := range strings.Split(strings.TrimSpace(string(all)), "\n") {
		if name, _, ok := strings.Cut(l, " "); ok && name != "#" {
			names = append(names, name)
		}
	}
	return names
}

// stylesheet is the address of style.css. It is a new one when the file changes,
// because a browser keeps the file for hours, longer than a page.
func stylesheet() (string, error) {
	b, err := fs.ReadFile(root, "site/style.css")
	return fmt.Sprintf("/style.css?v=%.4x", sha256.Sum256(b)), err
}

// Source is the code of an example.
func (e example) Source() string { return source(e.id) }

// source is the code between "//doc:id" and "//doc:end".
func source(id string) string {
	for _, file := range []string{"site/examples.go", "site/examples_more.go"} {
		all, err := fs.ReadFile(root, file)
		if err != nil {
			panic(err)
		}
		if _, s, ok := strings.Cut(string(all), "//doc:"+id+"\n"); ok {
			s, _, _ = strings.Cut(s, "\n//doc:end")
			return s
		}
	}
	panic("no code for " + id)
}

func (e example) ID() string           { return e.id }
func (e example) Title() string        { return e.title }
func (e example) About() template.HTML { return e.about }
func (e example) Names() []string      { return strings.Fields(e.names) }
func (e example) Width() int           { return e.size.X }
func (e example) Height() int          { return e.size.Y }

// First is the part that is over the picture, and Others are under it.
func (e example) First() []string  { return e.Names()[:min(1, len(e.Names()))] }
func (e example) Others() []string { return e.Names()[len(e.First()):] }

// shown is the picture with this ID.
func shown(id string) (example, error) {
	for _, e := range slices.Concat(examples(), apart) {
		if e.id == id {
			return e, nil
		}
	}
	return example{}, fmt.Errorf("no example %s", id)
}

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
