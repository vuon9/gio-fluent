// Command window is the whole window of the docs.
package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget"

	"github.com/vuon9/rime"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("Runs"), app.Size(1100, 700), app.MinSize(480, 400))
		u, ops := newUI(rime.NewShaper(), systemDark()), new(op.Ops)
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					log.Fatal(e.Err)
				}
				os.Exit(0)
			case app.FrameEvent:
				gtx := app.NewContext(ops, e)
				u.update(gtx)
				u.layout(gtx)
				e.Frame(ops)
			}
		}
	}()
	app.Main()
}

// systemDark tells whether the Mac is dark now. It is false on other systems.
func systemDark() bool {
	style, _ := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	return strings.TrimSpace(string(style)) == "Dark"
}

type run struct {
	task   string
	kind   int // its place in kinds
	took   time.Duration
	failed bool
}

var kinds = []string{"Test", "Docs", "Design", "Upkeep"}

// clock writes d as minutes and seconds.
func clock(d time.Duration) string {
	return fmt.Sprintf("%d:%02d", int(d.Minutes()), int(d.Seconds())%60)
}

// ui is all that the window keeps from one frame to the next.
type ui struct {
	th   *rime.Theme
	runs []run
	open string // the task of the run in the drawer

	column rime.SideColumn
	places [2]widget.Clickable
	place  int // 1 for only the failed runs

	search  rime.Search
	table   rime.Table
	details rime.Drawer
	remove  widget.Clickable
	sure    rime.Dialog
	toasts  rime.Toasts
	palette rime.Palette
}

// With Fit a column is as wide as its text. The task takes the rest, and the kind
// goes when there is little room.
var columns = []rime.Column{{Title: "Task"}, {Title: "Kind", Fit: true, Goes: 1}, {Title: "State", Fit: true}, {Title: "Time", Fit: true, End: true}}

func newUI(shaper *text.Shaper, dark bool) *ui {
	th := rime.New(dark, shaper, rime.NewAccent(color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}, dark))
	th.SetRoom(rime.RoomSky)
	return &ui{
		th:      th,
		runs:    []run{{"Fix the sign-in test", 0, 252 * time.Second, false}, {"Write release notes", 1, 95 * time.Second, false}, {"Check the links", 1, 48 * time.Second, true}, {"Sort the list", 0, 142 * time.Second, false}, {"Draw the icons again", 2, 363 * time.Second, false}, {"Update the packages", 3, 190 * time.Second, true}},
		column:  rime.SideColumn{Title: "Views"},
		details: rime.Drawer{Title: "Details", Beside: true, Size: 280},
		toasts:  rime.Toasts{Corner: rime.ToastBottomRight}, // the search and the total are at the top
		palette: rime.Palette{Hint: "What do you want to do?"},
	}
}

// shown are the runs in the table.
func (u *ui) shown() []run {
	var out []run
	for _, r := range u.runs {
		if (u.place == 0 || r.failed) && strings.Contains(strings.ToLower(r.task), strings.ToLower(u.search.Text())) {
			out = append(out, r)
		}
	}
	return out
}

// update takes what was clicked and typed, before anything is drawn.
func (u *ui) update(gtx layout.Context) {
	for {
		e, ok := gtx.Event(key.Filter{Required: key.ModShortcut, Name: "K"}) // Cmd-K, or Ctrl-K
		if !ok {
			break
		}
		if e, ok := e.(key.Event); ok && e.State == key.Press {
			u.palette.Show()
		}
	}
	for i := range u.places {
		if u.places[i].Clicked(gtx) {
			u.place, u.column.Open = i, false
		}
	}
	runs := u.shown()
	if i := u.table.Clicked(gtx, len(runs)); i >= 0 {
		u.open, u.details.Open = runs[i].task, true
	}
	if u.remove.Clicked(gtx) {
		u.sure = rime.Dialog{Title: "Delete this run?", Text: "Its log goes too.", Action: "Delete", Danger: true}
		u.sure.Show()
	}
}

