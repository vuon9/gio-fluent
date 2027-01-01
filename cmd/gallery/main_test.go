package main

import (
	"cmp"
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/vuon9/rime"
)

type screen struct {
	g    *gallery
	r    input.Router
	now  time.Time
	high int // of the window
	wide int
}

func newScreen(page string) *screen {
	s := &screen{g: newGallery(), now: time.Unix(1000, 0), high: 3200, wide: 1180}
	s.g.open(page)
	s.frame()
	return s
}

// frame lays the window out after a second more.
func (s *screen) frame() {
	s.now = s.now.Add(time.Second)
	ops := new(op.Ops)
	s.g.layout(layout.Context{Ops: ops, Now: s.now, Source: s.r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(s.wide, s.high))})
	s.r.Frame(ops)
}

// click presses the control that says label, in its middle, or that text.
func (s *screen) click(t *testing.T, label string) {
	t.Helper()
	b, ok := s.find(label)
	if !ok {
		t.Fatalf("nothing says %q", label)
	}
	s.press(f32.Pt(float32(b.Min.X+b.Max.X)/2, float32(b.Min.Y+b.Max.Y)/2))
}

func (s *screen) press(at f32.Point) {
	for _, k := range []pointer.Kind{pointer.Move, pointer.Press, pointer.Release} {
		s.r.Queue(pointer.Event{Kind: k, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: at})
	}
	s.frame()
	s.frame()
}

// find is the place of the topmost control that says label, or of the start
// of that text when it is on none.
func (s *screen) find(label string) (at image.Rectangle, found bool) {
	named := false // by its own label, not by the text on it
	var walk func(n input.SemanticNode, on image.Rectangle)
	walk = func(n input.SemanticNode, on image.Rectangle) {
		own := n.Desc.Gestures&input.ClickGesture != 0
		if own {
			on = n.Desc.Bounds
		}
		if n.Desc.Label == label && (own || !named) {
			at, found, named = on, true, own
			if on.Empty() {
				at = image.Rectangle{Min: n.Desc.Bounds.Min, Max: n.Desc.Bounds.Min.Add(image.Pt(10, 10))}
			}
		}
		for _, k := range n.Children {
			walk(k, on)
		}
	}
	walk(s.r.AppendSemantics(nil)[0], image.Rectangle{})
	return at, found
}

func (s *screen) typed(text string) {
	s.r.Queue(key.EditEvent{Range: s.r.EditorState().Selection.Range, Text: text})
	s.frame()
	s.frame()
}

// Every page draws, in both themes.
func TestPages(t *testing.T) {
	for _, p := range newGallery().pages() {
		t.Run(p.name, func(t *testing.T) {
			s := newScreen(p.name)
			s.click(t, "Light")
			if s.g.th.Dark {
				t.Fatal("still dark")
			}
		})
	}
}

// In the narrowest window every control of a row has all of its room, in lines
// under each other when it takes more than one.
func TestNarrowRows(t *testing.T) {
	for _, tt := range []struct{ page, label string }{
		{"Choices", "Signs"},
		{"Choices", "Large"},
		{"Choices", "Underline"},
		{"Tabs", "server.go"},
		{"Colors", "HSB"},
		{"Menus", "Opens at the left"},
		{"Menus", "Monday, Tuesday, Wednesday, Friday"},
		{"Popovers", "Right"},
		{"Cards", "Round"},
		{"Feedback", "One line"},
	} {
		t.Run(tt.page+" "+tt.label, func(t *testing.T) {
			s := newScreen(tt.page)
			want, _ := s.find(tt.label)
			s.wide = 420
			s.frame()
			got, ok := s.find(tt.label)
			if !ok || want.Empty() || got.Size() != want.Size() || got.Max.X > s.wide {
				t.Errorf("it is at %v, and has the size %v in a wide window", got, want.Size())
			}
		})
	}
}

