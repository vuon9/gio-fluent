package main

import (
	"bytes"
	"cmp"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/image/webp"
)

// published is a version on the changelog page. Its notes are
// site/changelog/<version>.html, under a line with its date and its title, and
// the commits in it are <version>.txt.
type published struct {
	Version, Title string
	Date           string // empty until it is out
	Notes          template.HTML
	Changes        []change
}

// change is a commit, with the pull request it came from.
type change struct{ Title, Number string }

var titled = regexp.MustCompile(`^(.*?)(?: \(#(\d+)\))?$`)

// releases are all versions, the newest first.
func releases() ([]published, error) {
	files, err := fs.Glob(root, "site/changelog/*.html")
	if err != nil {
		return nil, err
	}
	var all []published
	days := map[string]time.Time{}
	for _, file := range files {
		b, err := fs.ReadFile(root, file)
		if err != nil {
			return nil, err
		}
		r := published{Version: strings.TrimSuffix(path.Base(file), ".html")}
		first, notes, _ := strings.Cut(string(b), "\n")
		date, title, _ := strings.Cut(first, " ")
		r.Title = title
		days[r.Version] = time.Unix(1<<40, 0) // a draft is over all others
		if date != "draft" {
			day, err := time.Parse(time.DateOnly, date)
			if err != nil {
				return nil, fmt.Errorf("%s starts with its date, or draft: %w", file, err)
			}
			days[r.Version], r.Date = day, day.Format("January 2, 2006")
		}
		t, err := template.New(file).Funcs(template.FuncMap{
			"picture": func(name, alt string) (template.HTML, error) { return picture(r.Version, name, alt) },
			"video":   func(id, about string) template.HTML { return video(r.Version, id, about) },
		}).Parse(notes)
		if err != nil {
			return nil, err
		}
		var out strings.Builder
		if err := t.Execute(&out, nil); err != nil {
			return nil, err
		}
		r.Notes = template.HTML(out.String())
		commits, err := fs.ReadFile(root, strings.TrimSuffix(file, ".html")+".txt")
		if err != nil {
			return nil, err
		}
		for line := range strings.Lines(string(commits)) {
			m := titled.FindStringSubmatch(strings.TrimSpace(line))
			r.Changes = append(r.Changes, change{m[1], m[2]})
		}
		all = append(all, r)
	}
	slices.SortFunc(all, func(a, b published) int {
		return cmp.Or(days[b.Version].Compare(days[a.Version]), strings.Compare(b.Version, a.Version))
	})
	return all, nil
}

// latest is the newest version that is out.
func latest(all []published) string {
	return all[slices.IndexFunc(all, func(r published) bool { return r.Date != "" })].Version
}

// picture is a picture of a version, in dark and light. Each version has its
// own, which stay as rime looked then.
func picture(version, name, alt string) (template.HTML, error) {
	at := "/pictures/" + version + "/" + name
	b, err := fs.ReadFile(root, "site"+at+"-dark.webp")
	if err != nil {
		return "", err
	}
	size, err := webp.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	return template.HTML(fmt.Sprintf(`<picture><source media="(prefers-color-scheme: light)" srcset="%s-light.webp"><img src="%s-dark.webp" width="%d" height="%d" loading="lazy" alt="%s"></picture>`,
		at, at, size.Width, size.Height, html.EscapeString(alt))), nil
}

// video is a link to the video of a version on YouTube, under its picture. The
// video-script plays it in its place.
func video(version, id, about string) template.HTML {
	return template.HTML(fmt.Sprintf(`<a class="video" data-track="play_video" href="https://www.youtube.com/watch?v=%s" aria-label="%s">
		<img src="/pictures/%s/video.webp" width="1600" height="900" alt="">
		<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 5.500v13l11-6.500z"/></svg>
	</a>`, id, html.EscapeString(about), version))
}
