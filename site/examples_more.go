package main

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"

	"github.com/vuon9/rime"
)

//doc:helpers

// row puts widgets side by side, and column under each other.
func row(gtx layout.Context, gap unit.Dp, ws ...layout.Widget) layout.Dimensions {
	return layout.Flex{Alignment: layout.Middle, Gap: gtx.Dp(gap)}.Layout(gtx, rigid(ws)...)
}

func column(gtx layout.Context, gap unit.Dp, ws ...layout.Widget) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical, Gap: gtx.Dp(gap)}.Layout(gtx, rigid(ws)...)
}

func rigid(ws []layout.Widget) []layout.FlexChild {
	kids := make([]layout.FlexChild, len(ws))
	for i, w := range ws {
		kids[i] = layout.Rigid(w)
	}
	return kids
}

//doc:end

//doc:inline
var signed = rime.Field{Label: "Key", Hint: "to check the signature", Inline: true, Mono: true}
var query = rime.Field{Label: "Filter", Inline: true, Mono: true, Colors: queryColors}

func init() { query.Editor.SetText("status = open and owner = nora") }

// queryColors is your highlighter: the length and kind of each token.
func queryColors(text string) []rime.CodeToken {
	var all []rime.CodeToken
	for _, word := range strings.SplitAfter(text, " ") {
		kind := rime.CodeString
		switch strings.TrimSpace(word) {
		case "and", "or", "not":
			kind = rime.CodeKeyword
		case "=", "<", ">":
			kind = rime.CodePlain
		}
		all = append(all, rime.CodeToken{Len: len(word), Kind: kind})
	}
	return all
}

func inline(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return column(gtx, 12,
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &signed) },
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &query) })
}

//doc:end

//doc:text
var passage rime.Selectable // what is selected in a text, which Cmd-C or Ctrl-C copies. For code, set its Colors

func texts(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return column(gtx, 8,
		th.Strong(rime.Title, th.Fg1, "Strong, in the size Title").Layout,
		func(gtx layout.Context) layout.Dimensions {
			l := th.Text(rime.Body, th.Fg1, "Text, in the size Body. It goes on in the next line when there is no more room in this one. The mouse can select it.")
			return th.Selectable(gtx, &passage, l)
		},
		th.Line(rime.Body, th.Fg2, "Line, in the quieter color Fg2. It stays on one line, and what does not fit in that line is cut at the end.").Layout,
		th.Label(rime.Body, th.BrandFg, "Label, in the accent color BrandFg").Layout,
		th.Text(rime.Caption, th.Fg3, "Text, in the size Caption and the quietest color, Fg3").Layout)
}

//doc:end

//doc:text-styles
var reply rime.Selectable // a text with more than one font, such as a chat reply. All of it is selected, copied and found as one

func styles(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	l := th.Text(rime.Body, th.Fg1, "")
	reply.Styles = nil
	add := func(s string, style rime.TextStyle) {
		style.Len = len(s)
		l.Text, reply.Styles = l.Text+s, append(reply.Styles, style)
	}
	add("Two tests failed.", rime.TextStyle{Bold: true})
	add(" Run ", rime.TextStyle{})
	add("go test", rime.TextStyle{Code: true})
	add(" again, and read ", rime.TextStyle{})
	add("all", rime.TextStyle{Italic: true})
	add(" of what it prints. The ", rime.TextStyle{})
	add("old", rime.TextStyle{Strike: true})
	add(" log is in ", rime.TextStyle{})
	add("the last run", rime.TextStyle{Color: th.BrandFg, Underline: true})
	return th.Selectable(gtx, &reply, l)
}

//doc:end

//doc:small
var create, more, open, clone, pin, wrap widget.Clickable
var pinned, wrapped = true, true

func small(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if pin.Clicked(gtx) {
		pinned = !pinned
	}
	if wrap.Clicked(gtx) {
		wrapped = !wrapped
	}
	return row(gtx, 10,
		func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &create, rime.Primary, "add", "New file", false)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &more, rime.Standard, "settings", "Settings", false)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.SmallButton(gtx, &open, rime.Standard, "Open")
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconButton(gtx, &clone, "copy", "Copy", false)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconToggle(gtx, &pin, "pin", "Pin", false, pinned)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.SmallIconOff(gtx, "arrow_undo") // nothing to undo
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.Toggle(gtx, &wrap, "wrap_text", "Wrap lines", wrapped)
		})
}

//doc:end

//doc:views
var files rime.Tabs // with Upright they go from the top down
var file int
var view, filter [3]widget.Clickable
var viewOn, filterOn int

func views(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	tabs := []rime.Tab{{Label: "main.go"}, {Label: "store.go", Dot: true, Close: true}, {Label: "notes.md", Close: true}}
	if i := files.Clicked(gtx, len(tabs)); i >= 0 {
		file = i
	}
	names, filters := []string{"List", "Board", "Timeline"}, []string{"All", "Open", "Done"}
	for i := range names {
		if view[i].Clicked(gtx) {
			viewOn = i
		}
		if filter[i].Clicked(gtx) {
			filterOn = i
		}
	}
	bs := []*widget.Clickable{&view[0], &view[1], &view[2]}
	fs := []*widget.Clickable{&filter[0], &filter[1], &filter[2]}
	return column(gtx, 16,
		func(gtx layout.Context) layout.Dimensions { return th.TabRow(gtx, &files, tabs, file) },
		func(gtx layout.Context) layout.Dimensions { return th.Segmented(gtx, bs, names, names, viewOn) },
		// SegmentedFill is as wide as its place.
		func(gtx layout.Context) layout.Dimensions { return th.SegmentedFill(gtx, bs, names, nil, viewOn) },
		func(gtx layout.Context) layout.Dimensions {
			return th.Chips(gtx, fs, filters, filterOn, make([]bool, len(filters)))
		})
}

