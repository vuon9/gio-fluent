package main

import (
	"html/template"
	"image"
	"time"

	"gioui.org/layout"
	"gioui.org/widget"

	"github.com/vuon9/rime"
)

// The examples of the docs. The page shows the code between "//doc:name" and
// "//doc:end" as it is here, so it always builds, and a picture of what it draws.

type example struct {
	id, title string        // with no title, it goes on with the part before it
	names     string        // what it shows of rime; their comments are its text
	about     template.HTML // what no comment says, before them
	size      image.Point   // of the picture, in dp
	draw      func(gtx layout.Context, th *rime.Theme) layout.Dimensions
	window    bool        // it lies over the whole window; the others are put on a pane
	hover     image.Point // where the pointer is, in dp
	click     bool        // it presses there, to open what opens
	then      image.Point // where the pointer goes after that
	types     string      // it types this in what has the keys
}

// group is the examples about one kind of thing.
type group struct {
	ID, Title string
	Examples  []example
}

var groups = []group{
	{"controls", "Controls", []example{
		{id: "buttons", title: "Buttons", names: "Theme.Button Kind", size: image.Pt(640, 120), draw: buttons},
		{id: "small", names: "Theme.IconButton Theme.SmallButton Theme.SmallIconButton Theme.SmallIconToggle Theme.SmallIconOff Theme.Toggle", size: image.Pt(640, 120), draw: small},
		{id: "toolbar", title: "Toolbars", names: "Toolbar Theme.Toolbar Search Theme.Search", size: image.Pt(640, 128), draw: toolbar},
		{id: "fields", title: "Text fields", names: "Field Theme.Field", size: image.Pt(640, 382), draw: fields},
		{id: "enter", about: "To do something on Enter in one field, make a <a href=\"#form\">Form</a> of that field. Its <code>Sent</code> is true for Enter and for a click on the button. With <code>Submit</code> the <code>Editor</code> of a field reports a <code>widget.SubmitEvent</code> too, but laying out the field takes it. So ask <code>Editor.Update</code> before that.",
			size: image.Pt(640, 200), draw: newsletter},
		{id: "inline", about: "In a slim bar of options there is no room for a label over the box. With <code>Inline</code> it stands in the box. <code>Colors</code> gives a pattern, a query or a path the colors of code, as it is typed.",
			size: image.Pt(640, 166), draw: inline},
		{id: "number", title: "Number fields", names: "NumberField Theme.NumberField", size: image.Pt(640, 148), draw: numbers},
		{id: "autocomplete", title: "Autocomplete", names: "Autocomplete Theme.Autocomplete", size: image.Pt(640, 360), draw: autocomplete, hover: image.Pt(300, 84), click: true},
		{id: "combobox", title: "Combobox", names: "Combobox Theme.Combobox", size: image.Pt(640, 360), draw: combobox, hover: image.Pt(500, 84), click: true},
		{id: "code-field", title: "Sign-in codes", names: "CodeField Theme.CodeField", size: image.Pt(640, 180), draw: enterCode},
		{id: "form", title: "Forms", names: "Form CheckTime Theme.FieldOf", size: image.Pt(640, 308), draw: account},
		{id: "read-only", title: "Read-only controls", names: "Theme.ReadOnly", size: image.Pt(640, 206), draw: onlyRead},
		{id: "disabled", title: "Disabled controls", about: "Every control is dim and takes no clicks in a disabled <code>gtx</code>. For one that still shows its value in full strength, use <a href=\"#read-only\">ReadOnly</a>.",
			size: image.Pt(640, 220), draw: disabled},
		{id: "choices", title: "Choices", names: "Theme.Checkbox Theme.CheckAll CheckGroup Theme.Radio Theme.Arrows Theme.Switch Theme.Check", size: image.Pt(640, 288), draw: choices},
		{id: "views", title: "Tabs", names: "Tabs Tab Theme.TabRow Theme.Segmented Theme.SegmentedUpright Theme.SegmentedFill Theme.Chips", size: image.Pt(640, 250), draw: views},
		{id: "values", title: "Sliders", names: "Theme.Slider StepSlider Theme.StepSlider RangeSlider KnobsMeet Theme.RangeSlider Theme.Stepper", size: image.Pt(640, 252), draw: values},
		{id: "upright", title: "From the top down", about: "A toolbar, tabs, a segmented switch, sliders and a menu bar can go from the top down too. Up and Down then do what Left and Right did.",
			size: image.Pt(640, 230), draw: upright},
		{id: "dates", title: "Dates and times", names: "DatePicker TimePicker Theme.DatePicker Theme.TimePicker", size: image.Pt(640, 470), draw: dates, hover: image.Pt(120, 60), click: true},
		{id: "ranges", names: "DateRange Theme.DateRange", size: image.Pt(640, 420), draw: ranges, hover: image.Pt(120, 60), click: true},
		{id: "colors", title: "Colors", names: "ColorPicker Theme.ColorPicker Theme.ColorButton ColorMode", size: image.Pt(640, 472), draw: colors},
		{id: "select", title: "Select", about: "A select is a <a href=\"#menu\">Menu</a> with <code>Field</code>. For a long list, use a <a href=\"#combobox\">Combobox</a>, which finds by typing.",
			size: image.Pt(640, 320), draw: selects, hover: image.Pt(460, 88), click: true},
		{id: "menu", title: "Menus", names: "Menu MenuItem Theme.Menu Theme.IconMenu ContextMenu Theme.Context Theme.BarMenu Theme.BarItem", size: image.Pt(640, 230), draw: menu},
		{id: "submenu", about: "An item can have a shortcut, a hint, a line over it, and a menu of its own.",
			size: image.Pt(640, 260), draw: subMenus, hover: image.Pt(80, 60), click: true, then: image.Pt(110, 124)},
		{id: "menubar", title: "Menu bars", names: "Menubar MenubarMenu Theme.Menubar", size: image.Pt(640, 124), draw: appMenus},
		{id: "popover", title: "Popovers", names: "Popover PopoverSide Theme.Popover Waits", size: image.Pt(640, 246), draw: popover, hover: image.Pt(70, 46), click: true},
		{id: "preview", about: "With <code>Preview</code> it is a look at what a control goes to, and with <code>Arrow</code> it points at the control.",
			size: image.Pt(640, 200), draw: preview, hover: image.Pt(80, 58)},
		{id: "navigation", title: "Navigation menus", about: "This is no part of its own: a <a href=\"#toolbar\">Toolbar</a> with a <a href=\"#popover\">Popover</a> for each group, and <a href=\"#list\">list items</a> on its card.", size: image.Pt(640, 246), draw: navigation, hover: image.Pt(150, 46), click: true},
		{id: "palette", title: "Command palette", names: "Palette Theme.Palette", size: image.Pt(640, 400), draw: palette, window: true},
		{id: "spotlight", title: "Spotlight", names: "Spotlight Theme.Spotlight", size: image.Pt(640, 220), draw: spotlightBar, window: true, types: "no"},
	}},
	{"layout", "Layout", []example{
		{id: "glass", title: "Glass", names: "Theme.Backdrop Theme.Glass Theme.Float Theme.SetRoom Theme.SetOpacity Room Corners Theme.CornerTiles Theme.CornerTile", size: image.Pt(640, 250), draw: glass, window: true},
		{id: "titlebar", title: "Title bars", names: "Theme.TitleBar Theme.PaneTitle", size: image.Pt(640, 140), draw: titleBar, window: true},
		{id: "sidecolumn", title: "Side column", names: "SideColumn Theme.SideColumn", size: image.Pt(640, 260), draw: sideColumn, window: true},
		{id: "side", names: "Theme.NavItem Theme.Section", size: image.Pt(640, 242), draw: side},
		{id: "cards", title: "Cards", names: "Theme.Card Theme.CardButton Theme.Divider Theme.Empty", size: image.Pt(640, 384), draw: cards},
		{id: "settings", title: "Setting rows", names: "Theme.Group Theme.Setting Theme.Item Theme.Heading", size: image.Pt(640, 278), draw: settings},
		{id: "list", title: "Lists", names: "Item Theme.ListItem Theme.Row Scroll Theme.Scroll", size: image.Pt(640, 224), draw: list},
		{id: "listbox", title: "Lists to pick from", names: "Listbox Theme.Listbox", size: image.Pt(640, 336), draw: listbox},
		{id: "area", title: "Scroll areas", names: "ScrollArea Theme.ScrollArea", size: image.Pt(640, 260), draw: scrollArea},
		{id: "tree", title: "Trees", names: "Tree TreeItem Theme.Tree", size: image.Pt(640, 290), draw: tree},
		{id: "table", title: "Tables", names: "Table Column Theme.Table", size: image.Pt(640, 262), draw: table},
		{id: "bars", title: "Charts", names: "Chart Series Theme.BarChart", size: image.Pt(640, 270), draw: bars, hover: image.Pt(300, 120)},
		{id: "lines", names: "Theme.LineChart", size: image.Pt(640, 270), draw: lines, hover: image.Pt(420, 120)},
	}},
	{"feedback", "Feedback", []example{
		{id: "alerts", title: "Alerts", names: "Alert Theme.Alert Tone", size: image.Pt(640, 198), draw: alerts},
		{id: "toasts", title: "Notifications", about: "They lie over the window, so put them in the corner with nothing in it. In a small window, say it in the window itself, such as with <code>th.Alert</code>.", names: "Toasts Toast ToastCorner Theme.ToastStack Theme.ToastBell", size: image.Pt(640, 210), draw: toasts, window: true},
		{id: "note", names: "Note Theme.NoteFor", size: image.Pt(640, 136), draw: noted, hover: image.Pt(90, 60), click: true},
		{id: "dialog", title: "Dialogs", names: "Dialog Theme.Dialog Answer", size: image.Pt(640, 240), draw: dialog, window: true},
		{id: "dialog-form", about: "With <code>Form</code> the dialog stays open while a field in it is wrong. It is <code>Agreed</code> only when all is right.",
			size: image.Pt(640, 480), draw: dialogForm, window: true},
		{id: "drawer", title: "Drawers", names: "Drawer Theme.Drawer Side", size: image.Pt(640, 300), draw: detailsPanel, window: true},
		{id: "stacked", names: "Theme.Behind", size: image.Pt(640, 300), draw: stacked, window: true},
		{id: "confirm", names: "Theme.Confirm Theme.ConfirmChoices", size: image.Pt(640, 200), draw: confirm},
		{id: "tips", title: "Tooltips", names: "Theme.TipFor Theme.Tips TipPlace Theme.Tip Theme.TipAbove Theme.Popup", size: image.Pt(640, 190), draw: tips, hover: image.Pt(270, 60)},
		{id: "progress", title: "Progress", names: "Progress Theme.Progress Theme.Meter Theme.MeterIn Theme.Ring Theme.RingIn Theme.Spinner", size: image.Pt(640, 264), draw: progress},
		{id: "countdown", names: "Theme.RingOf", size: image.Pt(640, 248), draw: countdown},
		{id: "avatars", title: "Avatars", names: "Avatar Theme.Avatar Theme.AvatarStack", size: image.Pt(640, 124), draw: avatars},
		{id: "badges", title: "Badges", names: "Theme.Badge Theme.Hue Theme.Status", size: image.Pt(640, 204), draw: badges},
	}},
	{"content", "Content", []example{
		{id: "text", title: "Text", names: "Theme.Text Selectable Theme.Selectable Theme.Strong Theme.Line Theme.Label", size: image.Pt(640, 234), draw: texts},
		{id: "text-styles", names: "TextStyle", size: image.Pt(640, 124), draw: styles},
		{id: "find-text", title: "Find in the window", names: "Find Theme.Find Findable", size: image.Pt(640, 260), draw: findText, window: true, types: "glass"},
		{id: "code", title: "Code", names: "Code Theme.Code Theme.CodeView CodeToken CodeKind", size: image.Pt(640, 212), draw: codeBlock},
		{id: "messages", title: "Messages", names: "Theme.Message Theme.Step", size: image.Pt(640, 212), draw: messages},
		{id: "composer", title: "Chat box", names: "Composer Theme.Composer", size: image.Pt(640, 174), draw: composer},
	}},
}

