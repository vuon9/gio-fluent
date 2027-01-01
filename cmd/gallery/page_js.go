package main

import (
	"embed"
	"path"
	"syscall/js"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/text"
	"golang.org/x/image/font/gofont/gomono"
)

// header is as high as the one in web/index.html, which is over the canvas.
const header = 40

// title is that of web/index.html. The window would put its own over it.
var title = js.Global().Get("document").Get("title").String()

// A browser gives no access to the system fonts, so the page brings Inter,
// and Go Mono for code.
//
//go:embed web/fonts/*.ttf
var fonts embed.FS

func newShaper() *text.Shaper {
	var faces []font.FontFace
	for _, f := range []struct {
		file   string
		weight font.Weight
	}{{"Regular", font.Normal}, {"Medium", font.Medium}, {"SemiBold", font.SemiBold}} {
		ttf, err := fonts.ReadFile(path.Join("web/fonts", "Inter-"+f.file+".ttf"))
		if err != nil {
			panic(err)
		}
		face, err := opentype.Parse(ttf)
		if err != nil {
			panic(err)
		}
		faces = append(faces, font.FontFace{Font: font.Font{Typeface: "Inter", Weight: f.weight}, Face: face})
	}
	code, err := opentype.ParseCollection(gomono.TTF)
	if err != nil {
		panic(err)
	}
	return text.NewShaper(text.NoSystemFonts(), text.WithCollection(append(faces, code...)))
}
