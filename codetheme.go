package rime

import "image/color"

// CodeColors has a color for each CodeKind, as in CodeColors{CodeComment: gray}.
// What has none is in the color of the text.
type CodeColors [codeKinds]color.NRGBA

// CodeTheme is the colors of code by day and by night. They are apart from those
// of the app, so each goes with any Scheme. CodeThemes has some that are ready,
// and an app can make its own.
type CodeTheme struct {
	Name       string
	Day, Night CodeColors // with only one of them, SetCodeTheme makes the other from it
}

func codeColors(of ...uint32) (c CodeColors) {
	for k, v := range of {
		c[k] = rgb(v)
	}
	return c
}

// The code themes that are ready have the colors of the most installed themes of
// VS Code that are open source. LICENSE-code-themes has their licenses.
var (
	CodeThemeVisualStudio = CodeTheme{"Visual Studio",
		codeColors(0x000000, 0x008000, 0x8f08c4, 0xa31515, 0x098658, 0x74531f, 0x2b91af, 0x800000, 0x098658, 0xa31515, 0x1f377f, 0x2b91af),
		codeColors(0xdadada, 0x57a64a, 0xd8a0df, 0xce9178, 0xb5cea8, 0xdcdcaa, 0x4ec9b0, 0x569cd6, 0xb5cea8, 0xce9178, 0x9cdcfe, 0x4ec9b0)}
	CodeThemeGitHub = CodeTheme{"GitHub",
		codeColors(0x24292e, 0x6a737d, 0xd73a49, 0x032f62, 0x005cc5, 0x6f42c1, 0x6f42c1, 0x22863a, 0x22863a, 0xb31d28, 0x24292e, 0x005cc5),
		codeColors(0xe1e4e8, 0x6a737d, 0xf97583, 0x9ecbff, 0x79b8ff, 0xb392f0, 0xb392f0, 0x85e89d, 0x85e89d, 0xfdaeb7, 0xe1e4e8, 0x79b8ff)}
	CodeThemeOneDarkPro = CodeTheme{"One Dark Pro",
		CodeColors{},
		codeColors(0xabb2bf, 0x7f848e, 0xc678dd, 0x98c379, 0xd19a66, 0x61afef, 0xe5c07b, 0xe06c75, 0x98c379, 0xe06c75, 0xe06c75, 0xc678dd)}
	CodeThemeDracula = CodeTheme{"Dracula",
		CodeColors{},
		codeColors(0xf8f8f2, 0x6272a4, 0xff79c6, 0xf1fa8c, 0xbd93f9, 0x50fa7b, 0x8be9fd, 0xff79c6, 0x50fa7b, 0xff5555, 0xf8f8f2, 0x8be9fd)}
	CodeThemeAtomOne = CodeTheme{"Atom One",
		codeColors(0x383a42, 0xa0a1a7, 0xa626a4, 0x50a14f, 0x986801, 0x4078f2, 0xc18401, 0xe45649, 0x50a14f, 0xe45649, 0xe45649, 0x0184bc),
		codeColors(0xabb2bf, 0x5c6370, 0xc678dd, 0x98c379, 0xd19a66, 0x61afef, 0xe5c07b, 0xe06c75, 0x98c379, 0xe06c75, 0xe06c75, 0x56b6c2)}
	CodeThemeAyu = CodeTheme{"Ayu",
		codeColors(0x5c6166, 0xadaeb1, 0xfa8532, 0x86b300, 0xa37acc, 0xeba400, 0x22a4e6, 0x55b4d4, 0x6cbf43, 0xff7383, 0x5c6166, 0x55b4d4),
		codeColors(0xbfbdb6, 0x5a6673, 0xff8f40, 0xaad94c, 0xd2a6ff, 0xffb454, 0x59c2ff, 0x39bae6, 0x70bf56, 0xf26d78, 0xbfbdb6, 0x39bae6)}
	CodeThemeWinterIsComing = CodeTheme{"Winter is Coming",
		codeColors(0x002339, 0x357b42, 0x0991b6, 0xa44185, 0x174781, 0xb1108e, 0x0444ac, 0x0444ac, 0x22863a, 0xb31d28, 0x2f86d2, 0xdc3eb7),
		codeColors(0xbce7ff, 0x999999, 0x00bff9, 0xbcf0c0, 0x8dec95, 0x87aff4, 0xd29ffc, 0x6dbdfa, 0xaddb67, 0xf97583, 0xa4ceee, 0x7fdbca)}
	CodeThemeNightOwl = CodeTheme{"Night Owl",
		codeColors(0x403f53, 0x939dbb, 0x994cc3, 0xc96765, 0xaa0982, 0x4876d6, 0x111111, 0x994cc3, 0x4876d6, 0xef5350, 0x4876d6, 0x4876d6),
		codeColors(0xd6deeb, 0x637777, 0xc792ea, 0xecc48d, 0xf78c6c, 0x82aaff, 0xffcb8b, 0xcaece6, 0xc5e478, 0xef5350, 0xc5e478, 0xc5e478)}
	CodeThemeTokyoNight = CodeTheme{"Tokyo Night",
		codeColors(0x343b59, 0x888b94, 0x65359d, 0x385f0d, 0x965027, 0x2959aa, 0x343b58, 0x8c4351, 0x449dab, 0x914c54, 0x343b58, 0x006c86),
		codeColors(0xa9b1d6, 0x51597d, 0xbb9af7, 0x9ece6a, 0xff9e64, 0x7aa2f7, 0xc0caf5, 0xf7768e, 0x449dab, 0x914c54, 0xc0caf5, 0x0db9d7)}
	CodeThemeOneMonokai = CodeTheme{"One Monokai",
		CodeColors{},
		codeColors(0xbbbbbb, 0x676f7d, 0xe06c75, 0xe5c07b, 0xc678dd, 0x98c379, 0x61afef, 0xe06c75, 0x98c379, 0xe06c75, 0xabb2bf, 0x56b6c2)}
	CodeThemePalenight = CodeTheme{"Palenight",
		CodeColors{},
		codeColors(0xbfc7d5, 0x697098, 0xc792ea, 0xc3e88d, 0xf78c6c, 0x82aaff, 0xffcb6b, 0xff5572, 0xa9c77d, 0x994248, 0xffcb6b, 0xffcb6b)}
	CodeThemeSynthWave = CodeTheme{"SynthWave '84",
		CodeColors{},
		codeColors(0xff7edb, 0x848bbd, 0xfede5d, 0xff8b39, 0xf97e72, 0x36f9f6, 0xfe4450, 0x72f1b8, 0x63c89e, 0xfe4450, 0xff7edb, 0xfe4450)}
	CodeThemeCobalt2 = CodeTheme{"Cobalt2",
		CodeColors{},
		codeColors(0xffffff, 0x0088ff, 0xff9d00, 0xa5ff90, 0xff628c, 0xffc600, 0xffc600, 0x9effff, 0xa5ff90, 0xff628c, 0xe1efff, 0x80ffbb)}
	CodeThemeAndromeda = CodeTheme{"Andromeda",
		CodeColors{},
		codeColors(0xd5ced9, 0x87888f, 0xc74ded, 0x96e072, 0xf39c12, 0xffe66d, 0xffe66d, 0xf92672, 0x96e072, 0xee5d43, 0x00e8c6, 0xc74ded)}
	CodeThemeCatppuccin = CodeTheme{"Catppuccin",
		codeColors(0x4c4f69, 0x9ca0b0, 0x8839ef, 0x40a02b, 0xfe640b, 0x1e66f5, 0xdf8e1d, 0x1e66f5, 0x40a02b, 0xd20f39, 0x4c4f69, 0x8839ef),
		codeColors(0xcdd6f4, 0x6c7086, 0xcba6f7, 0xa6e3a1, 0xfab387, 0x89b4fa, 0xf9e2af, 0x89b4fa, 0xa6e3a1, 0xf38ba8, 0xcdd6f4, 0xcba6f7)}
	CodeThemeNoctis = CodeTheme{"Noctis",
		codeColors(0x005661, 0x8ca6a6, 0xff5792, 0x00b368, 0x5842ff, 0x0095a8, 0xb3694d, 0xe64100, 0x00b368, 0xe64100, 0xfa8900, 0xb3694d),
		codeColors(0xb2cacd, 0x5b858b, 0xdf769b, 0x49e9a6, 0x7060eb, 0x16a3b6, 0xd67e5c, 0xe66533, 0x49e9a6, 0xe66533, 0xe4b781, 0xd67e5c)}
	CodeThemeNord = CodeTheme{"Nord",
		CodeColors{},
		codeColors(0xd8dee9, 0x616e88, 0x81a1c1, 0xa3be8c, 0xb48ead, 0x88c0d0, 0x8fbcbb, 0x81a1c1, 0xa3be8c, 0xbf616a, 0xd8dee9, 0x8fbcbb)}
	CodeThemeGruvbox = CodeTheme{"Gruvbox",
		codeColors(0x3c3836, 0x928374, 0x9d0006, 0x79740e, 0x8f3f71, 0x427b58, 0xb57614, 0x427b58, 0x79740e, 0xd65d0e, 0x076678, 0xb57614),
		codeColors(0xebdbb2, 0x928374, 0xfb4934, 0xb8bb26, 0xd3869b, 0x8ec07c, 0xfabd2f, 0x8ec07c, 0xb8bb26, 0xd65d0e, 0x83a598, 0xfabd2f)}
	CodeThemeOmni = CodeTheme{"Omni",
		CodeColors{},
		codeColors(0xe1e1e6, 0x5a4b81, 0xff79c6, 0xe7de79, 0x78d1e1, 0x67e480, 0x988bc7, 0xff79c6, 0x67e480, 0xe96379, 0xe1e1e6, 0x988bc7)}
	CodeThemeJellyFish = CodeTheme{"JellyFish",
		CodeColors{},
		codeColors(0xffffff, 0x838383, 0xff006a, 0xeeff00, 0xff7e34, 0x00ffff, 0xffcb6b, 0xff0077, 0xc3e88d, 0xff5370, 0xeeffff, 0xf0b565)}
)