// layout draws the window, from the back to the front.
func (u *ui) layout(gtx layout.Context) {
	th := u.th
	th.Begin(gtx)
	th.Backdrop(gtx, false)

	room := u.details.Room() // the drawer is beside the page where there is room for both
	if gtx.Constraints.Max.X < gtx.Dp(900) {
		room = layout.Inset{}
	}
	room.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.SideColumn(gtx, &u.column, u.side, u.page)
	})

	th.Drawer(gtx, &u.details, u.about)
	all := gtx
	all.Constraints = layout.Exact(gtx.Constraints.Max)
	layout.NE.Layout(all, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, &u.toasts) })
	if th.Dialog(gtx, &u.sure, nil) == rime.Agreed {
		u.delete(u.open)
		gtx.Execute(op.InvalidateCmd{}) // the page was drawn before this
	}
	switch th.Palette(gtx, &u.palette, []rime.MenuItem{{Icon: "list", Label: "All runs"}, {Icon: "warning", Label: "Failed runs"}}) {
	case 0:
		u.place = 0
		gtx.Execute(op.InvalidateCmd{})
	case 1:
		u.place = 1
		gtx.Execute(op.InvalidateCmd{})
	}
	th.End(gtx)
}

func (u *ui) delete(task string) {
	was := u.runs
	u.runs = slices.DeleteFunc(slices.Clone(was), func(r run) bool { return r.task == task })
	u.details.Open = false
	u.toasts.Add(rime.Toast{Text: "Deleted " + task, Action: "Undo", Do: func() { u.runs = was }, For: 6 * time.Second})
}

// side is what is in the column at the left.
func (u *ui) side(gtx layout.Context) layout.Dimensions {
	th := u.th
	th.Arrows(gtx, []*widget.Clickable{&u.places[0], &u.places[1]}, u.place, false) // the arrow keys go through them
	return layout.UniformInset(rime.SpaceM).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.NavItem(gtx, &u.places[0], "list", "All runs", "", false, u.place == 0)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return th.NavItem(gtx, &u.places[1], "warning", "Failed", "", false, u.place == 1)
			}))
	})
}

// page is the pane beside the column. Its title says which runs these are, as the
// window's own title has the name of the app.
func (u *ui) page(gtx layout.Context) layout.Dimensions {
	th, runs := u.th, u.shown()
	title := "All runs"
	if u.place == 1 {
		title = "Failed runs"
	}
	return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions { // the button of the side column is in here
				return th.TitleBar(gtx, th.PaneTitle(title), layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.Search(gtx, &u.search)
				}))
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				if len(runs) == 0 {
					return th.Empty(gtx, "search", "Nothing found", "Try another word.")
				}
				return layout.Inset{Left: rime.SpaceM, Right: rime.SpaceM, Bottom: rime.SpaceM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions { return u.total(gtx, runs) }),
						layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return u.list(gtx, runs) }))
				})
			}))
	})
}

// total is the one number that matters most here, large, over what it counts.
func (u *ui) total(gtx layout.Context, runs []run) layout.Dimensions {
	th, sum := u.th, time.Duration(0)
	for _, r := range runs {
		sum += r.took
	}
	return layout.Inset{Top: rime.SpaceXL, Bottom: rime.SpaceXL, Left: rime.SpaceM}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(th.Strong(rime.Title*8/5, th.Fg1, clock(sum)).Layout),
			layout.Rigid(th.Text(rime.Body, th.Fg3, fmt.Sprintf("minutes in %d runs", len(runs))).Layout))
	})
}

// list is the table. The task and the time stand out, the time lines up at the
// right, and each kind has its own color.
func (u *ui) list(gtx layout.Context, runs []run) layout.Dimensions {
	th := u.th
	picked := func(row int) bool { return u.details.Open && runs[row].task == u.open }
	return th.Table(gtx, &u.table, columns, len(runs), picked, func(gtx layout.Context, row, col int) layout.Dimensions {
		switch r := runs[row]; {
		case col == 0:
			return th.Line(rime.Body, th.Fg1, r.task).Layout(gtx)
		case col == 1:
			_, bg, fg := th.Hue(r.kind)
			return th.Badge(gtx, kinds[r.kind], bg, fg)
		case col == 2 && r.failed:
			return th.Status(rime.Error, "Failed")(gtx)
		case col == 2:
			return th.Status(rime.Success, "Done")(gtx)
		default:
			return th.Strong(rime.Body, th.Fg1, clock(r.took)).Layout(gtx)
		}
	})
}

// about is what is in the drawer.
func (u *ui) about(gtx layout.Context) layout.Dimensions {
	th := u.th
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(th.Strong(rime.Subtitle, th.Fg1, u.open).Layout),
		layout.Rigid(layout.Spacer{Height: rime.SpaceS}.Layout),
		layout.Rigid(th.Text(rime.Body, th.Fg2, "The table stays usable while this is open. Drag the left edge to make it wider.").Layout),
		layout.Rigid(layout.Spacer{Height: rime.SpaceL}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &u.remove, rime.Danger, "delete", "Delete")
		}))
}