// finds are the names people look for, and where each is on the components page.
var finds = []struct{ Name, Part, ID string }{
	{"Accordion, collapsible", "Item in a Group, Section", "settings"},
	{"Alert dialog", "Dialog with Danger", "dialog"},
	{"Checkbox group", "CheckAll", "choices"},
	{"Code folding", "Code with Fold", "code"},
	{"Context menu, right-click", "ContextMenu", "menu"},
	{"Data grid", "Table", "table"},
	{"Disabled", "gtx.Disabled", "disabled"},
	{"Dropdown menu", "Menu", "menu"},
	{"Find in page, Ctrl-F", "Find", "find-text"},
	{"Graph", "BarChart, LineChart", "bars"},
	{"Hover card, preview card", "Popover with Preview", "preview"},
	{"Modal", "Dialog", "dialog"},
	{"Navigation menu", "Toolbar and Popover", "navigation"},
	{"One-time code, PIN", "CodeField", "code-field"},
	{"Password", "Field with Password", "fields"},
	{"Rich text, bold, italic", "Selectable with Styles", "text-styles"},
	{"Select, dropdown list", "Menu with Field", "select"},
	{"Separator", "Divider", "cards"},
	{"Sheet, side panel", "Drawer", "drawer"},
	{"Sidebar", "SideColumn", "sidecolumn"},
	{"Snackbar, toast", "Toasts", "toasts"},
	{"Spinbox", "NumberField, Stepper", "number"},
	{"Spinner, loading", "Spinner, Progress", "progress"},
	{"Submenu", "MenuItem with Sub", "submenu"},
	{"Tags, multi-select", "Combobox with Several", "combobox"},
	{"Toggle group", "Segmented, Chips", "views"},
	{"Tooltip", "TipFor", "tips"},
}

