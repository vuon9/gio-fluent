package main

import (
	"embed"
	"path"
	"syscall/js"

	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/text"
)

// header is as high as the one in web/index.html, which is over the canvas.
const header = 40

// title is that of web/index.html. The window would put its own over it.
var title = js.Global().Get("document").Get("title").String()

// A browser gives no access to the system fonts, so the page brings Inter,
// and JetBrains Mono for code, the one without ligatures.
//
//go:embed web/fonts/*.ttf
var fonts embed.FS

func newShaper() *text.Shaper {
	var faces []font.FontFace
	for _, f := range []struct {
		file, face string
		weight     font.Weight
	}{{"Inter-Regular", "Inter", font.Normal}, {"Inter-Medium", "Inter", font.Medium}, {"Inter-SemiBold", "Inter", font.SemiBold},
		{"JetBrainsMonoNL-Regular", "JetBrains Mono", font.Normal}} {
		ttf, err := fonts.ReadFile(path.Join("web/fonts", f.file+".ttf"))
		if err != nil {
			panic(err)
		}
		face, err := opentype.Parse(ttf)
		if err != nil {
			panic(err)
		}
		faces = append(faces, font.FontFace{Font: font.Font{Typeface: font.Typeface(f.face), Weight: f.weight}, Face: face})
	}
	return text.NewShaper(text.NoSystemFonts(), text.WithCollection(faces))
}