//doc:end

//doc:values
var volume = widget.Float{Value: 0.4}
var budget = rime.StepSlider{Value: 60, Max: 200, Step: 5, Marks: []float64{0, 100, 200}}
var price = rime.RangeSlider{Values: []float64{40, 120}, Max: 200, Step: 5}
var less, plus widget.Clickable
var copies = 2

func values(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if less.Clicked(gtx) {
		copies--
	}
	if plus.Clicked(gtx) {
		copies++
	}
	return column(gtx, 18,
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 14,
				func(gtx layout.Context) layout.Dimensions { return th.Slider(gtx, &volume, 240) },
				th.Text(rime.Body, th.Fg2, fmt.Sprintf("%.0f%%", volume.Value*100)).Layout)
		},
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 14,
				func(gtx layout.Context) layout.Dimensions {
					d, _ := th.StepSlider(gtx, &budget, 240) // and whether it changed now
					return d
				},
				th.Text(rime.Body, th.Fg2, fmt.Sprintf("$%g", budget.Value)).Layout)
		},
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 14,
				func(gtx layout.Context) layout.Dimensions {
					d, _ := th.RangeSlider(gtx, &price, 240)
					return d
				},
				th.Text(rime.Body, th.Fg2, fmt.Sprintf("$%g to $%g", price.Values[0], price.Values[1])).Layout)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.Stepper(gtx, &less, &plus, fmt.Sprint(copies), "copies")
		})
}

//doc:end

//doc:colors
var brand = rime.ColorPicker{Title: "Brand", Value: color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 255}}
var note = rime.ColorPicker{Value: color.NRGBA{R: 0x2a, G: 0x9d, B: 0xa8, A: 204}, Mode: rime.ColorRGB,
	Opacity: true, Saves: true, Saved: []color.NRGBA{{R: 0xd1, G: 0x34, B: 0x38, A: 255}, {R: 0xe8, G: 0xc2, B: 0x2c, A: 255}}}

func colors(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	// brand.Value and note.Value are the colors, and note.Saved is for the app to keep.
	return layout.Flex{Gap: gtx.Dp(40)}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.ColorPicker(gtx, &note) }),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, &brand) }))
}

//doc:end

//doc:progress
var download = rime.Progress{Label: "Downloading", Value: "18 of 40 MB", Done: 0.45}
var updates = rime.Progress{Label: "Looking for updates", Unknown: true} // it does not say how far it is

func progress(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return column(gtx, 18,
		func(gtx layout.Context) layout.Dimensions { return th.Progress(gtx, &download) },
		func(gtx layout.Context) layout.Dimensions { return th.Progress(gtx, &updates) },
		func(gtx layout.Context) layout.Dimensions { return th.Meter(gtx, 0.45) }, // the bar alone
		func(gtx layout.Context) layout.Dimensions { return th.Meter(gtx, 0.9) },  // nearly full
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 14,
				func(gtx layout.Context) layout.Dimensions { return th.Ring(gtx, 20, 0.7) },
				func(gtx layout.Context) layout.Dimensions { return th.Spinner(gtx, 20) }, // it is not known how long
				th.Text(rime.Body, th.Fg2, "Copying files").Layout)
		})
}

//doc:end

//doc:badges
var teams = []string{"Design", "Sales", "Support", "Finance", "Legal"}

func badges(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return column(gtx, 14,
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 10,
				func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, "Running", th.BrandBg, th.BrandFg) },
				func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, "Waiting", th.WarnBg, th.Warning) },
				func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, "Failed", th.DangerBg, th.Danger) },
				func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, "12", th.Hover, th.Fg2) })
		},
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 20, th.Status(rime.Success, "Connected"), th.Status(rime.Warning, "Slow"), th.Status(rime.Error, "Signed out"))
		},
		func(gtx layout.Context) layout.Dimensions { // a color for each kind, the same one everywhere
			kinds := make([]layout.Widget, len(teams))
			for i, name := range teams {
				h := th.Hue(i)
				kinds[i] = func(gtx layout.Context) layout.Dimensions { return th.Badge(gtx, name, h.Bg, h.Fg) }
			}
			return row(gtx, 10, kinds...)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.MeterIn(gtx, .4, th.Hue(1).Fill) // that of Sales
		})
}

//doc:end

//doc:titlebar
var share widget.Clickable

func titleBar(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return layout.UniformInset(th.Gap()).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
			// TabRow can take the place of the title.
			return th.TitleBar(gtx, th.PaneTitle("Sessions"),
				layout.Rigid(th.Text(rime.Caption, th.Fg3, "12 today").Layout),
				layout.Rigid(layout.Spacer{Width: rime.SpaceM}.Layout), // some room between two
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.SmallButton(gtx, &share, rime.Standard, "Share")
				}))
		})
	})
}

//doc:end

//doc:side
var places [3]widget.Clickable
var older widget.Clickable
var place int
var folded = true

func side(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	for i := range places {
		if places[i].Clicked(gtx) {
			place = i
		}
	}
	if older.Clicked(gtx) {
		folded = !folded
	}
	th.Arrows(gtx, []*widget.Clickable{&places[0], &places[1], &places[2]}, place, false)
	gtx.Constraints.Max.X = gtx.Dp(220)
	return column(gtx, 0,
		func(gtx layout.Context) layout.Dimensions {
			return th.NavItem(gtx, &places[0], "chat", "Sessions", "12", false, place == 0)
		},
		func(gtx layout.Context) layout.Dimensions { // the red dot says there is news
			return th.NavItem(gtx, &places[1], "pulse", "Activity", "", true, place == 1)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.NavItem(gtx, &places[2], "settings", "Settings", "", false, place == 2)
		},
		func(gtx layout.Context) layout.Dimensions { return th.Section(gtx, &older, "Older", folded) })
}