// A box over a group follows the boxes in it, and sets them all.
func TestCheckAll(t *testing.T) {
	labels := []string{"Tell me about", "Builds", "Reviews", "Asked of me", "Answers to mine"}
	s := newScreen("Choices")
	on := func() string {
		var out []string
		for _, n := range s.r.AppendSemantics(nil) {
			if !n.Desc.Selected {
				continue
			}
			for _, k := range n.Children {
				if slices.Contains(labels, k.Desc.Label) {
					out = append(out, k.Desc.Label)
				}
			}
		}
		return strings.Join(out, ", ")
	}
	for _, tt := range []struct{ click, want string }{
		{"", "Builds, Asked of me"},
		{"Tell me about", "Tell me about, Builds, Reviews, Asked of me, Answers to mine"},
		{"Asked of me", "Builds, Answers to mine"},
		{"Reviews", "Tell me about, Builds, Reviews, Asked of me, Answers to mine"},
		{"Reviews", "Builds"},
		{"Tell me about", "Tell me about, Builds, Reviews, Asked of me, Answers to mine"},
		{"Tell me about", ""},
	} {
		if tt.click != "" {
			s.click(t, tt.click)
		}
		if got := on(); got != tt.want {
			t.Fatalf("after a click on %q these are on: %q, want %q", tt.click, got, tt.want)
		}
	}
}

// A message gets a reply that stops at a question, and a yes goes on.
func TestAgentChat(t *testing.T) {
	s := newScreen("Agent chat")
	s.click(t, "New session")
	s.click(t, "Ask anything")
	s.typed("Add a logout button")
	s.click(t, "Send")
	chat := s.g.agent.all[0]
	if len(chat.turns) == 0 || chat.turns[0].text != "Add a logout button" || s.g.agent.box.Editor.Text() != "" {
		t.Fatalf("sent %d messages, the box holds %q", len(chat.turns), s.g.agent.box.Editor.Text())
	}
	for range 8 {
		s.frame()
	}
	s.click(t, "Run it")
	for range 5 {
		s.frame()
	}
	if last := chat.last(); last.kind != says || !strings.Contains(last.text, "pass") {
		t.Fatalf("after a yes: %q", last.text)
	}
}

// The form says what is wrong until it is right, then makes the project.
func TestForm(t *testing.T) {
	s := newScreen("Form")
	before := len(s.g.agent.all)
	s.click(t, "Create project")
	if _, ok := s.find("This is needed."); !ok || len(s.g.agent.all) != before {
		t.Fatal("an empty form went through")
	}
	s.click(t, "webshop") // the hint in the name field
	s.typed("webshop")
	b, _ := s.find("https://")
	s.press(f32.Pt(float32(b.Min.X)+20, float32(b.Min.Y)+4)) // the icon at its start is the field too
	s.typed("https://example.com/webshop")
	s.click(t, "Create project")
	if _, ok := s.find("This is needed."); !ok || len(s.g.agent.all) != before {
		t.Fatal("it went through with no radio button picked")
	}
	s.click(t, "My team")
	s.click(t, "Create project")
	if len(s.g.agent.all) != before+1 {
		t.Fatal("a good form did not go through:", s.g.form.name.Err, s.g.form.repo.Err)
	}
	s.click(t, "Open its first session")
	if _, ok := s.find("Start on webshop"); !ok {
		t.Fatal("the toast did not open the session")
	}
}

// Rows are found, picked, deleted after a yes and brought back.
func TestRuns(t *testing.T) {
	s := newScreen("Table")
	r := &s.g.runs
	all := len(r.all)
	s.click(t, "Cost")
	if rows := r.shown(); rows[0].task != "Explain the cache" {
		t.Fatal("the cheapest run is", rows[0].task)
	}
	s.click(t, "Search tasks")
	s.typed("images")
	if rows := r.shown(); len(rows) != 2 {
		t.Fatal(rows)
	}
	s.click(t, "Remove unused images")
	row, _ := s.find("Move the images to storage")
	s.click(t, "Delete 1")
	s.press(f32.Pt(float32(row.Min.X+5), float32(row.Min.Y+5))) // beside a dangerous dialog: does nothing
	if !s.g.dialog.Open || r.picks != 1 || len(r.all) != all {
		t.Fatal("a click beside the dialog did something", r.picks)
	}
	s.click(t, "Cancel")
	if s.g.dialog.Open || len(r.all) != all {
		t.Fatal("Cancel did more than close it")
	}
	s.click(t, "Delete 1")
	s.click(t, "Delete 1 run")
	if len(r.all) != all-1 {
		t.Fatal("not deleted")
	}
	s.click(t, "Undo")
	if len(r.all) != all {
		t.Fatal("not brought back")
	}
	s.click(t, "All rows")
	if r.picks != 2 || r.table.Picked != 2 {
		t.Fatal("all of the 2 rows found are not picked, but", r.picks)
	}
	r.search.Editor.SetText("")
	s.frame()
	if r.table.Picked != 2 || len(r.shown()) != all {
		t.Fatal("the picks were lost when all rows showed again")
	}
	s.click(t, "All rows")
	if r.picks != all {
		t.Fatal("all rows are not picked, but", r.picks)
	}
	s.click(t, "All rows")
	if r.picks != 0 {
		t.Fatal("still picked:", r.picks)
	}
}