// apart are pictures for the other pages.
var apart = []example{
	{id: "sizes", title: "The same controls in each size", size: image.Pt(640, 330), draw: sizesSide},
}

// examples are those of every group.
func examples() []example {
	var all []example
	for _, g := range groups {
		all = append(all, g.Examples...)
	}
	return all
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
var secret = rime.Field{Label: "Password", Password: true}
var hourly = rime.NumberField{Field: rime.Field{Label: "Per hour", Before: "$"}, Value: 25, Max: 500, Digits: 2} // Commas, Round, Wheel and Over are options

func fields(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &name) }),
		layout.Rigid(layout.Spacer{Height: 16}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &repo) }),
		layout.Rigid(layout.Spacer{Height: 16}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &secret) }),
		layout.Rigid(layout.Spacer{Height: 16}.Layout),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = gtx.Dp(150)
			d, _ := th.NumberField(gtx, &hourly) // and whether hourly.Value changed now
			return d
		}))
}

//doc:end

//doc:choices
var mail, notify, normal, large, logs, all widget.Clickable
var mailOn, notifyOn, isLarge, logsOn = true, true, false, true
var systems [2]widget.Clickable
var systemOn = [2]bool{true, false}

func choices(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if mail.Clicked(gtx) {
		mailOn = !mailOn
	}
	count := 0
	for i := range systems {
		if systems[i].Clicked(gtx) {
			systemOn[i] = !systemOn[i]
		}
		if systemOn[i] {
			count++
		}
	}
	if all.Clicked(gtx) { // on for all, or off when all are on
		on := count < 2
		systemOn, count = [2]bool{on, on}, 0
		if on {
			count = 2
		}
	}
	if notify.Clicked(gtx) {
		notifyOn = !notifyOn
	}
	if logs.Clicked(gtx) {
		logsOn = !logsOn
	}
	if normal.Clicked(gtx) {
		isLarge = false
	}
	if large.Clicked(gtx) {
		isLarge = true
	}
	size := 0
	if isLarge {
		size = 1
	}
	th.Arrows(gtx, []*widget.Clickable{&normal, &large}, size, true) // the arrow keys pick the other
	return column(gtx, 14,
		func(gtx layout.Context) layout.Dimensions {
			return th.Checkbox(gtx, &mail, mailOn, "Email me when it is done")
		},
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 20,
				func(gtx layout.Context) layout.Dimensions { return th.CheckAll(gtx, &all, count, 2, "Every system") },
				func(gtx layout.Context) layout.Dimensions {
					return th.Checkbox(gtx, &systems[0], systemOn[0], "macOS")
				},
				func(gtx layout.Context) layout.Dimensions {
					return th.Checkbox(gtx, &systems[1], systemOn[1], "Linux")
				})
		},
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 20,
				func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, &normal, !isLarge, "Normal") },
				func(gtx layout.Context) layout.Dimensions { return th.Radio(gtx, &large, isLarge, "Large") })
		},
		func(gtx layout.Context) layout.Dimensions { return th.Switch(gtx, &notify, notifyOn) },
		func(gtx layout.Context) layout.Dimensions {
			// Check is only the box: here all of the row is what is clicked.
			return logs.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 6}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return row(gtx, 10,
						func(gtx layout.Context) layout.Dimensions { return th.Check(gtx, logsOn) },
						th.Text(rime.Body, th.Fg1, "Logs").Layout,
						th.Text(rime.Caption, th.Fg3, "12 files, 3 MB").Layout)
				})
			})
		})
}