//doc:end

//doc:cards
var templates [2]widget.Clickable
var chosen int

func cards(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	names, abouts := []string{"Website", "Tool"}, []string{"Pages and a blog", "For the terminal"}
	var picks []layout.FlexChild
	for i := range templates {
		if templates[i].Clicked(gtx) {
			chosen = i
		}
		picks = append(picks, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return th.CardButton(gtx, &templates[i], names[i], i == chosen, func(gtx layout.Context) layout.Dimensions {
				return column(gtx, 4, th.Strong(rime.Body, th.Fg1, names[i]).Layout, th.Text(rime.Caption, th.Fg3, abouts[i]).Layout)
			})
		}))
	}
	return column(gtx, 16,
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return th.Card(gtx, th.Text(rime.Body, th.Fg1, "A Card holds what belongs together.").Layout)
		},
		func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Gap: gtx.Dp(10)}.Layout(gtx, picks...)
		},
		func(gtx layout.Context) layout.Dimensions { return th.Divider(gtx, false) },
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.Y = gtx.Dp(130)
			return th.Empty(gtx, "search", "Nothing found", "Try another word.")
		})
}

//doc:end

//doc:glass
var corners [4]widget.Clickable // one for each of rime.AllCorners
var corner = 2

func glass(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	th.Backdrop(gtx, false) // what is behind the panes, over the whole window
	bs := make([]*widget.Clickable, len(corners))
	for i := range corners {
		bs[i] = &corners[i]
		if bs[i].Clicked(gtx) {
			corner = i
			rime.SetCorners(rime.AllCorners[i])
		}
	}
	return layout.UniformInset(th.Gap()).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Stack{Alignment: layout.SE}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return th.CornerTiles(gtx, bs, corner)
					})
				})
			}),
			layout.Stacked(func(gtx layout.Context) layout.Dimensions {
				return layout.UniformInset(24).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return th.Float(gtx, rime.Clear, layout.UniformInset(14), th.Text(rime.Body, th.Fg1, "Float, over a pane").Layout)
				})
			}))
	})
}

// style is for a new theme, after rime.New.
func style(th *rime.Theme) {
	th.SetRoom(rime.RoomDusk) // other colors behind the glass
	th.SetOpacity(70)         // panes you see more through
}

//doc:end

//doc:tips
var branchName, health widget.Clickable
var healthOpen = true

func tips(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if health.Clicked(gtx) {
		healthOpen = !healthOpen
	}
	return row(gtx, 120,
		func(gtx layout.Context) layout.Dimensions {
			d := th.Button(gtx, &health, rime.Standard, "", "Status")
			if healthOpen {
				defer op.Offset(image.Pt(0, d.Size.Y+gtx.Dp(6))).Push(gtx.Ops).Pop()
				gtx.Constraints.Min = image.Point{}
				th.Popup(gtx, false, func(gtx layout.Context) layout.Dimensions { // true opens it upward
					return layout.UniformInset(10).Layout(gtx, th.Text(rime.Body, th.Fg1, "Everything works").Layout)
				})
			}
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			// Buttons with only an icon show their title by themselves.
			d := branchName.Layout(gtx, th.Line(rime.Body, th.Fg1, "dark-theme").Layout)
			th.TipFor(gtx, &branchName, d, "The branch you are on", false) // for the pointer and for Tab. Tips sets another side
			return d
		})
}

//doc:end

//doc:confirm
var yes, no, onlyLocal, everywhere, keep widget.Clickable

func confirm(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if yes.Clicked(gtx) {
		// remove it
	}
	return column(gtx, 12,
		func(gtx layout.Context) layout.Dimensions {
			return th.Confirm(gtx, "Remove this session?", "Remove", &yes, &no)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.ConfirmChoices(gtx, "Delete the branch?", []string{"Everywhere", "Only here"},
				[]*widget.Clickable{&everywhere, &onlyLocal}, &keep)
		})
}

//doc:end

//doc:dates
var due = rime.DatePicker{Title: "Due date"}
var remind = rime.DatePicker{Title: "Reminder", WithTime: true, Value: time.Date(2027, 3, 12, 14, 0, 0, 0, time.Local)}
var alarm = rime.TimePicker{Hour: 7, Minute: 30, Title: "Alarm"}

func dates(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	// th.FirstDay and th.AmPm, set after rime.New, say how weeks and times look.
	return row(gtx, 12,
		func(gtx layout.Context) layout.Dimensions {
			d, changed := th.DatePicker(gtx, &remind)
			if changed {
				// remind.Value is the day and the time on it
			}
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DatePicker(gtx, &due) // due.Value is zero until a day is picked
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			d, _ := th.TimePicker(gtx, &alarm)
			return d
		})
}

//doc:end

//doc:ranges
var stay = rime.DateRange{Title: "Stay", From: time.Date(2027, 3, 9, 0, 0, 0, 0, time.Local), To: time.Date(2027, 3, 18, 0, 0, 0, 0, time.Local)}
var shift = rime.DateRange{Title: "Shift", WithTime: true, From: time.Date(2027, 3, 12, 22, 0, 0, 0, time.Local), To: time.Date(2027, 3, 13, 6, 0, 0, 0, time.Local)}

func ranges(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return row(gtx, 12,
		func(gtx layout.Context) layout.Dimensions {
			d, changed := th.DateRange(gtx, &stay)
			if changed {
				// stay.From and stay.To are the first and the last day
			}
			return d
		},
		func(gtx layout.Context) layout.Dimensions {
			d, _ := th.DateRange(gtx, &shift)
			return d
		})
}