// Each column sorts both ways, and rows that are the same go from the newest
// to the oldest.
func TestRunsSorted(t *testing.T) {
	r := newRuns()
	r.all = r.all[:5000]
	for col, by := range []func(a, b *job) int{
		func(a, b *job) int { return cmp.Compare(a.task, b.task) },
		func(a, b *job) int { return cmp.Compare(a.status, b.status) },
		func(a, b *job) int { return cmp.Compare(b.id, a.id) },
		func(a, b *job) int { return cmp.Compare(a.secs, b.secs) },
		func(a, b *job) int { return cmp.Compare(a.cents, b.cents) },
	} {
		for _, desc := range []bool{false, true} {
			r.table.SortBy, r.table.Desc = col, desc
			rows := r.shown()
			if len(rows) != len(r.all) || !slices.IsSortedFunc(rows, func(a, b *job) int {
				c := by(a, b)
				if desc {
					c = -c
				}
				return cmp.Or(c, a.id-b.id)
			}) {
				t.Errorf("%d rows by %s, desc %v, are not in order", len(rows), columns[col].Title, desc)
			}
		}
	}
}

// Frames are counted while the rows scroll, and for half a second after.
func TestPace(t *testing.T) {
	var p pace
	r, ops := new(input.Router), new(op.Ops)
	frame := func(at, row int) bool {
		ops.Reset()
		p.frame(layout.Context{Ops: ops, Source: r.Source(), Now: time.Unix(1000, 0).Add(time.Duration(at) * 10 * time.Millisecond)}, row, 2*time.Millisecond)
		r.Frame(ops)
		_, more := r.WakeupTime()
		return more
	}
	for i := range 100 {
		if !frame(i, i) {
			t.Fatal("no next frame while the rows scroll")
		}
	}
	if p.fps != 100 || p.layout != 2*time.Millisecond {
		t.Fatal(p.fps, "frames a second, each in", p.layout)
	}
	for i := range 100 {
		if more := frame(100+i, 99); more != (i < 49) {
			t.Fatalf("%d frames after the last row moved, another one: %v", i+1, more)
		}
	}
}

// Esc closes the dialog, and Enter does not delete.
func TestDialogKeys(t *testing.T) {
	s := newScreen("Table")
	s.click(t, "Check the links")
	for _, name := range []key.Name{key.NameReturn, key.NameEscape} {
		s.click(t, "Delete 1")
		s.r.Queue(key.Event{Name: name, State: key.Press})
		s.frame()
		if open := name == key.NameReturn; s.g.dialog.Open != open || len(s.g.runs.all) != manyRuns {
			t.Fatalf("%s: open %v, %d runs", name, s.g.dialog.Open, len(s.g.runs.all))
		}
		s.g.dialog.Open = false
		s.frame()
	}
}

// The settings change the gallery.
func TestSettings(t *testing.T) {
	s := newScreen("Settings")
	s.click(t, "Blue")
	s.click(t, "Rose")
	if s.g.th.Brand != hues[3].c {
		t.Fatal(s.g.th.Brand)
	}
}

