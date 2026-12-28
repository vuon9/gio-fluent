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

// The table: search, a filter and sorting over 50,000 rows to pick, and a
// delete that asks first and can be undone.

type job struct {
	id           int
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
	picked map[int]bool // by id

	rows []*job // what the search and the filter leave of all, sorted
	of   view   // what rows were made for
}

// view is what the rows shown depend on. They are found again only when it
// changes: that takes longer than a frame.
type view struct {
	search string
	only   int
	sortBy int
	desc   bool
	all    int
}

var (
	filters = []string{"All", "Running", "Done", "Failed"}
	columns = []rime.Column{
		{Title: "Task", Sort: true}, {Title: "Status", Width: 120, Sort: true},
		{Title: "Started", Width: 170, Sort: true}, {Title: "Time", Width: 90, End: true, Sort: true}, {Title: "Cost", Width: 90, End: true, Sort: true},
	}
)

func newRuns() runs {
	r := runs{picked: map[int]bool{}, search: rime.Field{Hint: "Search tasks", Icon: "search"}}
	r.table.SortBy, r.table.Desc, r.table.Boxes = 2, true, true
	r.all = []job{
		{0, "Fix the sign-in redirect", "Running", "Today, 09:41", 14, 252, 41}, {0, "Speed up the search page", "Done", "Today, 09:12", 13, 734, 128},
		{0, "Write the release notes", "Done", "Today, 08:30", 12, 95, 12}, {0, "Update the payment library", "Failed", "Yesterday, 17:05", 11, 1260, 236},
		{0, "Add a dark theme", "Done", "Yesterday, 15:20", 10, 2100, 390}, {0, "Translate the emails", "Done", "Yesterday, 11:48", 9, 310, 55},
		{0, "Remove unused images", "Done", "Yesterday, 10:02", 8, 64, 8}, {0, "Test the checkout", "Failed", "Monday, 16:40", 7, 880, 149},
		{0, "Sort the product list", "Done", "Monday, 14:15", 6, 142, 23}, {0, "Explain the cache", "Done", "Monday, 13:30", 5, 38, 5},
		{0, "Move the images to storage", "Done", "Monday, 11:22", 4, 1515, 270}, {0, "Check the links", "Done", "Monday, 09:10", 3, 77, 9},
	}
	r.all = append(r.all, older(50_000-len(r.all))...)
	for i := range r.all {
		r.all[i].id = i
	}
	return r
}

// older is n more runs, one every 20 minutes or so back from last week.
func older(n int) []job {
	do := []string{"Test", "Translate", "Tidy", "Explain", "Check", "Speed up", "Update", "Document"}
	what := []string{"the login page", "the invoices", "the search index", "the price list", "the mail templates", "the import", "the reports", "the photo upload", "the map", "the calendar", "the backups"}
	at := time.Date(2026, time.December, 20, 18, 0, 0, 0, time.UTC)
	out := make([]job, n)
	for i := range out {
		at = at.Add(-time.Duration(5+i*7%31) * time.Minute)
		secs, status := 30+i*37%1500, "Done"
		if i%17 == 3 {
			status = "Failed"
		}
		out[i] = job{task: do[i%len(do)] + " " + what[i%len(what)], status: status, day: at.Format("Jan 2 2006, 15:04"), order: -i, secs: secs, cents: secs * 18 / 100}
	}
	return out
}

// shown is the rows the search and the filter leave, sorted.
func (r *runs) shown() []*job {
	now := view{r.search.Text(), r.only, r.table.SortBy, r.table.Desc, len(r.all)}
	if now != r.of || r.rows == nil {
		r.of, r.rows = now, r.find()
		r.count()
	}
	return r.rows
}