//doc:end

//doc:bars
var spending = rime.Chart{Title: "Spending by month",
	Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
	Series: []rime.Series{{Values: []float64{820, 640, 910, 1120, 760, 980}}},
	Format: func(v float64) string { return fmt.Sprintf("$%.0f", v) }}

func bars(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return th.BarChart(gtx, &spending)
}

//doc:end

//doc:lines
var visits = rime.Chart{Title: "Visits by day",
	Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
	Series: []rime.Series{
		{Name: "This week", Values: []float64{210, 260, 240, 330, 410, 380, 450}},
		{Name: "Last week", Values: []float64{180, 220, 250, 240, 290, 310, 300}},
	}}

func lines(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return th.LineChart(gtx, &visits)
}

//doc:end

//doc:tree
var folders = rime.Tree{Picked: "site/main.go", Open: map[string]bool{"site": true}, Items: []rime.TreeItem{
	{ID: "pictures", Name: "pictures", Icon: "folder", Folder: true},
	{ID: "site", Name: "site", Icon: "folder", End: "2", Items: []rime.TreeItem{
		{ID: "site/main.go", Name: "main.go", Icon: "document_text"},
		{ID: "site/style.css", Name: "style.css", Icon: "document_text"},
	}},
	{ID: "README.md", Name: "README.md", Icon: "document_text"},
}}

func tree(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	gtx.Constraints.Max.X = gtx.Dp(260)
	d, changed := th.Tree(gtx, &folders)
	if changed {
		// show the file folders.Picked
	}
	return d
}

//doc:end

//doc:form
var email = rime.Field{Label: "Email", CheckAt: rime.CheckOnLeave, Check: func(text string) string {
	if !strings.Contains(text, "@") {
		return "Write an address with an @."
	}
	return ""
}}
var password = rime.Field{Label: "Password", Password: true, Required: true}
var rules = rime.Field{Required: true} // around the checkbox
var agree, enter widget.Clickable
var agreed string

func account(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if agree.Clicked(gtx) {
		agreed = map[string]string{"": "yes"}[agreed]
	}
	form := rime.Form{&email, &password, &rules}
	if sent, _ := form.Sent(gtx, &enter); sent { // nothing is wrong with it
		email.Err = "There is no account for this address." // what your server said
		form.GoToWrong()
	}
	return column(gtx, 16,
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &email) },
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &password) },
		func(gtx layout.Context) layout.Dimensions { // any control can be in a form
			return th.FieldOf(gtx, &rules, agreed, func(gtx layout.Context) layout.Dimensions {
				return th.Checkbox(gtx, &agree, agreed != "", "I agree to the rules")
			})
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &enter, rime.Primary, "", "Sign in")
		})
}

//doc:end

//doc:popover
var sharing = rime.Popover{} // Side, Align, Hover and Preview say where and when it opens. Arrow and Through are options too
var guest = rime.Field{Label: "Who can open it", Hint: "ann@example.com"}
var invite widget.Clickable

func popover(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if invite.Clicked(gtx) {
		sharing.Open = false
	}
	return th.Popover(gtx, &sharing,
		func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &sharing.Button, rime.Standard, "", "Share")
		},
		func(gtx layout.Context) layout.Dimensions { // anything, with menus and pickers too
			return column(gtx, 12,
				func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &guest) },
				func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, &invite, rime.Primary, "", "Invite")
				})
		})
}

//doc:end

//doc:autocomplete
var city = rime.Autocomplete{Field: rime.Field{Label: "Where to", Hint: "Find a city", Icon: "search"},
	Nothing: "No such city", Clear: true, OnClick: true} // with Fuzzy, "hni" finds Hanoi too. Fill, Always and Columns are options too
var towns = []rime.MenuItem{
	{Label: "Asia", Heading: true}, {Label: "Hanoi", Hint: "Vietnam"}, {Label: "Osaka", Hint: "Japan"},
	{Label: "Europe", Heading: true}, {Label: "Hamburg", Hint: "Germany"}, {Label: "Oslo", Hint: "Norway"},
}

func autocomplete(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	// taken is the town that was picked now, or -1. For towns from a server, set
	// Found and Loading, and give what came so far.
	d, taken := th.Autocomplete(gtx, &city, towns)
	if taken >= 0 {
		fmt.Println("off to", towns[taken].Label)
	}
	return d
}

//doc:end

//doc:combobox
var stops = rime.Combobox{Several: true, Picked: []string{"Hanoi", "Oslo"}, // without Several, it picks one
	Autocomplete: rime.Autocomplete{Field: rime.Field{Label: "Stops", Hint: "Find a city"}, Nothing: "No such city"}}

func combobox(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	d, changed := th.Combobox(gtx, &stops, towns)
	if changed {
		fmt.Println("by way of", stops.Picked)
	}
	return d
}

//doc:end

//doc:listbox
var visit = rime.Listbox{Title: "Cities", Several: true, Picked: []string{"Hanoi", "Osaka"}} // with Ticks, a click adds one

func listbox(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	d, changed := th.Listbox(gtx, &visit, towns)
	if changed {
		fmt.Println("off to", visit.Picked)
	}
	return d
}

//doc:end

//doc:toolbar
var tools = rime.Toolbar{Title: "Files"} // one stop for Tab, with the arrow keys in it
var newFile, copyFile widget.Clickable
var order = rime.Menu{Title: "Sort by"}
var search = rime.Search{Title: "Find"} // an icon that opens into a field