// A color scheme colors the whole gallery, in dark and light, until its own
// colors are back. A background picked after it stays, with the scheme's accent.
func TestSchemes(t *testing.T) {
	s := newScreen("Color schemes")
	own := s.g.th.Brand
	for _, tt := range []struct {
		click string
		want  color.NRGBA
	}{
		{"Nord", rime.SchemeNord.Night.Accent},
		{"Light", rime.SchemeNord.Day.Accent},
		{"Hoi An", rime.SchemeHoiAn.Day.Accent},
		{"Back to rime's own", own},
	} {
		s.click(t, tt.click)
		if s.g.th.Brand != tt.want {
			t.Fatalf("after %s the accent is %s, want %s", tt.click, rime.Hex(s.g.th.Brand), rime.Hex(tt.want))
		}
	}
	s.click(t, "Dreamy")
	s.g.open("Settings")
	s.frame()
	s.click(t, "From the scheme") // the lower of the two, which is the background
	s.click(t, "Dusk")
	if s.g.th.Room != rime.RoomDusk || s.g.th.Brand != rime.SchemeDreamy.Day.Accent {
		t.Fatalf("Dusk behind Dreamy: %+v", s.g.look)
	}
}

// A color scheme picked in the settings is that of the row under it too.
func TestSchemeInSettings(t *testing.T) {
	s := newScreen("Settings")
	s.click(t, "rime") // the lower of the two, which is the code colors
	s.click(t, "Dracula")
	s.click(t, "rime")
	s.click(t, "Kyoto")
	if s.g.th.Brand != rime.SchemeKyoto.Night.Accent {
		t.Fatalf("the accent is %s", rime.Hex(s.g.th.Brand))
	}
}

// Code colors change all code of the gallery, and stay with another color scheme.
func TestCodeThemes(t *testing.T) {
	s := newScreen("Code colors")
	own := s.g.th.CodeColors
	s.click(t, "Dracula")
	if want := rime.CodeThemeDracula.Night[rime.CodeString]; s.g.th.CodeColors[rime.CodeString] != want {
		t.Fatalf("a string is %s, want %s", rime.Hex(s.g.th.CodeColors[rime.CodeString]), rime.Hex(want))
	}
	s.g.open("Color schemes")
	s.frame()
	s.click(t, "Kyoto")
	if s.g.th.Brand != rime.SchemeKyoto.Night.Accent || s.g.th.CodeColors[rime.CodeString] != rime.CodeThemeDracula.Night[rime.CodeString] {
		t.Fatalf("Dracula in Kyoto: %+v", s.g.look)
	}
	s.g.open("Code colors")
	s.frame()
	s.click(t, "rime")
	if s.g.th.CodeColors != own {
		t.Fatal("rime's own colors are not back")
	}
}

// The scene of a color scheme turns into a close-up of a window under the
// pointer, and with the keys on it.
func TestSchemeCloseUp(t *testing.T) {
	s := newScreen("Color schemes")
	closeUp := func() bool { _, ok := s.find("Hello"); return ok }
	settle := func() {
		for range 60 {
			s.frame()
		}
	}
	b, _ := s.find("Kyoto")
	for _, tt := range []struct {
		name string
		do   func()
		want bool
	}{
		{"at first", func() {}, false},
		{"pointer on it", func() {
			s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(float32(b.Min.X+20), float32(b.Min.Y+20))})
		}, true},
		{"pointer off it", func() { s.r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(1, 1)}) }, false},
		{"keys on it", func() { s.r.Source().Execute(key.FocusCmd{Tag: s.g.btn("scheme Kyoto")}) }, true},
	} {
		tt.do()
		settle()
		if closeUp() != tt.want {
			t.Fatalf("%s: a close-up is %v, want %v", tt.name, closeUp(), tt.want)
		}
	}
}

// Picking a tab moves no other tab.
func TestTabsStay(t *testing.T) {
	s := newScreen("Tabs")
	places := func() (out []image.Rectangle) {
		for _, l := range []string{"Files", "Changes", "server.go"} {
			b, _ := s.find(l)
			out = append(out, b)
		}
		return out
	}
	before := places()
	for _, l := range []string{"Changes", "server.go", "Files"} {
		s.click(t, l)
		if after := places(); !slices.Equal(after, before) {
			t.Errorf("with %s picked: %v, before %v", l, after, before)
		}
	}
}

// A field with an error stands level with the one beside it.
func TestFieldsLevel(t *testing.T) {
	s := newScreen("Text fields")
	a, _ := s.find("Write something")
	b, _ := s.find("you@example.com")
	if a.Min.Y != b.Min.Y || a.Dy() != b.Dy() {
		t.Fatal(a, b)
	}
}