//doc:end

//doc:menu
var sizes, model = rime.Menu{Field: true}, rime.Menu{Title: "Model"}
var options = rime.Menu{Title: "More"}
var onFile rime.ContextMenu
var size int
var sync widget.Clickable

func menu(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	names := []string{"Small", "Medium", "Large"}
	items := make([]rime.MenuItem, len(names))
	for i, n := range names {
		items[i] = rime.MenuItem{Label: n, Checked: i == size}
	}
	acts := []rime.MenuItem{{Icon: "rename", Label: "Rename"}, {Icon: "delete", Label: "Delete", Danger: true}}
	return row(gtx, 20,
		func(gtx layout.Context) layout.Dimensions {
			d, picked := th.Menu(gtx, &sizes, "", names[size], items, false)
			if picked >= 0 {
				size = picked
			}
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			d, picked := th.IconMenu(gtx, &options, "more_horizontal", false, acts)
			if picked == 1 {
				// delete it
			}
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			// A right-click opens it. "main.go" says which row it is for.
			d, _ := th.Context(gtx, &onFile, "main.go", func() []rime.MenuItem { return acts }, func(gtx layout.Context) layout.Dimensions {
				return th.Card(gtx, th.Text(rime.Body, th.Fg1, "Right-click me").Layout)
			})
			return d
		},
		// For the bar at the bottom of a window: a menu that opens upward, and an item.
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = gtx.Dp(28)
			d, _ := th.BarMenu(gtx, &model, items, th.Text(rime.Caption, th.Fg2, "Fast").Layout)
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = gtx.Dp(28)
			return sync.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return th.BarItem(gtx, sync.Hovered(), th.Text(rime.Caption, th.Fg2, "In sync").Layout)
			})
		})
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
var stop, newBranch widget.Clickable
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
	// Row is only the line: you say what is in it.
	rows = append(rows, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return newBranch.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return th.Row(gtx, newBranch.Hovered(), false, th.Text(rime.Body, th.BrandFg, "New branch").Layout)
		})
	}))
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

