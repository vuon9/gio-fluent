package main

import (
	"embed"
	"time"

	"gioui.org/layout"

	"github.com/vuon9/rime"
	"github.com/vuon9/rime/internal/gocode"
)

// The code page: some of the gallery's own files, to read and to copy from.

//go:embed form.go table.go palette.go
var source embed.FS

var fileNames = []string{"form.go", "table.go", "palette.go"}

func newFiles() []*rime.Code {
	files := make([]*rime.Code, len(fileNames))
	for i, name := range fileNames {
		b, err := source.ReadFile(name)
		if err != nil {
			panic(err)
		}
		files[i] = gocode.Of(string(b))
		files[i].Numbers, files[i].Fold, files[i].Pane = true, true, true
	}
	return files
}

func (g *gallery) codePage(gtx layout.Context) layout.Dimensions {
	th := g.th
	names := g.choice(gtx, "file", &g.file, fileNames)
	file := g.files[g.file]
	if g.btn("copy file").Clicked(gtx) {
		g.copyCode(gtx, file, fileNames[g.file])
	}
	return g.pane(gtx, "How the gallery is made", func(gtx layout.Context) layout.Dimensions { return th.CodeView(gtx, file) },
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Segmented(gtx, names, fileNames, fileNames, g.file)
		}),
		layout.Rigid(layout.Spacer{Width: rime.SpaceSNudge}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconButton(gtx, g.btn("copy file"), "copy", "Copy", true)
		}))
}

// copyCode copies what is selected in c, or all of it, and says which.
func (g *gallery) copyCode(gtx layout.Context, c *rime.Code, name string) {
	c.Copy(gtx)
	what := name
	if c.Selected() != "" {
		what = "the selection"
	}
	g.toasts.Add(rime.Toast{Text: "Copied " + what, For: 3 * time.Second})
}