// An alert closes for good, a notification shows its title, and a message
// has no Cancel.
func TestFeedback(t *testing.T) {
	s := newScreen("Feedback")
	s.click(t, "Dismiss")
	if n := len(slices.DeleteFunc(slices.Clone(s.g.alerts), func(a *rime.Alert) bool { return a.Gone })); n != len(s.g.alerts)-1 {
		t.Fatal(n, "alerts are left")
	}
	s.click(t, "Warning")
	if _, ok := s.find("The agent waits for you"); !ok {
		t.Fatal("no notification")
	}
	s.click(t, "Message")
	if _, ok := s.find("Cancel"); ok {
		t.Fatal("a message asks nothing, but has a Cancel")
	}
	s.click(t, "OK")
	if s.g.dialog.Open {
		t.Fatal("still open")
	}
}

// A corner tile changes the corners at once.
func TestCorners(t *testing.T) {
	defer rime.SetCorners("")
	s := newScreen("Settings")
	s.click(t, "Square")
	if rime.RadiusX != 0 {
		t.Fatal(rime.RadiusX)
	}
}

// In a narrow window the pages are behind a button, and a pick closes them. Every
// page has that button.
func TestNarrow(t *testing.T) {
	for i, p := range newGallery().pages() {
		t.Run(p.name, func(t *testing.T) {
			s := newScreen(p.name)
			s.wide = 480
			s.frame()
			s.frame()
			if _, ok := s.find("Buttons"); ok && p.name != "Buttons" {
				t.Error("the pages still show")
			}
			s.click(t, "Pages")
			for range 5 {
				s.frame()
			}
			to := "Form"
			if p.name == to {
				to = "Code"
			}
			s.click(t, to)
			if s.g.page == i || s.g.column.Open {
				t.Errorf("it is on page %d, and the pages are open: %v", s.g.page, s.g.column.Open)
			}
		})
	}
}

// The switch for smooth scrolling works at once, both ways.
func TestSmoothScrolling(t *testing.T) {
	defer rime.SetSmoothScroll(true)
	s := newScreen("Settings")
	gap, _ := s.find("As the size") // the row over it
	for _, smooth := range []bool{true, false, true} {
		if s.g.on["smooth"] != smooth {
			t.Fatalf("it is %v, want %v", !smooth, smooth)
		}
		s.high = 500 // so that the page scrolls
		s.frame()
		s.frame()
		at := s.g.list("settings")
		s.r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(700, 300), Scroll: f32.Pt(0, 60), Steps: true})
		s.now = s.now.Add(-990 * time.Millisecond) // a frame is 10 ms after the last one
		s.frame()
		if got := at.Position.Offset; got == 0 || got < 60 != smooth {
			t.Errorf("smooth is %v, and it moved %d in the first frame", smooth, got)
		}
		s.high = 3200
		for range 3 {
			s.frame()
		}
		s.press(f32.Pt(float32(gap.Max.X-20), float32(gap.Max.Y+35)))
	}
}

// The palette opens from any page, finds a command by any part of its name,
// and runs it with Enter.
func TestPalette(t *testing.T) {
	press := func(s *screen, name key.Name, mod key.Modifiers) {
		s.r.Queue(key.Event{Name: name, Modifiers: mod, State: key.Press})
		s.frame()
		s.frame()
	}
	for _, tc := range []struct {
		name, typed string
		down        int
		check       func(g *gallery) bool
	}{
		{"goes to a page", "sett", 0, func(g *gallery) bool { return g.pages()[g.page].name == "Settings" }},
		{"any words, any order", "runs FAILED", 0, func(g *gallery) bool { return g.runs.only == 3 && g.pages()[g.page].name == "Table" }},
		{"found in a list of its own", "green", 0, func(g *gallery) bool { return g.th.Brand == hues[1].c }},
		{"down picks the next", "new", 1, func(g *gallery) bool { return g.pages()[g.page].name == "Form" }},
		{"down stops at the last", "theme light", 9, func(g *gallery) bool { return !g.th.Dark }},
		{"nothing found runs nothing", "zzz", 0, func(g *gallery) bool { return g.palette.Open && g.pages()[g.page].name == "Buttons" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newScreen("Buttons")
			press(s, "K", key.ModShortcut)
			s.typed(tc.typed)
			for range tc.down {
				press(s, key.NameDownArrow, 0)
			}
			press(s, key.NameReturn, 0)
			if !tc.check(s.g) {
				t.Fatalf("page %d, look %+v, open %v", s.g.page, s.g.look, s.g.palette.Open)
			}
		})
	}

	s := newScreen("Command palette")
	s.click(t, "Open the palette")
	press(s, key.NameEscape, 0)
	if s.g.palette.Open {
		t.Fatal("Esc left it open")
	}
	s.click(t, "Open the palette")
	s.typed("new")
	s.click(t, "New agent session")
	if s.g.palette.Open || len(s.g.agent.all) != 3 {
		t.Fatal("a click did not run the command")
	}
}