func toolbar(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return th.Toolbar(gtx, &tools, // any control can be in it
		func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &newFile, rime.Subtle, "add", "New", false)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &copyFile, rime.Subtle, "copy", "Copy", false)
		},
		nil, // a line
		func(gtx layout.Context) layout.Dimensions {
			d, _ := th.Menu(gtx, &order, "", "Sort", []rime.MenuItem{{Label: "Name", Checked: true}, {Label: "Date"}}, false)
			return d
		},
		func(gtx layout.Context) layout.Dimensions { return th.Search(gtx, &search) })
}

//doc:end

//doc:area
var plan = rime.ScrollArea{Sideways: true, Fade: true} // soft at the ends where there is more

func scrollArea(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return th.ScrollArea(gtx, &plan, func(gtx layout.Context) layout.Dimensions { return year(gtx, th) })
}

//doc:end

// year is a plan too large for its place: 12 months, and a row for each of 8
// people.
func year(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	wide, high := gtx.Dp(110), gtx.Dp(38)
	for person := range 8 {
		for month := range 12 {
			at := op.Offset(image.Pt(month*wide, person*high)).Push(gtx.Ops)
			if (month+person*5)%7 < 3 {
				rime.Fill(gtx, image.Pt(wide-gtx.Dp(6), high-gtx.Dp(8)), rime.RadiusM, th.BrandBg)
			}
			g := gtx
			g.Constraints = layout.Exact(image.Pt(wide, high-gtx.Dp(8)))
			rime.Middle(g, func(gtx layout.Context) layout.Dimensions {
				return layout.Inset{Left: 12}.Layout(gtx, th.Line(rime.Caption, th.Fg2, time.Month(month+1).String()).Layout)
			})
			at.Pop()
		}
	}
	return layout.Dimensions{Size: image.Pt(12*wide, 8*high)}
}

//doc:avatars
var nora = rime.Avatar{Name: "Nora Berg"} // set Picture once it is loaded
var team = []*rime.Avatar{{Name: "Linh Tran"}, {Name: "Sam Okafor"}, {Name: "Mia Lund"}, {Name: "Jon Vik"}, {Name: "Ravi Iyer"}}

func avatars(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return row(gtx, 24,
		func(gtx layout.Context) layout.Dimensions { return th.Avatar(gtx, &nora, 36) },
		func(gtx layout.Context) layout.Dimensions { return th.AvatarStack(gtx, team, 36, 4) })
}

//doc:end

//doc:code-field
var sentCode = rime.CodeField{Group: 3, Field: rime.Field{Label: "The code from your email", Help: "It is good for 10 minutes."}}

func enterCode(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	d, done := th.CodeField(gtx, &sentCode)
	if done { // all of it is there, typed or pasted
		fmt.Println("signing in with", sentCode.Text())
	}
	return d
}

//doc:end

//doc:sidecolumn
var runColumn = rime.SideColumn{Title: "Runs", Page: 300} // with less room than 300 for the page, it folds behind a button
var runRows [3]widget.Clickable
var openRun int

func sideColumn(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	names := []string{"Fix the sign-in test", "Write release notes", "Check the links"}
	for i := range runRows {
		if runRows[i].Clicked(gtx) {
			openRun, runColumn.Open = i, false
		}
	}
	return th.SideColumn(gtx, &runColumn, func(gtx layout.Context) layout.Dimensions {
		return layout.UniformInset(rime.SpaceM).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			var kids []layout.FlexChild
			for i, name := range names {
				kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return th.NavItem(gtx, &runRows[i], "chat", name, "", false, i == openRun)
				}))
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
		})
	}, func(gtx layout.Context) layout.Dimensions {
		return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
			return th.TitleBar(gtx, th.PaneTitle(names[openRun])) // the first one has the button of the column
		})
	})
}

//doc:end

//doc:drawer
var details = rime.Drawer{Title: "Details", Beside: true, Size: 260, Open: true} // without Beside it lies over the window, like a dialog. Stops are sizes it snaps to

func detailsPanel(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	details.Room().Layout(gtx, func(gtx layout.Context) layout.Dimensions { return runList(gtx, th) })
	th.Drawer(gtx, &details, th.Text(rime.Body, th.Fg2, "It took 1 min 35 s and changed 4 files.").Layout)
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end

var runNames [3]widget.Clickable

func runList(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	return layout.UniformInset(th.Gap()).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = gtx.Constraints.Max
			return layout.UniformInset(12).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				var kids []layout.FlexChild
				for i, name := range []string{"Fix the sign-in test", "Write release notes", "Check the links"} {
					kids = append(kids, layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return th.NavItem(gtx, &runNames[i], "chat", name, "", false, i == 0)
					}))
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
			})
		})
	})
}

//doc:menubar
var appBar = rime.Menubar{F10: true} // F10 goes to it. With Upright it goes from the top down
var appMenu = []rime.MenubarMenu{
	{Label: "File", Items: []rime.MenuItem{{Label: "New file", Key: "Cmd-N"}, {Label: "Open...", Key: "Cmd-O"}}},
	{Label: "Edit", Items: []rime.MenuItem{{Label: "Copy", Key: "Cmd-C"}, {Label: "Paste", Key: "Cmd-V"}}},
	{Label: "View", Items: []rime.MenuItem{{Label: "Side column", Checked: true}}},
}

func appMenus(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	d, menu, item := th.Menubar(gtx, &appBar, appMenu)
	if menu >= 0 {
		fmt.Println("picked", appMenu[menu].Items[item].Label)
	}
	return d
}

//doc:end

//doc:navigation
var siteBar rime.Toolbar                           // it is made of other parts: a toolbar with a popover for each group
var guides = rime.Popover{Hover: true, Width: 300} // from one that is open, the pointer goes on to the next
var overview, firstWindow, lookOfIt widget.Clickable