//doc:end

//doc:table
var runs = rime.Table{SortBy: rime.Unsorted, Boxes: true, Picked: 1, Resize: true}
var columns = []rime.Column{{Title: "Task", Sort: true}, {Title: "Time", Fit: true, End: true, Sort: true}} // Fit: as wide as its text
var tasks = [][]string{{"Fix the sign-in", "4:12"}, {"Write the notes", "1:35"}, {"Sort the list", "2:22"}}
var pickedTasks = map[string]bool{"Write the notes": true}

func table(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if runs.Sorted(gtx, columns) {
		// sort tasks by runs.SortBy and runs.Desc
	}
	if row := runs.Clicked(gtx, len(tasks)); row >= 0 {
		// open it
	}
	picked := func(row int) bool { return pickedTasks[tasks[row][0]] }
	from, to, on := runs.Picks(gtx, len(tasks), picked)
	for _, task := range tasks[from:to] { // none, one, or many
		if delete(pickedTasks, task[0]); on {
			pickedTasks[task[0]] = true
		}
	}
	runs.Picked = len(pickedTasks)
	// runs.Size = "compact" makes the rows lower in an app that is roomy.
	// Only the cells in view are asked for, so there can be 500,000 rows.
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
var notes rime.Toasts // Corner and Most say where they are, and how many show

func saved() {
	notes.Add(rime.Toast{Tone: rime.Success, Title: "Saved", Text: "Your notes are up to date.",
		Action: "Undo", Do: func() { /* undo it */ }, For: 6 * time.Second})
}

// upload is a task that one notification follows from start to end.
func upload(send func(done func(error))) {
	id := notes.Add(rime.Toast{Busy: true, Text: "Uploading"})
	send(func(err error) {
		if err != nil {
			notes.Change(id, rime.Toast{Tone: rime.Error, Title: "Could not upload", Text: err.Error()})
			return
		}
		notes.Change(id, rime.Toast{Tone: rime.Success, Text: "Uploaded", For: 4 * time.Second})
	})
}

func toasts(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	layout.NE.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.ToastStack(gtx, &notes) })
	// The bell goes in a bar of your window. It counts them, and a click hides them.
	return layout.UniformInset(20).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.NW.Layout(gtx, func(gtx layout.Context) layout.Dimensions { return th.ToastBell(gtx, &notes) })
	})
}

