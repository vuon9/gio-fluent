// Command spotlight shows a search that opens over any app, full-screen ones too.
// Cmd-Shift-J opens and closes it. It is for macOS only.
package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"os/exec"
	"strings"

	"gioui.org/app"
	"gioui.org/layout"

	"github.com/vuon9/rime"
	"github.com/vuon9/rime/spotlight"
)

var places = []rime.MenuItem{
	{Icon: "folder", Label: "Downloads", Key: "Folder"},
	{Icon: "folder", Label: "Documents", Key: "Folder"},
	{Icon: "document", Label: "Trip to Hội An", Hint: "4 days", Key: "Note"},
	{Icon: "document", Label: "Meeting notes", Hint: "Yesterday", Key: "Note"},
	{Icon: "document", Label: "Reading list", Hint: "12 books", Key: "Note"},
	{Icon: "chat", Label: "Design team", Hint: "3 new", Key: "Chat"},
	{Icon: "chat", Label: "Minh", Key: "Chat"},
	{Icon: "settings", Label: "Settings", Sub: []rime.MenuItem{{Label: "Display"}, {Label: "Sound"}, {Label: "Keyboard"}}},
	{Icon: "calendar_ltr", Label: "Dentist", Hint: "Monday 9:00", Key: "Event"},
	{Icon: "calendar_ltr", Label: "Team lunch", Hint: "Friday 12:00", Key: "Event"},
	{Icon: "calendar_ltr", Label: "Flight to Đà Nẵng", Hint: "14 March", Key: "Event"},
}

func main() {
	style, _ := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	dark := strings.TrimSpace(string(style)) == "Dark"
	th := rime.New(dark, rime.NewShaper(), rime.NewAccent(color.NRGBA{R: 0x3a, G: 0x63, B: 0xd8, A: 0xff}, dark))
	th.SetRoom(rime.RoomDesktop)
	find := rime.Spotlight{Hint: "Find anything", Nothing: "Nothing has that name"}
	w := spotlight.Window{Title: "Spotlight of rime", High: find.High(), Glass: true, Opened: find.Show}
	onShortcut(w.Toggle)
	go func() {
		w.Run(func(gtx layout.Context) layout.Dimensions {
			th.Begin(gtx)
			defer th.End(gtx)
			th.Backdrop(gtx, true)
			d, at := th.Spotlight(gtx, &find, places)
			if at >= 0 {
				it := places[at]
				for _, i := range find.SubPath {
					it = it.Sub[i]
				}
				fmt.Println("You picked", it.Label)
			}
			if !find.Open {
				w.Hide()
			}
			return d
		})
		log.Print("This is for macOS only")
		os.Exit(1)
	}()
	w.Show()
	fmt.Println("Cmd-Shift-J opens and closes it. Press Ctrl-C here to quit.")
	app.Main()
}
