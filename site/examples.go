package main

import (
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/vuon9/rime"
)

// The examples of the docs. The page shows the code between "//doc:name" and
// "//doc:end" as it is here, so it always builds, and a picture of what it draws.

type example struct {
	id, title string
	names     string      // what it shows of rime; their comments are its text
	size      image.Point // of the picture, in dp
	draw      func(gtx layout.Context, th *rime.Theme) layout.Dimensions
	window    bool // it lies over the whole window; the others are put on a pane
}

var examples = []example{
	{"buttons", "Buttons", "Theme.Button Kind", image.Pt(640, 120), buttons, false},
	{"fields", "Text fields", "Field", image.Pt(640, 236), fields, false},
	{"choices", "Choices", "Theme.Checkbox Theme.Switch", image.Pt(640, 152), choices, false},
	{"menu", "Menus", "Menu Theme.Menu", image.Pt(640, 230), menu, false},
	{"settings", "Settings", "Theme.Group Theme.Setting Theme.Item Theme.Status Theme.Heading", image.Pt(640, 278), settings, false},
	{"list", "Lists", "Item Theme.ListItem", image.Pt(640, 188), list, false},
	{"table", "Tables", "Table Theme.Table", image.Pt(640, 262), table, false},
	{"alerts", "Alerts", "Alert", image.Pt(640, 198), alerts, false},
	{"toasts", "Notifications", "Toast Theme.ToastStack", image.Pt(640, 210), toasts, true},
	{"dialog", "Dialogs", "Dialog", image.Pt(640, 240), dialog, true},
	{"chat", "Chat", "Theme.Message Theme.Step Composer", image.Pt(640, 350), chat, false},
	{"code", "Code", "Code Theme.Code Theme.CodeView", image.Pt(640, 212), codeBlock, false},
	{"palette", "Command palette", "Palette", image.Pt(640, 400), palette, true},
}

//doc:buttons
var save, cancel, remove widget.Clickable

func buttons(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if save.Clicked(gtx) {
		// save it
	}
	gap := layout.Rigid(layout.Spacer{Width: 8}.Layout)
	return layout.Flex{}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &save, rime.Primary, "checkmark", "Save")
		}), gap,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &cancel, rime.Standard, "", "Cancel")
		}), gap,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &remove, rime.Danger, "", "Delete")
		}))
}

//doc:end

//doc:fields
var name = rime.Field{Label: "Name", Hint: "webshop", Required: true}
var repo = rime.Field{Label: "Repository", Hint: "https://", Icon: "branch_fork",
	Err: "Start with https://"}

func fields(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &name) }),
		layout.Rigid(layout.Spacer{Height: 16}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &repo) }))
}

//doc:end

//doc:choices
var mail, notify widget.Clickable
var mailOn, notifyOn = true, true

func choices(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if mail.Clicked(gtx) {
		mailOn = !mailOn
	}
	if notify.Clicked(gtx) {
		notifyOn = !notifyOn
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Checkbox(gtx, &mail, mailOn, "Email me when it is done")
		}),
		layout.Rigid(layout.Spacer{Height: 12}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Switch(gtx, &notify, notifyOn)
		}))
}

//doc:end

//doc:menu
var sizes = rime.Menu{Field: true}
var size int

func menu(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	names := []string{"Small", "Medium", "Large"}
	items := make([]rime.MenuItem, len(names))
	for i, n := range names {
		items[i] = rime.MenuItem{Label: n, Checked: i == size}
	}
	d, picked := th.Menu(gtx, &sizes, "", names[size], items, false)
	if picked >= 0 {
		size = picked
	}
	return d
}

//doc:end

//doc:settings
var calendar, signIn, add widget.Clickable
var thinking widget.Clickable

func settings(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Heading(gtx, "Connections", "What the app can reach", func(gtx layout.Context) layout.Dimensions {
				return th.SmallButton(gtx, &add, rime.Standard, "Add")
			})
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Group(gtx, "",
				th.Item(rime.Item{Icon: "branch_fork", Name: "Code host", About: "Reads pull requests",
					Ends: []layout.Widget{th.Status(rime.Success, "Connected")}}),
				th.Item(rime.Item{Icon: "calendar_clock", Name: "Calendar", Err: "The sign-in ran out.",
					Click: &calendar, Ends: []layout.Widget{th.Status(rime.Error, "Signed out")}}),
				th.Setting("Show thinking", "", func(gtx layout.Context) layout.Dimensions {
					return th.Switch(gtx, &thinking, true)
				}))
		}))
}

//doc:end

//doc:list
var branches [2]widget.Clickable
var stop widget.Clickable
var branch int

