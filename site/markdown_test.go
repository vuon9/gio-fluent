package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestMarkdown(t *testing.T) {
	for _, c := range []struct{ name, html, want string }{
		{"text", "<h2 id=\"a\">Add  it</h2>\n<p>Keep <b>one</b>\n\t<code>a  b</code>.</p>", "## Add it\n\nKeep **one** `a  b`."},
		{"code", "<pre><code><span class=\"k\">if</span> a &lt; b {\n    c()\n}</code></pre>", "```\nif a < b {\n    c()\n}\n```"},
		{"links", `<p><a href="/docs/">Docs</a> <a href="#how">how</a> <a href="https://go.dev">Go</a></p>`,
			"[Docs](https://rimeui.dev/docs/) [how](https://rimeui.dev/docs/x/#how) [Go](https://go.dev)"},
		{"steps", "<ol><li>One.\n<pre><code>a\n\nb</code></pre></li><li>Two.</li></ol>", "1. One.\n\n   ```\n   a\n\n   b\n   ```\n2. Two."},
		{"names", "<dl><dt><code>Begin</code></dt><dd>Starts.</dd><dt><code>End</code></dt><dd>Ends.</dd></dl>", "- `Begin`: Starts.\n- `End`: Ends."},
		{"picture", `<picture><source srcset="/l.webp"><img src="/d.webp" alt="A form"></picture><img src="/logo.svg" alt="">`, "![A form](https://rimeui.dev/d.webp)"},
		{"story", `<section><a class="video" href="https://youtu.be/a" aria-label="Play it"><img src="/a.webp" alt=""></a><article><div><h3>Drawers</h3><p>They slide.</p></div></article><figure><img src="/b.webp" alt="B"></figure></section>`, "[Play it](https://youtu.be/a)\n\n### Drawers\n\nThey slide.\n\n![B](https://rimeui.dev/b.webp)"},
		{"buttons", `<p><a class="button" href="/a">A</a><a class="button" href="/b">B</a></p><button>Copy</button>`, "- [A](https://rimeui.dev/a)\n- [B](https://rimeui.dev/b)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := markdown("<nav>Menu</nav><main>"+c.html+"</main><footer>Foot</footer>", address+"docs/x/")
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want+"\n" {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// Every page is there as Markdown, with whole links and the code of every
// example.
func TestMarkdownPages(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	for _, p := range pages {
		b, err := os.ReadFile(filepath.Join(out, p.path, "index.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(b), "# ") {
			t.Errorf("/%s does not start with its title", p.path)
		}
		prose := regexp.MustCompile("(?s)```.*?```").ReplaceAllString(string(b), "")
		if m := regexp.MustCompile(`<[a-z/][^>]*>|\]\((?:[^h)][^)]*)?\)`).FindString(prose); m != "" {
			t.Errorf("/%s: %s is HTML, or not a whole link", p.path, m)
		}
	}
}

// Each component has a page of its own for agents, with its code and what its
// names are, and the list of them links to it. The page with all of them has
// the same.
func TestComponentPages(t *testing.T) {
	root = os.DirFS("..")
	out := t.TempDir()
	if err := write(out); err != nil {
		t.Fatal(err)
	}
	read := func(file string) string {
		b, err := os.ReadFile(filepath.Join(out, "docs/components", file))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	all, list, page, at := read("all.md"), read("index.md"), "", ""
	for _, e := range examples() {
		if e.title != "" {
			at = e.id + "/index.md"
			page = read(at)
			if !strings.HasPrefix(page, "# "+e.title+"\n") {
				t.Errorf("%s does not start with its title", at)
			}
			if !strings.Contains(list, "- ["+e.title+"]("+address+"docs/components/"+at+"): ") {
				t.Errorf("%s is not in the list", e.title)
			}
		}
		code := strings.ReplaceAll(strings.TrimSpace(e.Source()), "\t", "    ")
		for file, md := range map[string]string{"all.md": all, at: page} {
			if !strings.Contains(md, code) {
				t.Errorf("the code of %s is not in %s as it is", e.id, file)
			}
			for _, name := range e.Names() {
				if !strings.Contains(md, "[`"+name+"`](") {
					t.Errorf("%s is not in %s", name, file)
				}
			}
		}
	}
	if n := len(list); n > 15_000 {
		t.Errorf("the list has %d bytes: an agent should be able to read all of it", n)
	}
	files, err := filepath.Glob(filepath.Join(out, "docs/components/*/index.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range append(files, filepath.Join(out, "docs/components/index.md")) {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`\]\(`+address+`([^)#]*\.md)\)`).FindAllStringSubmatch(string(b), -1) {
			if _, err := os.Stat(filepath.Join(out, m[1])); err != nil {
				t.Errorf("%s links to %s, which is not there", filepath.Base(filepath.Dir(file)), m[1])
			}
		}
	}
}