func navigation(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if firstWindow.Clicked(gtx) {
		guides.Open = false // and show that page
	}
	return th.Toolbar(gtx, &siteBar,
		func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &overview, rime.Subtle, "", "Overview")
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.Popover(gtx, &guides, func(gtx layout.Context) layout.Dimensions {
				return th.Button(gtx, &guides.Button, rime.Subtle, "chevron_down", "Learn")
			}, func(gtx layout.Context) layout.Dimensions {
				return column(gtx, 0,
					func(gtx layout.Context) layout.Dimensions {
						return th.ListItem(gtx, rime.Item{Icon: "notebook", Name: "First window", About: "What every app starts with", Click: &firstWindow}, true)
					},
					func(gtx layout.Context) layout.Dimensions {
						return th.ListItem(gtx, rime.Item{Icon: "settings", Name: "Colors and glass", About: "Make it look like your app", Click: &lookOfIt}, false)
					})
			})
		})
}

//doc:end

//doc:read-only
var owner = rime.Field{Label: "Owner"}
var mails widget.Clickable
var level = rime.StepSlider{Value: 40}

func onlyRead(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if owner.Text() == "" {
		owner.Editor.SetText("nora@example.com") // it can be selected and copied
	}
	return th.ReadOnly(gtx, func(gtx layout.Context) layout.Dimensions { // one control or a whole form
		return column(gtx, 12,
			func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &owner) },
			func(gtx layout.Context) layout.Dimensions {
				return th.Checkbox(gtx, &mails, true, "Email me when it is done")
			},
			func(gtx layout.Context) layout.Dimensions {
				d, _ := th.StepSlider(gtx, &level, 200)
				return d
			})
	})
}

//doc:end

//doc:number
var seats = rime.NumberField{Field: rime.Field{Label: "Seats", Note: "people"}, Value: 12, Min: 1, Max: 500}
var spend = rime.NumberField{Field: rime.Field{Label: "Budget", Before: "$"}, Value: 12500, Step: 500, Commas: true, Round: true}
var weight = rime.NumberField{Field: rime.Field{Label: "Weight", Note: "kg"}, Value: 4.5, Step: .5, Digits: 1, Wheel: true}

func numbers(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	var kids []layout.FlexChild
	for _, n := range []*rime.NumberField{&seats, &spend, &weight} {
		kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			d, changed := th.NumberField(gtx, n)
			if changed {
				// save n.Value
			}
			return d
		}))
	}
	return layout.Flex{Gap: gtx.Dp(rime.SpaceL)}.Layout(gtx, kids...)
}

//doc:end

//doc:select
var countryField = rime.Field{Label: "Country", Required: true}
var daysField = rime.Field{Label: "Send it on", Help: "One or more days"}
var countryMenu = rime.Menu{Field: true, Hint: "Pick a country"}
var daysMenu = rime.Menu{Field: true, Hint: "No day"}
var countries = []string{"Denmark", "Norway", "Vietnam"}
var weekdays = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}
var country string
var dayOn = map[string]bool{"Monday": true, "Wednesday": true, "Friday": true}

func selects(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	one := make([]rime.MenuItem, len(countries))
	for i, name := range countries {
		one[i] = rime.MenuItem{Label: name, Checked: name == country}
	}
	several := make([]rime.MenuItem, len(weekdays))
	for i, name := range weekdays {
		several[i] = rime.MenuItem{Label: name, Checked: dayOn[name], Stay: true} // a pick leaves it open
	}
	return layout.Flex{Gap: gtx.Dp(rime.SpaceXL)}.Layout(gtx,
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			// FieldOf gives it a label, a line of help, and a check in a Form.
			return th.FieldOf(gtx, &countryField, country, func(gtx layout.Context) layout.Dimensions {
				d, picked := th.Menu(gtx, &countryMenu, "", country, one, false)
				if picked >= 0 {
					country = countries[picked]
				}
				return d
			})
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return th.FieldOf(gtx, &daysField, "", func(gtx layout.Context) layout.Dimensions {
				d, picked := th.Menu(gtx, &daysMenu, "", "", several, false) // with no label it says what is picked
				if picked >= 0 {
					dayOn[weekdays[picked]] = !dayOn[weekdays[picked]]
				}
				return d
			})
		}))
}

//doc:end

//doc:submenu
var fileMenu rime.Menu
var folderNames = []string{"Work", "Personal", "Archive"}

func subMenus(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	items := []rime.MenuItem{
		{Icon: "rename", Label: "Rename", Key: "F2"},
		{Icon: "folder", Label: "Move to", Sub: []rime.MenuItem{{Label: folderNames[0]}, {Label: folderNames[1]}, {Label: folderNames[2]}}},
		{Icon: "archive", Label: "Archive", Hint: "Stop the agent first", Off: true},
		{Icon: "delete", Label: "Delete", Danger: true, Line: true}, // Line is a line over it
	}
	d, picked := th.Menu(gtx, &fileMenu, "", "main.go", items, false)
	switch picked {
	case 1:
		// move it to folderNames[fileMenu.SubPicked]
	case 3:
		// delete it
	}
	return d
}

//doc:end

//doc:preview
var project = rime.Popover{Preview: true, Arrow: true, Width: 280}

func preview(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if project.Button.Clicked(gtx) {
		// open the project
	}
	return th.Popover(gtx, &project,
		func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &project.Button, rime.Standard, "", "webshop")
		},
		func(gtx layout.Context) layout.Dimensions {
			return column(gtx, rime.SpaceS,
				th.Strong(rime.Body, th.Fg1, "webshop").Layout,
				th.Text(rime.Caption, th.Fg2, "The shop and its checkout, in Go").Layout,
				th.Status(rime.Success, "All checks pass"))
		})
}

//doc:end

