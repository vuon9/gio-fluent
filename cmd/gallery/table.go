package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// The table: search, a filter and sorting over rows to pick, and a delete
// that asks first and can be undone.

type job struct {
	task, status string
	day          string
	order        int // of the start
	secs, cents  int
}

type runs struct {
	all    []job
	table  rime.Table
	search rime.Field
	only   int
	picked map[string]bool // by task
}

var (
	filters = []string{"All", "Running", "Done", "Failed"}
	columns = []rime.Column{
		{Width: 42}, {Title: "Task", Sort: true}, {Title: "Status", Width: 120, Sort: true},
		{Title: "Started", Width: 156, Sort: true}, {Title: "Time", Width: 90, End: true, Sort: true}, {Title: "Cost", Width: 90, End: true, Sort: true},
	}
)

func newRuns() runs {
	r := runs{picked: map[string]bool{}, search: rime.Field{Hint: "Search tasks", Icon: "search"}}
	r.table.SortBy, r.table.Desc = 3, true
	r.all = []job{
		{"Fix the sign-in redirect", "Running", "Today, 09:41", 14, 252, 41}, {"Speed up the search page", "Done", "Today, 09:12", 13, 734, 128},
		{"Write the release notes", "Done", "Today, 08:30", 12, 95, 12}, {"Update the payment library", "Failed", "Yesterday, 17:05", 11, 1260, 236},
		{"Add a dark theme", "Done", "Yesterday, 15:20", 10, 2100, 390}, {"Translate the emails", "Done", "Yesterday, 11:48", 9, 310, 55},
		{"Remove unused images", "Done", "Yesterday, 10:02", 8, 64, 8}, {"Test the checkout", "Failed", "Monday, 16:40", 7, 880, 149},
		{"Sort the product list", "Done", "Monday, 14:15", 6, 142, 23}, {"Explain the cache", "Done", "Monday, 13:30", 5, 38, 5},
		{"Move the images to storage", "Done", "Monday, 11:22", 4, 1515, 270}, {"Check the links", "Done", "Monday, 09:10", 3, 77, 9},
	}
	return r
}

// shown is the rows the search and the filter leave, sorted.
func (r *runs) shown() []job {
	q := strings.ToLower(strings.TrimSpace(r.search.Text()))
	var out []job
	for _, j := range r.all {
		if (r.only == 0 || j.status == filters[r.only]) && strings.Contains(strings.ToLower(j.task), q) {
			out = append(out, j)
		}
	}
	slices.SortStableFunc(out, func(a, b job) int {
		by := [...]int{0, cmp.Compare(a.task, b.task), cmp.Compare(a.status, b.status), cmp.Compare(a.order, b.order), cmp.Compare(a.secs, b.secs), cmp.Compare(a.cents, b.cents)}[r.table.SortBy]
		if r.table.Desc {
			return -by
		}
		return by
	})
	return out
}

func (g *gallery) runsPage(gtx layout.Context) layout.Dimensions {
	th, r := g.th, &g.runs
	bs := g.choice(gtx, "filter", &r.only, filters)
	r.table.Sorted(gtx, columns)
	rows := r.shown()
	if i := r.table.Clicked(gtx, len(rows)); i >= 0 {
		if t := rows[i].task; r.picked[t] {
			delete(r.picked, t)
		} else {
			r.picked[t] = true
		}
	}
	if g.btn("delete runs").Clicked(gtx) {
		what := count(len(r.picked), "run")
		g.ask(rime.Dialog{Title: "Delete " + what + "?", Text: "Their messages and logs go too.", Action: "Delete " + what, Danger: true}, func() {
			was := r.all
			r.all = slices.DeleteFunc(slices.Clone(was), func(j job) bool { return r.picked[j.task] })
			r.picked = map[string]bool{}
			g.toasts.Add(rime.Toast{Text: "Deleted " + what + ".", Action: "Undo", For: 8 * time.Second, Do: func() { r.all = was }})
		})
		gtx.Execute(op.InvalidateCmd{})
	}
	return g.pane(gtx, "Runs", func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: 14, Left: 16, Right: 16, Bottom: 8}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Max.X = gtx.Dp(230)
							return th.Field(gtx, &r.search)
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return th.Segmented(gtx, bs, filters, filters, r.only)
						}),
						layout.Flexed(1, layout.Spacer{}.Layout),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							if n := len(r.picked); n > 0 {
								return th.Button(gtx, g.btn("delete runs"), rime.Standard, "delete", "Delete "+fmt.Sprint(n))
							}
							return th.Text(rime.Body, th.Fg3, count(len(rows), "run")).Layout(gtx)
						}))
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if len(rows) == 0 {
						return th.Empty(gtx, "search", "No runs found", "Try another word, or show all of them.")
					}
					return th.Table(gtx, &r.table, columns, len(rows), func(i int) bool { return r.picked[rows[i].task] }, func(gtx layout.Context, i, col int) layout.Dimensions {
						return g.runCell(gtx, rows[i], col)
					})
				}))
		})
	})
}

func (g *gallery) runCell(gtx layout.Context, j job, col int) layout.Dimensions {
	th := g.th
	switch col {
	case 0:
		return th.Check(gtx, g.runs.picked[j.task])
	case 1:
		return th.Line(rime.Body, th.Fg1, j.task).Layout(gtx)
	case 2:
		switch j.status {
		case "Running":
			return th.Badge(gtx, j.status, th.BrandBg, th.BrandFg)
		case "Failed":
			return th.Badge(gtx, j.status, th.DangerBg, th.Danger)
		}
		return th.Badge(gtx, j.status, th.Hover, th.Fg2)
	case 3:
		return th.Line(rime.Body, th.Fg2, j.day).Layout(gtx)
	case 4:
		return th.Line(rime.Body, th.Fg2, fmt.Sprintf("%d:%02d", j.secs/60, j.secs%60)).Layout(gtx)
	}
	return th.Line(rime.Body, th.Fg2, fmt.Sprintf("$%d.%02d", j.cents/100, j.cents%100)).Layout(gtx)
}

func count(n int, what string) string {
	if n != 1 {
		what += "s"
	}
	return fmt.Sprint(n, " ", what)
}