// CodeThemes are all that are ready, the most installed first.
var CodeThemes = []CodeTheme{
	CodeThemeVisualStudio, CodeThemeGitHub, CodeThemeOneDarkPro, CodeThemeDracula, CodeThemeAtomOne,
	CodeThemeAyu, CodeThemeWinterIsComing, CodeThemeNightOwl, CodeThemeTokyoNight, CodeThemeOneMonokai,
	CodeThemePalenight, CodeThemeSynthWave, CodeThemeCobalt2, CodeThemeAndromeda, CodeThemeCatppuccin,
	CodeThemeNoctis, CodeThemeNord, CodeThemeGruvbox, CodeThemeOmni, CodeThemeJellyFish,
}

// SetCodeTheme gives code the colors of t, for the dark or the light the theme
// is in. One that is hard to read on the glass gets darker by day and lighter by
// night, so call it after SetScheme. For colors just as they are, set CodeColors.
func (th *Theme) SetCodeTheme(t CodeTheme) {
	c, other, by := t.Day, t.Night, -.005
	if th.Dark {
		c, other, by = t.Night, t.Day, .005
	}
	if c == (CodeColors{}) {
		c = other
		for _, k := range []CodeKind{CodePlain, CodeVariable} {
			if (hsb{}).to(c[k]).s < .15 { // almost white or black, so it has no hue to keep
				c[k] = color.NRGBA{}
			}
		}
	}
	for k := range c {
		if c[k].A > 0 {
			c[k] = readableHue(c[k], th.Frosted, by)
		}
	}
	th.CodeColors = c
}

// readableHue is c, or as many steps darker or lighter in its own hue as it takes to
// read it on glass.
func readableHue(c, glass color.NRGBA, by float64) color.NRGBA {
	hue := hsb{}.to(c)
	s, l := hue.hsl()
	for contrast(c, glass) < glassContrast && l > 0 && l < 1 {
		l = min(max(l+by, 0), 1)
		c = fromHSL(hue.h, s, l).rgb()
	}
	return c
}
