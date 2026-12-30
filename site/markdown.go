package main

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// markdown is the main part of a page as Markdown, for agents that ask for it.
// Its links are whole: at is the address of the page.
func markdown(page, at string) (string, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return "", err
	}
	base, err := url.Parse(at)
	if err != nil {
		return "", err
	}
	for n := range doc.Descendants() {
		if n.DataAtom == atom.Main {
			return converter{base}.blocks(n) + "\n", nil
		}
	}
	return "", fmt.Errorf("%s has no main part", at)
}

type converter struct{ base *url.URL }

// blocks is what is in n, with an empty line between its paragraphs.
func (c converter) blocks(n *html.Node) string {
	var out []string
	var line strings.Builder
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	flush := func() {
		add(line.String())
		line.Reset()
	}
	for k := range n.ChildNodes() {
		var s string
		switch k.DataAtom {
		case atom.H1, atom.H2, atom.H3, atom.H4:
			s = strings.Repeat("#", int(k.Data[1]-'0')) + " " + strings.TrimSpace(c.inline(k))
		case atom.Pre:
			s = "```\n" + strings.Trim(plain(k), "\n") + "\n```"
		case atom.Ul, atom.Ol, atom.Dl:
			s = c.list(k)
		case atom.P, atom.Div, atom.Section, atom.Article, atom.Figure, atom.Details, atom.Summary, atom.Picture:
			if class(k, "tabs") {
				continue
			}
			s = c.blocks(k)
		default:
			line.WriteString(c.inline(k))
			continue
		}
		flush()
		add(s)
	}
	flush()
	return strings.Join(out, "\n\n")
}

func (c converter) list(n *html.Node) string {
	var b strings.Builder
	i := 0
	for k := range n.ChildNodes() {
		switch k.DataAtom {
		case atom.Li:
			i++
			mark := "- "
			if n.DataAtom == atom.Ol {
				mark = fmt.Sprintf("%d. ", i)
			}
			under := "\n" + strings.Repeat(" ", len(mark))
			item := strings.ReplaceAll(c.blocks(k), "\n", under)
			b.WriteString(mark + strings.ReplaceAll(item, under+"\n", "\n\n") + "\n")
		case atom.Dt:
			b.WriteString("- " + c.blocks(k))
		case atom.Dd:
			b.WriteString(": " + c.blocks(k) + "\n")
		}
	}
	return b.String()
}

// inline is n as a part of a line.
func (c converter) inline(n *html.Node) string {
	if n.Type == html.TextNode {
		return spaces(n.Data)
	}
	var b strings.Builder
	for k := range n.ChildNodes() {
		b.WriteString(c.inline(k))
	}
	in := b.String()
	switch n.DataAtom {
	case atom.Script, atom.Style, atom.Svg, atom.Button:
		return ""
	case atom.Code:
		return "`" + plain(n) + "`"
	case atom.B, atom.Strong:
		return "**" + in + "**"
	case atom.Img:
		if attr(n, "alt") == "" {
			return ""
		}
		return "![" + attr(n, "alt") + "](" + c.link(attr(n, "src")) + ")"
	case atom.A:
		if label := attr(n, "aria-label"); label != "" {
			in = label
		}
		s := "[" + strings.TrimSpace(in) + "](" + c.link(attr(n, "href")) + ")"
		if class(n, "button") {
			s = "- " + s + "\n"
		}
		return s
	}
	return in
}

func (c converter) link(to string) string {
	u, err := c.base.Parse(to)
	if err != nil {
		return to
	}
	return u.String()
}

// spaces makes one space of each run of them, as a browser does.
func spaces(s string) string {
	words := strings.Join(strings.Fields(s), " ")
	if words == "" {
		return " "
	}
	if strings.TrimLeft(s, " \t\n") != s {
		words = " " + words
	}
	if strings.TrimRight(s, " \t\n") != s {
		words += " "
	}
	return words
}

func plain(n *html.Node) string {
	var b strings.Builder
	for k := range n.Descendants() {
		if k.Type == html.TextNode {
			b.WriteString(k.Data)
		}
	}
	return b.String()
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func class(n *html.Node, name string) bool {
	return slices.Contains(strings.Fields(attr(n, "class")), name)
}
