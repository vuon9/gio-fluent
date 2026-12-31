package main

import (
	"regexp"
	"strings"
)

// componentPages writes the components page for agents, whose Markdown is md: all
// of it to all.md, each component to a page of its own, and a list of them to
// index.md. An agent reads the list, and then only the pages it needs.
func componentPages(out, path, md string, ref names) error {
	at := address + path
	page := map[string]string{"blocks": at + "blocks/index.md"} // of each part of the page for people
	var of string
	for _, e := range examples() {
		if e.title != "" {
			of = at + e.id + "/index.md"
		}
		page[e.id] = of
	}
	link := regexp.MustCompile(regexp.QuoteMeta(at) + `#([a-z-]+)`)
	toPages := func(s string) string {
		return link.ReplaceAllStringFunc(s, func(l string) string {
			if to := page[strings.TrimPrefix(l, at+"#")]; to != "" {
				return to
			}
			return l
		})
	}
	if err := put(out, path+"all.md", []byte(md)); err != nil {
		return err
	}
	_, blocks, _ := strings.Cut(md, "\n## Building blocks\n")
	if err := put(out, path+"blocks/index.md", []byte(toPages("# Building blocks\n"+blocks))); err != nil {
		return err
	}
	helpers := "The code of row and column:\n\n```\n" + strings.ReplaceAll(strings.TrimSpace(source("helpers")), "\t", "    ") + "\n```\n"

	var list strings.Builder
	list.WriteString("# Components\n\nEvery component of rime. Each has a page with a picture, its code, and all its options. Read this list, then only the pages you need. All of them on one page: " + at + "all.md\n")
	for _, g := range groups {
		list.WriteString("\n## " + g.Title + "\n\n")
		for i, e := range g.Examples {
			if e.title == "" {
				continue
			}
			has := e.Names()
			for _, more := range g.Examples[i+1:] {
				if more.title != "" {
					break
				}
				has = append(has, more.Names()...)
			}
			list.WriteString("- [" + e.title + "](" + page[e.id] + "): " + strings.TrimSpace(e.line(ref)+" "+quoted(has)) + "\n")

			_, one, _ := strings.Cut(md, "\n### "+e.title+"\n")
			if end := regexp.MustCompile(`\n###? `).FindStringIndex(one); end != nil {
				one = one[:end[0]]
			}
			one = "# " + e.title + "\n" + strings.TrimRight(one, "\n") + "\n"
			if regexp.MustCompile(`\b(row|column)\(gtx`).MatchString(one) {
				one += "\n" + helpers
			}
			if err := put(out, path+e.id+"/index.md", []byte(toPages(one))); err != nil {
				return err
			}
		}
	}
	list.WriteString("- [Building blocks](" + page["blocks"] + "): All else that rime has: what the components are made of, and what sets how an app looks.\n")
	list.WriteString("\n## Find it by another name\n\nWhat other sets of components call it, and what it is here.\n\n")
	for _, f := range finds {
		list.WriteString("- " + f.Name + ": [" + f.Part + "](" + page[f.ID] + ")\n")
	}
	return put(out, path+"index.md", []byte(list.String()))
}

// line is what e is, in one sentence.
func (e example) line(ref names) string {
	if has := e.Names(); len(has) > 0 {
		return ref.pkg.Synopsis(ref.say[has[0]])
	}
	about, _, _ := strings.Cut(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(string(e.about), ""), ". ")
	return strings.TrimSuffix(about, ".") + "."
}

// quoted is names as code: `Dialog`, `Theme.Dialog`.
func quoted(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return "`" + strings.Join(names, "`, `") + "`."
}