// A connection's row opens and closes with a click on it, and its button
// works without opening it.
func TestItemRows(t *testing.T) {
	s := newScreen("Settings")
	for _, open := range []bool{true, false} {
		s.click(t, "Calendar")
		if _, ok := s.find("Check now"); ok != open {
			t.Fatalf("after a click on the row, open is %v", ok)
		}
	}
	row, _ := s.find("Calendar")
	for _, x := range []int{row.Min.X + 60, row.Max.X - 25} { // on its name, and on its arrow
		s.press(f32.Pt(float32(x), float32(row.Min.Y+15)))
		if s.g.link != "Calendar" {
			t.Fatalf("a press %d px into the row did not reach it", x-row.Min.X)
		}
		s.g.link = ""
	}
	s.click(t, "Sign in")
	if s.g.link != "" {
		t.Fatal("the button opened the row")
	}
	if l := s.g.links[1]; l.err != "" || l.state != "Connected" {
		t.Fatalf("the button did nothing: %+v", l)
	}
	s.click(t, "Add connection")
	if len(s.g.toasts.List) != 1 {
		t.Fatal("the heading's button did nothing")
	}
}

// A list's row is picked by a click, but not by one on its button.
func TestListItem(t *testing.T) {
	s := newScreen("Lists")
	s.click(t, "dark-theme")
	if s.g.picked["branch"] != 1 {
		t.Fatal("the row was not picked")
	}
	s.click(t, "Stop the agent")
	if s.g.picked["branch"] != 1 || len(s.g.toasts.List) != 1 {
		t.Fatal("the button picked its row, or did nothing", s.g.picked["branch"])
	}
}

// The form is emptied after a question with three answers, and a draft comes
// back as it was.
func TestThreeAnswers(t *testing.T) {
	for _, tc := range []struct {
		answer      string
		name, draft string // what the form has after, and after the draft is opened
	}{
		{"Cancel", "webshop", ""},
		{"Don't save", "", ""},
		{"Save draft", "", "webshop"},
	} {
		t.Run(tc.answer, func(t *testing.T) {
			s := newScreen("Form")
			s.click(t, "Start over")
			if s.g.dialog.Open {
				t.Fatal("asked about an empty form")
			}
			s.g.form.name.Editor.SetText("webshop")
			s.click(t, "Start over")
			s.click(t, tc.answer)
			if got := s.g.form.name.Text(); s.g.dialog.Open || got != tc.name {
				t.Fatalf("open %v, the name is %q", s.g.dialog.Open, got)
			}
			if tc.draft != "" {
				s.click(t, "Open draft")
				if got := s.g.form.name.Text(); got != tc.draft {
					t.Fatalf("the draft's name is %q", got)
				}
			}
		})
	}
}

// A dialog with a field has the keys in it, and Enter there is its action.
func TestRename(t *testing.T) {
	s := newScreen("Agent chat")
	s.g.menu("session").Open = true
	s.frame()
	s.click(t, "Rename")
	s.typed("Sign-in") // over the old name, which is selected
	s.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	s.frame()
	if got := s.g.agent.all[0].name; s.g.dialog.Open || got != "Sign-in" {
		t.Fatalf("open %v, the name is %q", s.g.dialog.Open, got)
	}
}