func list(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	items := []rime.Item{
		{Icon: "branch_fork", Name: "main", About: "Up to date"},
		{Icon: "branch_fork", Name: "dark-theme", About: "4 changes", Ends: []layout.Widget{
			func(gtx layout.Context) layout.Dimensions {
				return th.SmallIconButton(gtx, &stop, "dismiss", "Remove", true)
			}}},
	}
	var rows []layout.FlexChild
	for i, it := range items {
		it.Click = &branches[i]
		if it.Click.Clicked(gtx) {
			branch = i
		}
		rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.ListItem(gtx, it, i == branch)
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

//doc:end

//doc:table
var runs rime.Table
var columns = []rime.Column{{Title: "Task", Sort: true}, {Title: "Time", Width: 90, End: true, Sort: true}}
var tasks = [][]string{{"Fix the sign-in", "4:12"}, {"Write the notes", "1:35"}, {"Sort the list", "2:22"}}

func table(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if runs.Sorted(gtx, columns) {
		// sort tasks by runs.SortBy and runs.Desc
	}
	picked := func(row int) bool { return row == 1 }
	return th.Table(gtx, &runs, columns, len(tasks), picked, func(gtx layout.Context, row, col int) layout.Dimensions {
		return th.Line(rime.Body, th.Fg1, tasks[row][col]).Layout(gtx)
	})
}

//doc:end

//doc:alerts
var limit = rime.Alert{Tone: rime.Warning, Title: "You are close to today's limit",
	Text: "Work stops when it is reached.", Action: "Raise the limit", Close: true}

func alerts(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	d, raise := th.Alert(gtx, &limit)
	if raise {
		// raise the limit
	}
	return d
}

//doc:end

//doc:toasts
var notes rime.Toasts

func saved() {
	notes.Add(rime.Toast{Tone: rime.Success, Title: "Saved", Text: "Your notes are up to date.",
		Action: "Undo", Do: func() { /* undo it */ }, For: 6 * time.Second})
}

func toasts(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return layout.NE.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.ToastStack(gtx, &notes)
	})
}

//doc:end

//doc:dialog
var ask = rime.Dialog{Title: "Delete 3 runs?", Text: "Their logs go too.", Action: "Delete 3 runs", Danger: true}

func dialog(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	// ask.Show() opens it, for example when a button is clicked.
	if th.Dialog(gtx, &ask, nil) == rime.Agreed {
		// delete them
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end

//doc:chat
var step widget.Clickable
var box = rime.Composer{Hint: "Ask anything"}
var sleep rime.Code

func chat(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if sent, _ := box.Update(gtx); sent != "" {
		// send it
	}
	gap := layout.Rigid(layout.Spacer{Height: 10}.Layout)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Message(gtx, th.Text(rime.Body, th.Fg1, "Why is the test slow?").Layout)
		}), gap,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return th.Step(gtx, &step, "document_text", "Read 2 files", false, false)
		}), gap,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			sleep.SetText("time.Sleep(3 * time.Second)")
			return th.Code(gtx, "store_test.go", &sleep)
		}), gap,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Composer(gtx, &box) }))
}

//doc:end

//doc:code
var greet = &rime.Code{Numbers: true}
var copyIt widget.Clickable

func init() {
	greet.SetText("func greet() string {\n\treturn \"Hello\"\n}")
	// The colors come from your highlighter: the length and kind of each token.
	// What has no token stays plain.
	greet.Colors = [][]rime.CodeToken{
		{{Len: 4, Kind: rime.CodeKeyword}, {Len: 1}, {Len: 5, Kind: rime.CodeFunction}, {Len: 3}, {Len: 6, Kind: rime.CodeType}},
		{{Len: 1}, {Len: 6, Kind: rime.CodeKeyword}, {Len: 1}, {Len: 7, Kind: rime.CodeString}},
	}
}

func codeBlock(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if copyIt.Clicked(gtx) {
		greet.Copy(gtx) // the selected text, or all of it
	}
	// th.CodeView shows a whole file instead, over all the room there is.
	return th.Code(gtx, "greet.go", greet, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return th.SmallIconButton(gtx, &copyIt, "copy", "Copy", true)
	}))
}

//doc:end

//doc:palette
var find = rime.Palette{Hint: "What do you want to do?"}

func palette(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	// find.Show() opens it, for example on Cmd-K.
	commands := []rime.MenuItem{
		{Label: "Go to", Heading: true},
		{Icon: "chat", Label: "Sessions"},
		{Icon: "settings", Label: "Settings", Key: "⌘,"},
	}
	switch th.Palette(gtx, &find, commands) {
	case 1:
		// show the sessions
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end
