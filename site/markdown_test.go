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
		{"story", `<section><article><video><source src="/a.mp4"></video><div><h3>Drawers</h3><p>They slide.</p></div></article><figure><img src="/b.webp" alt="B"></figure></section>`, "### Drawers\n\nThey slide.\n\n![B](https://rimeui.dev/b.webp)"},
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
	b, err := os.ReadFile(filepath.Join(out, "docs/components/index.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range examples() {
		if !strings.Contains(string(b), strings.ReplaceAll(strings.TrimSpace(e.Source()), "\t", "    ")) {
			t.Errorf("the code of %s is not there as it is", e.id)
		}
	}
}