//doc:upright
var strip = rime.Toolbar{Title: "Tools", Upright: true}
var stripButtons [3]widget.Clickable
var openFiles = rime.Tabs{Upright: true}
var openFile int
var layouts [3]widget.Clickable
var layoutOn int
var loud = rime.StepSlider{Value: 35, Upright: true, Marks: []float64{0, 50, 100}}

func upright(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	tabs := []rime.Tab{{Label: "main.go"}, {Label: "store.go", Dot: true}, {Label: "notes.md"}}
	if i := openFiles.Clicked(gtx, len(tabs)); i >= 0 {
		openFile = i
	}
	names := []string{"List", "Board", "Timeline"}
	for i := range layouts {
		if layouts[i].Clicked(gtx) {
			layoutOn = i
		}
	}
	tool := func(i int, icon, label string) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return th.IconButton(gtx, &stripButtons[i], rime.Subtle, icon, label, false)
		}
	}
	return row(gtx, 44,
		func(gtx layout.Context) layout.Dimensions {
			return th.Toolbar(gtx, &strip, tool(0, "rename", "Rename"), tool(1, "pin", "Pin"), nil, tool(2, "settings", "Settings"))
		},
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Max.X = gtx.Dp(160)
			return th.TabRow(gtx, &openFiles, tabs, openFile)
		},
		func(gtx layout.Context) layout.Dimensions {
			return th.SegmentedUpright(gtx, []*widget.Clickable{&layouts[0], &layouts[1], &layouts[2]}, names, nil, layoutOn)
		},
		func(gtx layout.Context) layout.Dimensions {
			d, _ := th.StepSlider(gtx, &loud, 120)
			return d
		})
}

//doc:end

//doc:disabled
var locked, lockedBox widget.Clickable
var lockedName = rime.Field{Label: "Address", Hint: "https://example.com", Help: "It comes from your team's settings."}

func disabled(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	gtx = gtx.Disabled() // for one control, or for all that comes after it
	return column(gtx, rime.SpaceL,
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &lockedName) },
		func(gtx layout.Context) layout.Dimensions {
			return row(gtx, rime.SpaceXL,
				func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, &locked, rime.Primary, "", "Save")
				},
				func(gtx layout.Context) layout.Dimensions {
					return th.Checkbox(gtx, &lockedBox, true, "Keep a copy")
				})
		})
}

//doc:end

//doc:note
var copyLink widget.Clickable
var copied rime.Note

func noted(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if copyLink.Clicked(gtx) {
		copied.Say("Copied")
	}
	d := th.Button(gtx, &copyLink, rime.Standard, "copy", "Copy the link")
	th.NoteFor(gtx, &copied, &copyLink, d)
	return d
}

//doc:end

//doc:stacked
var release = rime.Drawer{Title: "Version 2", Open: true}
var writer = rime.Drawer{Title: "Who wrote it", Size: 280, Open: true}

func stacked(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	th.Behind(gtx, func(gtx layout.Context) layout.Dimensions { return runList(gtx, th) })
	th.Drawer(gtx, &release, th.Text(rime.Body, th.Fg2, "What is new in it").Layout)
	th.Drawer(gtx, &writer, th.Text(rime.Body, th.Fg2, "Nora Berg, on Monday").Layout) // the one on top comes last
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end

// newTheme is called at the start, and again when a setting changes.
//
//doc:look
func newTheme(dark bool, shaper *text.Shaper) *rime.Theme {
	green := color.NRGBA{R: 0x18, G: 0x7a, B: 0x49, A: 0xff}
	th := rime.New(dark, shaper, rime.NewAccent(green, dark))
	th.SetRoom(rime.RoomDusk) // the colors behind the glass
	th.SetOpacity(70)         // how solid the panes are, from 20 to 100
	th.AmPm = true            // 2:30 PM, not 14:30
	th.FirstDay = time.Sunday // of a week in a calendar
	th.Glide = true           // a card goes from one button to the next

	// These are for all windows of the app. It starts with these two, which fit most apps.
	rime.SetSize("roomy")      // or "compact", "dense"
	rime.SetCorners("rounded") // or "square", "subtle", "round"
	rime.SetSmoothScroll(true)
	return th
}

//doc:end

//doc:size-switch
var sizeButtons [3]widget.Clickable // one for each of rime.AllSizes
var sizeOn int

func sizeSwitch(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	bs := make([]*widget.Clickable, len(sizeButtons))
	for i := range sizeButtons {
		bs[i] = &sizeButtons[i]
		if bs[i].Clicked(gtx) {
			sizeOn = i
			rime.SetSize(rime.AllSizes[i])
			gtx.Execute(op.InvalidateCmd{}) // all of the next frame has the new size
		}
	}
	return th.Segmented(gtx, bs, rime.SizeNames, nil, sizeOn)
}

//doc:end

// sizesSide draws the same controls in each size, for the page about them.
func sizesSide(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	defer rime.SetSize("")
	var kids []layout.FlexChild
	for i := range rime.AllSizes {
		kids = append(kids, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			rime.SetSize(rime.AllSizes[i])
			return oneSize(gtx, th, i)
		}))
	}
	return layout.Flex{Gap: gtx.Dp(28)}.Layout(gtx, kids...)
}

var sizeRows [3][4]widget.Clickable
var sizeFields [3]rime.Field

func oneSize(gtx layout.Context, th *rime.Theme, i int) layout.Dimensions {
	f, c := &sizeFields[i], &sizeRows[i]
	f.Label, f.Hint = "Name", "webshop"
	return column(gtx, rime.SpaceM,
		th.Strong(rime.Subtitle, th.Fg1, rime.SizeNames[i]).Layout,
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, f) },
		func(gtx layout.Context) layout.Dimensions {
			return column(gtx, 0,
				func(gtx layout.Context) layout.Dimensions {
					return th.NavItem(gtx, &c[0], "chat", "Sessions", "12", false, true)
				},
				func(gtx layout.Context) layout.Dimensions {
					return th.NavItem(gtx, &c[1], "pulse", "Activity", "", false, false)
				},
				func(gtx layout.Context) layout.Dimensions {
					return th.NavItem(gtx, &c[2], "settings", "Settings", "", false, false)
				})
		},
		func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min = image.Point{}
			return th.Button(gtx, &c[3], rime.Primary, "", "Save")
		})
}

