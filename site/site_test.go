package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

// Every link and picture of the pages is there, and every example shows its
// code. The gallery is built apart from them.
func TestPages(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile(filepath.Join(out, "style.css"))
	if err != nil {
		t.Fatal(err)
	}
	style := fmt.Sprintf(`<link rel="stylesheet" href="/style.css?v=%.4x">`, sha256.Sum256(css))
	for _, p := range pages {
		page := p.path + "index.html"
		b, err := os.ReadFile(filepath.Join(out, page))
		if err != nil {
			t.Fatal(err)
		}
		if m := regexp.MustCompile(`<a href="(?:https://|/gallery/)[^"]*"`).FindString(string(b)); m != "" {
			t.Errorf("%s: %s does not say that it opens another page, with target=_blank", page, m)
		}
		if !strings.Contains(string(b), style) {
			t.Errorf("%s: a browser may use an old style.css with it, without %s", page, style)
		}
		ids := map[string]bool{}
		for _, m := range regexp.MustCompile(` id="([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			if ids[m[1]] {
				t.Errorf("%s: %s is there twice", page, m[1])
			}
			ids[m[1]] = true
		}
		for _, m := range regexp.MustCompile(`(?:href|src|srcset)="([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			to := m[1]
			switch {
			case strings.HasPrefix(to, "https://"), to == "/gallery/":
			case strings.HasPrefix(to, "#"):
				if !strings.Contains(string(b), `id="`+to[1:]+`"`) {
					t.Errorf("%s: nothing is at %s", page, to)
				}
			default:
				file, id, _ := strings.Cut(to, "#")
				file, _, _ = strings.Cut(file, "?")
				path := filepath.Join(out, file)
				if strings.HasSuffix(file, "/") {
					path = filepath.Join(path, "index.html")
				}
				there, err := os.ReadFile(path)
				if err != nil || id != "" && !strings.Contains(string(there), `id="`+id+`"`) {
					t.Errorf("%s: %s is not there", page, to)
				}
			}
		}
	}
	b, err := os.ReadFile(filepath.Join(out, "docs/components/index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for from, to := range moved {
		if !strings.Contains(string(b), ` id="`+to+`"`) {
			t.Errorf("an old link to #%s leads to #%s, which is not there", from, to)
		}
	}
	for _, e := range examples() {
		if !strings.Contains(e.Source(), "func ") {
			t.Errorf("%s has no code", e.id)
		}
	}
}

// A link to any page shows its title and the picture in a post or a chat.
func TestLinkPreview(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../cmd/gallery/web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if err := put(out, "gallery/index.html", b); err != nil {
		t.Fatal(err)
	}
	for path, title := range map[string]string{
		"":                 "rime: UI components for Go desktop apps",
		"docs/":            "Get started: rime docs for Go desktop apps",
		"docs/window/":     "A whole window: rime docs",
		"docs/look/":       "Look and size: rime docs",
		"docs/components/": "Components: rime docs",
		"docs/examples/":   "Examples: rime docs",
		"changelog/":       "Changelog: what's new in rime for Go",
		"gallery/":         "Gallery: try rime's Go UI components in the browser",
	} {
		t.Run("/"+path, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(out, path, "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			page := html.UnescapeString(string(b))
			_, about, _ := strings.Cut(page, `<meta name="description" content="`)
			about, _, _ = strings.Cut(about, `"`)
			if about == "" {
				t.Error("no description")
			}
			for _, want := range []string{
				"<title>" + title + "</title>",
				`<meta property="og:title" content="` + title + `">`,
				`<meta property="og:description" content="` + about + `">`,
				`<meta property="og:url" content="` + address + path + `">`,
				`<meta property="og:image" content="` + address + `pictures/link.jpg">`,
				`<meta name="twitter:card" content="summary_large_image">`,
			} {
				if !strings.Contains(page, want) {
					t.Errorf("%s is not there", want)
				}
			}
		})
	}
	f, err := os.Open(filepath.Join(out, "pictures/link.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if c, _, err := image.DecodeConfig(f); err != nil || c.Width != 1200 || c.Height != 630 {
		t.Errorf("the picture is %d by %d, not 1200 by 630 as the pages say: %v", c.Width, c.Height, err)
	}
}

// Every name of rime is on the components page, with every option and value.
func TestAllNames(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "docs/components/index.html"))
	if err != nil {
		t.Fatal(err)
	}
	ref, err := reference()
	if err != nil {
		t.Fatal(err)
	}
	for name := range ref.say {
		if of, method, ok := strings.Cut(name, "."); ok && of != "Theme" { // it is in the list of its type
			name = method
		}
		if !strings.Contains(string(b), "<code>"+name+"</code>") {
			t.Errorf("%s is not there", name)
		}
	}
	for name, lists := range ref.lists {
		if name == "Theme" { // on the page about the look
			continue
		}
		for _, l := range lists {
			for _, f := range l.Facts {
				if !strings.Contains(string(b), "<code>"+f.Name+"</code>") {
					t.Errorf("%s of %s is not there", f.Name, name)
				}
			}
		}
	}
}

