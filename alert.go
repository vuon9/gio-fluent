package rime

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/widget"
)

// Tone is what kind of news an Alert, a Toast or a Status is: it picks the
// icon and its color.
type Tone int

const (
	Info Tone = iota
	Success
	Warning
	Error
	Quiet // no news: off, or not known yet
)

func (th *Theme) tone(t Tone) (icon string, fg, bg color.NRGBA) {
	a := uint8(34)
	if th.Dark {
		a = 26
	}
	switch t {
	case Success:
		return "checkmark_circle", th.Success, alpha(rgb(0x1f9d5c), a)
	case Warning:
		return "warning", th.Warning, alpha(rgb(0xf08a30), a)
	case Error:
		return "dismiss_circle", th.Danger, alpha(rgb(0xe0404a), a)
	case Quiet:
		return "info", th.Fg3, th.Hover
	}
	return "info", th.Info, alpha(rgb(0x2f7de0), a)
}

// Alert is news about what it is next to, which stays until it is dealt
// with: a title, what it means, and what to do. For news that passes by, see
// Toast; for a question that cannot wait, see Dialog.
type Alert struct {
	Tone        Tone
	Title, Text string
	Action      string // its button, "" for none
	Close       bool   // it has an X
	Gone        bool   // closed: it takes no room
	act, x      widget.Clickable
	wording     wording
}

// Alert lays out a as wide as it can be. It is true in the frame its action
// is taken.
func (th *Theme) Alert(gtx layout.Context, a *Alert) (layout.Dimensions, bool) {
	did := a.act.Clicked(gtx)
	if a.x.Clicked(gtx) {
		a.Gone = true
	}
	if a.Gone {
		return layout.Dimensions{}, did
	}
	icon, fg, bg := th.tone(a.Tone)
	gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
	d := Panel(gtx, bg, transparent, RadiusL, layout.Inset{Top: SpaceM, Bottom: SpaceM, Left: SpaceL, Right: SpaceM}, func(gtx layout.Context) layout.Dimensions {
		return th.news(gtx, func(gtx layout.Context) layout.Dimensions { return Icon(gtx, icon, icon20, fg) }, a.Title, a.Text, &a.wording, a.Action, &a.act, func(gtx layout.Context) layout.Dimensions {
			if !a.Close {
				return layout.Dimensions{}
			}
			return th.SmallIconButton(gtx, &a.x, "dismiss", "Dismiss", true)
		})
	})
	return d, did
}

// news is what an Alert and a Toast have: an icon, a title over a text, with
// an action under them, and an X at the right. The texts can be selected with sel, and
// not when it is nil.
func (th *Theme) news(gtx layout.Context, lead layout.Widget, title, text string, sel *wording, action string, act *widget.Clickable, x layout.Widget) layout.Dimensions {
	var selTitle, selText *Selectable
	if sel != nil {
		selTitle, selText = &sel.title, &sel.text
	}
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceXS, Right: SpaceMNudge}.Layout(gtx, lead)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: SpaceSNudge}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				var kids []layout.FlexChild
				if title != "" {
					kids = append(kids, layout.Rigid(th.read(selTitle, th.Strong(Body, th.Fg1, title))))
				}
				if text != "" {
					c := th.Fg2
					if title == "" {
						c = th.Fg1
					}
					kids = append(kids, layout.Rigid(th.read(selText, th.Text(Body, c, text))))
				}
				if action != "" {
					kids = append(kids, layout.Rigid(layout.Spacer{Height: SpaceMNudge}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.SmallButton(gtx, act, Standard, action) }))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		}),
		layout.Rigid(layout.Spacer{Width: SpaceS}.Layout),
		layout.Rigid(x))
}