//doc:find-text
var finder = rime.Find{Open: true} // Cmd-F or Ctrl-F opens it. The app can too
var paragraphs = []string{
	"A pane is glass: what is behind it shows through, blurred. The glass is neutral, and the accent is only for the main button and for what is on.",
	"How solid the glass is, is a setting of the theme. Text on it stays easy to read, in dark and in light.",
}
var reads [2]rime.Selectable // it finds in every Selectable, Code, dialog and alert. For rows out of view, see Texts of a Scroll

func findText(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	d := layout.UniformInset(th.Gap()).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.Glass(gtx, func(gtx layout.Context) layout.Dimensions {
			return column(gtx, 56,
				func(gtx layout.Context) layout.Dimensions { return th.TitleBar(gtx, th.PaneTitle("Guide")) },
				func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Left: rime.SpaceXL, Right: rime.SpaceXL}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						return column(gtx, rime.SpaceM,
							func(gtx layout.Context) layout.Dimensions {
								return th.Selectable(gtx, &reads[0], th.Text(rime.Body, th.Fg1, paragraphs[0]))
							},
							func(gtx layout.Context) layout.Dimensions {
								return th.Selectable(gtx, &reads[1], th.Text(rime.Body, th.Fg1, paragraphs[1]))
							})
					})
				})
		})
	})
	th.Find(gtx, &finder) // after what is in the window, and before its dialogs
	return d
}

//doc:end

//doc:enter
var reader = rime.Field{Label: "Email", Hint: "nora@example.com", Required: true}
var subscribe widget.Clickable

func newsletter(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if sent, _ := (rime.Form{&reader}).Sent(gtx, &subscribe); sent { // Enter in the field, or a click on Subscribe
		// keep it: reader.Text() is what was typed
	}
	return column(gtx, 16,
		func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &reader) },
		func(gtx layout.Context) layout.Dimensions {
			return th.Button(gtx, &subscribe, rime.Primary, "add", "Subscribe")
		})
}

//doc:end

//doc:dialog-form
var person, role, starts rime.Field
var hours rime.NumberField
var roleMenu = rime.Menu{Field: true, Hint: "Pick a role"}
var roles, picked = []string{"Designer", "Developer", "Writer"}, ""
var firstDay rime.DatePicker
var inviting rime.Dialog

// openInvite opens it with nothing filled in, for example when a button is clicked.
func openInvite() {
	person = rime.Field{Label: "Name", Hint: "Nora Lind", Required: true}
	role, picked = rime.Field{Label: "Role", Required: true}, ""
	starts, firstDay = rime.Field{Label: "First day"}, rime.DatePicker{Value: time.Now()}
	hours = rime.NumberField{Field: rime.Field{Label: "Hours a week", Hint: "40", Required: true}, Empty: true, Min: 1, Max: 60, Digits: -1}
	inviting = rime.Dialog{Title: "Invite to the team", Action: "Invite", Focus: &person.Editor,
		Form: rime.Form{&person, &role, &starts, &hours.Field}}
	inviting.Show()
}

func dialogForm(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	if th.Dialog(gtx, &inviting, func(gtx layout.Context) layout.Dimensions {
		return column(gtx, 16,
			func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &person) },
			func(gtx layout.Context) layout.Dimensions {
				// The second value of FieldOf is what is picked, for Required and Check.
				return th.FieldOf(gtx, &role, picked, func(gtx layout.Context) layout.Dimensions {
					items := make([]rime.MenuItem, len(roles))
					for i, r := range roles {
						items[i] = rime.MenuItem{Label: r, Checked: r == picked}
					}
					d, i := th.Menu(gtx, &roleMenu, "", picked, items, false) // it says picked, or Hint
					if i >= 0 {
						picked = roles[i]
					}
					return d
				})
			},
			func(gtx layout.Context) layout.Dimensions {
				return th.FieldOf(gtx, &starts, "", func(gtx layout.Context) layout.Dimensions {
					d, _ := th.DatePicker(gtx, &firstDay)
					return d
				})
			},
			func(gtx layout.Context) layout.Dimensions { d, _ := th.NumberField(gtx, &hours); return d })
	}) == rime.Agreed {
		// Nothing is wrong: keep person.Text(), picked, firstDay.Value and hours.Value.
		gtx.Execute(op.InvalidateCmd{}) // what is under the dialog was drawn before this
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

//doc:end

//doc:countdown
var expires = time.Now().Add(4 * time.Minute) // when a sign-in code stops working

func countdown(gtx layout.Context, th *rime.Theme) layout.Dimensions {
	const whole = 5 * time.Minute
	left := max(expires.Sub(gtx.Now), 0)
	if left > 0 {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(left%time.Second + time.Millisecond)}) // when the next second begins
	}
	s := int(left.Seconds())
	gtx.Constraints.Min.X = gtx.Constraints.Max.X // Center needs all of the width to find its middle
	return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return th.RingOf(gtx, 160, 10, float32(left)/float32(whole), th.BrandFg, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
				layout.Rigid(th.Strong(32, th.Fg1, fmt.Sprintf("%02d:%02d", s/60, s%60)).Layout),
				layout.Rigid(th.Text(rime.Caption, th.Fg3, "for this code").Layout))
		})
	})
}

//doc:end