// Search engines find every page, and the gallery.
func TestSearchFiles(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"robots.txt": `User-agent: *
Content-Signal: ai-train=yes, search=yes, ai-input=yes
Allow: /

Sitemap: https://rimeui.dev/sitemap.xml
`,
		"sitemap.xml": `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
	<url><loc>https://rimeui.dev/</loc></url>
	<url><loc>https://rimeui.dev/docs/</loc></url>
	<url><loc>https://rimeui.dev/docs/window/</loc></url>
	<url><loc>https://rimeui.dev/docs/look/</loc></url>
	<url><loc>https://rimeui.dev/docs/components/</loc></url>
	<url><loc>https://rimeui.dev/docs/examples/</loc></url>
	<url><loc>https://rimeui.dev/changelog/</loc></url>
	<url><loc>https://rimeui.dev/gallery/</loc></url>
</urlset>
`,
	} {
		t.Run(file, func(t *testing.T) {
			got, err := os.ReadFile(filepath.Join(out, file))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != want {
				t.Errorf("got:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// Agents find every page of the docs, and what llms.txt links to is there.
func TestLLMs(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, "llms.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pages[1:] {
		if !strings.Contains(string(b), "]("+address+p.path+"index.md): ") {
			t.Errorf("/%s is not in it", p.path)
		}
	}
	for _, m := range regexp.MustCompile(`\]\(`+address+`([^)]*)\)`).FindAllStringSubmatch(string(b), -1) {
		if m[1] == "gallery/" { // built apart
			continue
		}
		if _, err := os.Stat(filepath.Join(out, m[1])); err != nil {
			t.Errorf("%s is not there", m[1])
		}
	}
}

// The catalog names the search, which Cloudflare answers, and a description of
// it that is there and is about the same address.
func TestCatalog(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	read := func(file string, v any) {
		b, err := os.ReadFile(filepath.Join(out, file))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, v); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
	}
	var catalog struct {
		Linkset []struct {
			Anchor string
			Desc   []struct{ Href string } `json:"service-desc"`
		}
	}
	read(".well-known/api-catalog", &catalog)
	if len(catalog.Linkset) == 0 {
		t.Fatal("the catalog is empty")
	}
	for _, api := range catalog.Linkset {
		for _, d := range api.Desc {
			var spec struct{ Paths map[string]any }
			read(strings.TrimPrefix(d.Href, address), &spec)
			if path := "/" + strings.TrimPrefix(api.Anchor, address); spec.Paths[path] == nil {
				t.Errorf("%s does not describe %s", d.Href, path)
			}
		}
	}
}

// An agent takes a skill only if its checksum is that of the file.
func TestSkills(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(out, ".well-known/agent-skills/index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var index struct {
		Skills []struct{ Name, Description, URL, Digest string }
	}
	if err := json.Unmarshal(b, &index); err != nil {
		t.Fatal(err)
	}
	if len(index.Skills) == 0 {
		t.Fatal("no skills")
	}
	for _, s := range index.Skills {
		b, err := os.ReadFile(filepath.Join(out, s.URL))
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("sha256:%x", sha256.Sum256(b)); got != s.Digest {
			t.Errorf("%s: the checksum is %s, not %s", s.Name, got, s.Digest)
		}
		if s.Description == "" || !strings.HasPrefix(string(b), "---\nname: "+s.Name+"\ndescription: "+s.Description+"\n---\n") {
			t.Errorf("%s: its name or description is not that of the file", s.Name)
		}
	}
}

// TestPictures draws the examples to the folder PICTURES names, for
// pictures.sh.
func TestPictures(t *testing.T) {
	dir := os.Getenv("PICTURES")
	if dir == "" {
		t.Skip("PICTURES names no folder")
	}
	saved()
	ask.Show()
	openInvite()
	find.Show()
	sizes.Open = true
	const scale = 2
	shaper := rime.NewShaper()
	for _, dark := range []bool{true, false} {
		th := rime.New(dark, shaper, rime.NewAccent(color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}, dark))
		th.SetRoom(rime.RoomSky)
		for _, e := range slices.Concat(examples(), apart) {
			size := e.size.Mul(scale)
			w, err := headless.NewWindow(size.X, size.Y)
			if err != nil {
				t.Fatal(err)
			}
			var r input.Router
			ops := new(op.Ops)
			var over []event.Event
			if e.hover != (image.Point{}) {
				over = []event.Event{pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: layout.FPt(e.hover.Mul(scale))}}
			}
			for i := range 6 { // what fades in is there by then
				ops.Reset()
				gtx := layout.Context{Ops: ops, Now: time.Now().Add(time.Duration(i) * 200 * time.Millisecond), Source: r.Source(), Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}, Constraints: layout.Exact(size)}
				th.Begin(gtx)
				th.Backdrop(gtx, false)
				if e.window {
					e.draw(gtx, th)
				} else {
					layout.UniformInset(20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						th.Under(gtx)
						th.PagePane(gtx)
						layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Min = image.Point{}
							return e.draw(gtx, th)
						})
						th.Edges(gtx, gtx.Constraints.Max)
						return layout.Dimensions{Size: gtx.Constraints.Max}
					})
				}
				th.End(gtx)
				r.Frame(ops)
				r.Queue(over...)
				if e.click && i == 0 {
					for _, k := range []pointer.Kind{pointer.Press, pointer.Release} {
						r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: layout.FPt(e.hover.Mul(scale))})
					}
				}
				if e.types != "" && i == 1 { // over what is there from the other theme
					r.Queue(key.EditEvent{Range: key.Range{End: 1000}, Text: e.types})
				}
				if e.then != (image.Point{}) && i > 0 {
					over = []event.Event{pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: layout.FPt(e.then.Mul(scale))}}
				}
			}
			img := image.NewRGBA(image.Rectangle{Max: size})
			if err := w.Frame(ops); err != nil {
				t.Fatal(err)
			}
			if err := w.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			w.Release()
			if e.click { // closed again for the next picture
				r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
				e.draw(layout.Context{Ops: new(op.Ops), Source: r.Source()}, th)
			}
			name := e.id + "-light.png"
			if dark {
				name = e.id + "-dark.png"
			}
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
			f.Close()
		}
	}
}