// A dialog with no action closes with its X or by a pick in it.
func TestWideDialog(t *testing.T) {
	s := newScreen("Form")
	s.click(t, "Templates")
	s.r.Queue(key.Event{Name: key.NameReturn, State: key.Press})
	s.frame()
	if !s.g.dialog.Open {
		t.Fatal("Enter closed it, with nothing to agree to")
	}
	s.click(t, "Close")
	if s.g.dialog.Open {
		t.Fatal("the X did not close it")
	}
	s.click(t, "Templates")
	s.click(t, "Library")
	if s.g.dialog.Open || s.g.form.name.Text() != "library" {
		t.Fatalf("open %v, the name is %q", s.g.dialog.Open, s.g.form.name.Text())
	}
}

// The icons are found as one types, and the box says how many.
func TestIconSearch(t *testing.T) {
	s := newScreen("Icons")
	s.click(t, "Search")
	s.typed("folder_o")
	if _, ok := s.find("folder_open"); !ok {
		t.Fatal("folder_open was not found")
	}
	if _, ok := s.find("chat"); ok {
		t.Fatal("chat is still there")
	}
}

// A copy button takes all of the code, or what is selected in it.
func TestCopyCode(t *testing.T) {
	s := newScreen("Agent chat")
	s.click(t, "Copy")
	if _, got, _ := s.r.WriteClipboard(); !strings.HasPrefix(string(got), "func safeNext(") || !strings.HasSuffix(string(got), "}") {
		t.Fatalf("copied %q", got)
	}
	s = newScreen("Code")
	s.click(t, "table.go")
	s.click(t, "package main")
	for range 2 { // a double-click
		s.click(t, "package main")
	}
	word := s.g.files[1].Selected()
	s.click(t, "Copy")
	if _, got, _ := s.r.WriteClipboard(); word == "" || string(got) != word {
		t.Fatalf("copied %q, with %q selected", got, word)
	}
}

// A color button opens its picker, which stays open while one picks in it,
// keeps Tab in it, and closes with Esc. A basic one closes with a pick.
func TestColorButton(t *testing.T) {
	s := newScreen("Colors")
	s.g.parts.color = rime.ColorPicker{Basic: true} // the one in the page has the same names
	open := func() bool { return s.g.th.MenuOpen() }
	s.click(t, "Marker")
	s.click(t, "#3A63D8")
	if got := rime.Hex(s.g.parts.marker.Value); !open() || got != "#3A63D8" {
		t.Fatalf("open %v, the color is %s", open(), got)
	}
	s.click(t, "HSB")
	for range 40 { // more than it has stops
		s.r.MoveFocus(key.FocusForward)
		s.frame()
		if !open() {
			t.Fatal("Tab closed it")
		}
	}
	s.typed("x") // to no field outside of it
	if s.g.parts.field.Text() != "" {
		t.Fatal("Tab went out of it")
	}
	s.r.Queue(key.Event{Name: key.NameEscape, State: key.Press})
	s.frame()
	if open() {
		t.Fatal("Esc left it open")
	}
	s.click(t, "Label")
	s.click(t, "#D13438")
	if got := rime.Hex(s.g.parts.label.Value); open() || got != "#D13438" {
		t.Fatalf("open %v, the color is %s", open(), got)
	}
}

// The arrow keys pick another radio button of the form, and go through the
// side column to the pages that are out of view.
func TestGalleryArrows(t *testing.T) {
	s := newScreen("Form")
	press := func(at any, names ...key.Name) {
		s.r.Source().Execute(key.FocusCmd{Tag: at})
		s.frame()
		for _, n := range names {
			s.r.Queue(key.Event{Name: n, State: key.Press}, key.Event{Name: n, State: key.Release})
			s.frame()
			s.frame()
		}
	}
	press(s.g.btn("whoOnly me"), key.NameDownArrow)
	if s.g.form.who != 1 {
		t.Error("the other radio button was not picked")
	}

	s = newScreen("Buttons")
	s.high = 500
	s.frame()
	down := slices.Repeat([]key.Name{key.NameDownArrow}, len(s.g.pages())-1)
	press(s.g.btn("pageButtons"), append(down, key.NameReturn)...)
	if got := s.g.pages()[s.g.page].name; got != "Settings" {
		t.Errorf("at the end of the column is %s", got)
	}
	press(s.g.btn("pageSettings"), append(slices.Repeat([]key.Name{key.NameUpArrow}, len(s.g.pages())-1), key.NameReturn)...)
	if got := s.g.pages()[s.g.page].name; got != "Buttons" {
		t.Errorf("at its start is %s", got)
	}
}