func (r *runs) find() []*job {
	q := strings.ToLower(strings.TrimSpace(r.search.Text()))
	var out []*job
	for i := range r.all {
		j := &r.all[i]
		if (r.only == 0 || j.status == filters[r.only]) && strings.Contains(strings.ToLower(j.task), q) {
			out = append(out, j)
		}
	}
	by := []func(a, b *job) int{
		func(a, b *job) int { return cmp.Compare(a.task, b.task) },
		func(a, b *job) int { return cmp.Compare(a.status, b.status) },
		func(a, b *job) int { return cmp.Compare(a.order, b.order) },
		func(a, b *job) int { return cmp.Compare(a.secs, b.secs) },
		func(a, b *job) int { return cmp.Compare(a.cents, b.cents) },
	}[r.table.SortBy]
	slices.SortFunc(out, func(a, b *job) int {
		c := by(a, b)
		if r.table.Desc {
			c = -c
		}
		return cmp.Or(c, a.id-b.id) // rows that are the same keep their order
	})
	return out
}

func (g *gallery) runsPage(gtx layout.Context) layout.Dimensions {
	th, r := g.th, &g.runs
	bs := g.choice(gtx, "filter", &r.only, filters)
	r.table.Sorted(gtx, columns)
	rows := r.shown()
	picked := func(i int) bool { return r.picked[rows[i].id] }
	if i := r.table.Clicked(gtx, len(rows)); i >= 0 {
		r.pick(rows[i:i+1], !picked(i))
	}
	if from, to, on := r.table.Picks(gtx, len(rows), picked); from < to {
		r.pick(rows[from:to], on)
	}
	if g.btn("delete runs").Clicked(gtx) {
		what := count(len(r.picked), "run")
		g.ask(rime.Dialog{Title: "Delete " + what + "?", Text: "Their messages and logs go too.", Action: "Delete " + what, Danger: true}, func() {
			was := r.all
			r.all = slices.DeleteFunc(slices.Clone(was), func(j job) bool { return r.picked[j.id] })
			r.picked = map[int]bool{}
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
								return th.Button(gtx, g.btn("delete runs"), rime.Standard, "delete", "Delete "+number(n))
							}
							return th.Text(rime.Body, th.Fg3, count(len(rows), "run")).Layout(gtx)
						}))
				}),
				layout.Rigid(layout.Spacer{Height: 12}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if len(rows) == 0 {
						return th.Empty(gtx, "search", "No runs found", "Try another word, or show all of them.")
					}
					return th.Table(gtx, &r.table, columns, len(rows), picked, func(gtx layout.Context, i, col int) layout.Dimensions {
						return g.runCell(gtx, rows[i], col)
					})
				}))
		})
	})
}

func (r *runs) pick(rows []*job, on bool) {
	for _, j := range rows {
		if on {
			r.picked[j.id] = true
		} else {
			delete(r.picked, j.id)
		}
	}
	r.count()
}

// count tells the table how many of its rows are picked.
func (r *runs) count() {
	r.table.Picked = 0
	for _, j := range r.rows {
		if r.picked[j.id] {
			r.table.Picked++
		}
	}
}

func (g *gallery) runCell(gtx layout.Context, j *job, col int) layout.Dimensions {
	th := g.th
	switch col {
	case 0:
		return th.Line(rime.Body, th.Fg1, j.task).Layout(gtx)
	case 1:
		switch j.status {
		case "Running":
			return th.Badge(gtx, j.status, th.BrandBg, th.BrandFg)
		case "Failed":
			return th.Badge(gtx, j.status, th.DangerBg, th.Danger)
		}
		return th.Badge(gtx, j.status, th.Hover, th.Fg2)
	case 2:
		return th.Line(rime.Body, th.Fg2, j.day).Layout(gtx)
	case 3:
		return th.Line(rime.Body, th.Fg2, fmt.Sprintf("%d:%02d", j.secs/60, j.secs%60)).Layout(gtx)
	}
	return th.Line(rime.Body, th.Fg2, fmt.Sprintf("$%d.%02d", j.cents/100, j.cents%100)).Layout(gtx)
}

func count(n int, what string) string {
	if n != 1 {
		what += "s"
	}
	return number(n) + " " + what
}

// number is n with a comma at the thousands.
func number(n int) string {
	if n < 1000 {
		return fmt.Sprint(n)
	}
	return fmt.Sprintf("%d,%03d", n/1000, n%1000)
}