//doc:end

//doc:dialog
var ask = rime.Dialog{Title: "Delete 3 runs?", Text: "Their logs go too.", Action: "Delete 3 runs", Danger: true}

func dialog(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	// ask.Show() opens it, for example when a button is clicked.
	// A click beside it does not close it, because of Danger. Stay does that for any
	// dialog, and with Beside the window can be used while it is open.
	if th.Dialog(gtx, &ask, nil) == rime.Agreed {
		// delete them
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end

//doc:messages
var step widget.Clickable
var stepOpen bool

func messages(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if step.Clicked(gtx) {
		stepOpen = !stepOpen
	}
	return column(gtx, 10,
		func(gtx layout.Context) layout.Dimensions {
			return th.Message(gtx, th.Text(rime.Body, th.Fg1, "Why is the test slow?").Layout)
		},
		func(gtx layout.Context) layout.Dimensions { // a click shows more
			return th.Step(gtx, &step, "document_text", "Read 2 files", false, stepOpen)
		},
		func(gtx layout.Context) layout.Dimensions { // still busy
			return th.Step(gtx, nil, "", "Running the test", true, false)
		})
}

//doc:end

//doc:composer
var box = rime.Composer{Hint: "Ask anything"}
var attach widget.Clickable

func composer(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if sent, _ := box.Update(gtx); sent != "" {
		// send it
	}
	return th.Composer(gtx, &box, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
		return th.SmallIconButton(gtx, &attach, "attach", "Attach a file", false)
	}))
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

//doc:spotlight
var spot = rime.Spotlight{Hint: "Find a note", Open: true}

func spotlightBar(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	notes := []rime.MenuItem{
		{Icon: "document", Label: "Meeting notes", Hint: "Yesterday", Key: "Work"},
		{Icon: "document", Label: "Notes from the trip", Hint: "4 days", Key: "Home"},
		{Icon: "document", Label: "Reading list", Hint: "12 books", Key: "Home"},
	}
	// On macOS, rime/spotlight.Window makes a window for it that opens over
	// other apps and is as high as what it shows. go run ./cmd/spotlight is one.
	d, at := th.Spotlight(gtx, &spot, notes)
	if at >= 0 {
		// open notes[at]
	}
	return d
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
		{Icon: "image", Label: "Theme", Sub: []rime.MenuItem{{Label: "Dark"}, {Label: "Light"}}},
	}
	switch th.Palette(gtx, &find, commands) {
	case 1:
		// show the sessions
	case 3:
		// use the theme find.SubPath[0]
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end
