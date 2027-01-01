package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/vuon9/rime"
)

// The table: search, a filter and sorting over 500,000 rows to pick, and a
// delete that asks first and can be undone. Its title bar says how fast that
// is, measured as it runs.

// job is one run. The ids go up from the newest to the oldest.
type job struct {
	id           int
	task, status string
	lower        string // task as the search looks for it
	day          string // of the start, or empty for at
	at           int64
	secs, cents  int
}

type runs struct {
	all    []job
	table  rime.Table
	search rime.Field
	only   int
	picked []bool // by id
	picks  int    // how many of them are
	size   int    // of the table, in rime.AllSizes

	rows []*job // what the search and the filter leave of all, sorted
	of   view   // what rows were made for
	pace pace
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
	heights = []string{"Rows as the app", "Compact rows", "Dense rows"} // rime.AllSizes, for the table alone
	columns = []rime.Column{
		{Title: "Task", Sort: true}, {Title: "Status", Width: 120, Sort: true},
		{Title: "Started", Width: 170, Sort: true, Goes: 1}, {Title: "Time", Fit: true, End: true, Sort: true, Goes: 2}, {Title: "Cost", Fit: true, End: true, Sort: true, Goes: 3},
	}
)

const manyRuns = 500_000

func newRuns() runs {
	r := runs{picked: make([]bool, manyRuns), search: rime.Field{Hint: "Search tasks", Icon: "search"}}
	r.table.SortBy, r.table.Desc, r.table.Boxes, r.table.Resize = 2, true, true, true
	r.all = append(make([]job, 0, manyRuns), []job{
		{task: "Fix the sign-in redirect", status: "Running", day: "Today, 09:41", secs: 252, cents: 41},
		{task: "Speed up the search page", status: "Done", day: "Today, 09:12", secs: 734, cents: 128},
		{task: "Write the release notes", status: "Done", day: "Today, 08:30", secs: 95, cents: 12},
		{task: "Update the payment library", status: "Failed", day: "Yesterday, 17:05", secs: 1260, cents: 236},
		{task: "Add a dark theme", status: "Done", day: "Yesterday, 15:20", secs: 2100, cents: 390},
		{task: "Translate the emails", status: "Done", day: "Yesterday, 11:48", secs: 310, cents: 55},
		{task: "Remove unused images", status: "Done", day: "Yesterday, 10:02", secs: 64, cents: 8},
		{task: "Test the checkout", status: "Failed", day: "Monday, 16:40", secs: 880, cents: 149},
		{task: "Sort the product list", status: "Done", day: "Monday, 14:15", secs: 142, cents: 23},
		{task: "Explain the cache", status: "Done", day: "Monday, 13:30", secs: 38, cents: 5},
		{task: "Move the images to storage", status: "Done", day: "Monday, 11:22", secs: 1515, cents: 270},
		{task: "Check the links", status: "Done", day: "Monday, 09:10", secs: 77, cents: 9},
	}...)
	for i := range r.all {
		r.all[i].id, r.all[i].lower = i, strings.ToLower(r.all[i].task)
	}
	r.all = older(r.all)
	return r
}

// older fills all with more runs, one every 20 minutes or so back from last
// week.
func older(all []job) []job {
	do := []string{"Test", "Translate", "Tidy", "Explain", "Check", "Speed up", "Update", "Document"}
	what := []string{"the login page", "the invoices", "the search index", "the price list", "the mail templates", "the import", "the reports", "the photo upload", "the map", "the calendar", "the backups"}
	tasks := make([]job, len(do)*len(what)) // the rows share their texts
	for i := range tasks {
		task := do[i%len(do)] + " " + what[i%len(what)]
		tasks[i] = job{task: task, lower: strings.ToLower(task), status: "Done"}
	}
	at := time.Date(2026, time.December, 20, 18, 0, 0, 0, time.UTC).Unix()
	for i := range cap(all) - len(all) {
		at -= int64(5+i*7%31) * 60
		j := tasks[i%len(tasks)]
		j.id, j.at, j.secs = len(all), at, 30+i*37%1500
		if j.cents = j.secs * 18 / 100; i%17 == 3 {
			j.status = "Failed"
		}
		all = append(all, j)
	}
	return all
}

// shown is the rows the search and the filter leave, sorted.
func (r *runs) shown() []*job {
	now := view{r.search.Text(), r.only, r.table.SortBy, r.table.Desc, len(r.all)}
	if now != r.of || r.rows == nil {
		start := time.Now()
		r.of, r.rows = now, r.find()
		r.pace.find, r.pace.from = time.Since(start), time.Time{}
		r.count()
	}
	return r.rows
}

func (r *runs) find() []*job {
	q := strings.ToLower(strings.TrimSpace(r.search.Text()))
	var out []*job
	for i := range r.all {
		j := &r.all[i]
		if (r.only == 0 || j.status == filters[r.only]) && strings.Contains(j.lower, q) {
			out = append(out, j)
		}
	}
	by := func(j *job) int { return -j.id }
	switch r.table.SortBy {
	case 0:
		by = ranks(out, func(j *job) string { return j.task })
	case 1:
		by = ranks(out, func(j *job) string { return j.status })
	case 3:
		by = func(j *job) int { return j.secs }
	case 4:
		by = func(j *job) int { return j.cents }
	}
	if up := by; r.table.Desc {
		by = func(j *job) int { return -up(j) }
	}
	return sorted(out, by)
}

// ranks is the place of each row's text among all of them, for sorted.
func ranks(rows []*job, text func(*job) string) func(*job) int {
	at := map[string]int{}
	for _, j := range rows {
		at[text(j)] = 0
	}
	for i, s := range slices.Sorted(maps.Keys(at)) {
		at[s] = i
	}
	return func(j *job) int { return at[text(j)] }
}

// sorted is rows from the lowest number to the highest. Those with the same
// one keep their order. It counts the numbers and compares no rows, as so many
// would take a browser a second or two with slices.SortFunc.
func sorted(rows []*job, by func(*job) int) []*job {
	if len(rows) == 0 {
		return nil
	}
	nums := make([]int, len(rows))
	for i, j := range rows {
		nums[i] = by(j)
	}
	low := slices.Min(nums)
	at := make([]int, slices.Max(nums)-low+2) // where the next row with each number goes
	for _, n := range nums {
		at[n-low+1]++
	}
	for i := range at[1:] {
		at[i+1] += at[i]
	}
	out := make([]*job, len(rows))
	for i, n := range nums {
		out[at[n-low]] = rows[i]
		at[n-low]++
	}
	return out
}

// pace is how fast the table is. The frames are counted while its rows scroll,
// as no others are drawn when nothing changes.
type pace struct {
	find   time.Duration // the last search and sort
	layout time.Duration // of the page in a frame, without what the GPU does
	fps    int

	row         int       // the first in view
	moved, from time.Time // when row changed, and when the counting began
	frames      int
	spent       time.Duration
}

// frame counts a frame with that row first in view, laid out in took. It asks
// for the next one until the rows have been still for half a second.
func (p *pace) frame(gtx layout.Context, row int, took time.Duration) {
	const span = time.Second / 2
	if row != p.row || p.moved.IsZero() {
		p.row, p.moved = row, gtx.Now
	}
	if gtx.Now.Sub(p.moved) >= span {
		p.from = time.Time{}
		return
	}
	gtx.Execute(op.InvalidateCmd{})
	if p.from.IsZero() {
		p.from, p.frames, p.spent = gtx.Now, 0, 0
		return
	}
	p.frames++
	p.spent += took
	if d := gtx.Now.Sub(p.from); d >= span/2 {
		p.fps, p.layout = int(float64(p.frames)/d.Seconds()+.5), p.spent/time.Duration(p.frames)
		p.from, p.frames, p.spent = gtx.Now, 0, 0
	}
}

func (g *gallery) pace(gtx layout.Context) layout.Dimensions {
	th, p := g.th, &g.runs.pace
	ms := func(d time.Duration) string {
		if d < 10*time.Millisecond {
			return fmt.Sprintf("%.1f ms", d.Seconds()*1000)
		}
		return fmt.Sprintf("%.0f ms", d.Seconds()*1000)
	}
	figure := func(what, n string) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Alignment: layout.Baseline}.Layout(gtx,
				layout.Rigid(layout.Spacer{Width: rime.SpaceXL}.Layout),
				layout.Rigid(th.Line(rime.Caption, th.Fg3, what).Layout),
				layout.Rigid(layout.Spacer{Width: rime.SpaceSNudge}.Layout),
				layout.Rigid(th.Strong(rime.Body, th.Fg1, n).Layout))
		})
	}
	gtx.Constraints.Min.Y = 0 // the bar puts it in its middle
	find := figure("Search and sort", ms(p.find))
	if p.fps == 0 {
		return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, find)
	}
	kids := []layout.FlexChild{figure("Frames a second", fmt.Sprint(p.fps)), figure("Frame layout", ms(p.layout))}
	if gtx.Constraints.Max.X >= gtx.Dp(420) { // or the title has no room
		kids = append(kids, find)
	}
	return layout.Flex{Alignment: layout.Baseline}.Layout(gtx, kids...)
}

func (g *gallery) runsPage(gtx layout.Context) layout.Dimensions {
	th, r := g.th, &g.runs
	bs := g.choice(gtx, "filter", &r.only, filters)
	r.table.Size = rime.AllSizes[r.size]
	r.table.Sorted(gtx, columns)
	rows := r.shown()
	start, first := time.Now(), len(rows)
	picked := func(i int) bool { return r.picked[rows[i].id] }
	if i := r.table.Clicked(gtx, len(rows)); i >= 0 {
		r.pick(rows[i:i+1], !picked(i))
	}
	if from, to, on := r.table.Picks(gtx, len(rows), picked); from < to {
		r.pick(rows[from:to], on)
	}
	if g.btn("delete runs").Clicked(gtx) {
		what := count(r.picks, "run")
		g.ask(rime.Dialog{Title: "Delete " + what + "?", Text: "Their messages and logs go too.", Action: "Delete " + what, Danger: true}, func() {
			was := r.all
			r.all = slices.DeleteFunc(slices.Clone(was), func(j job) bool { return r.picked[j.id] })
			r.picked, r.picks = make([]bool, manyRuns), 0
			g.toasts.Add(rime.Toast{Text: "Deleted " + what + ".", Action: "Undo", For: 8 * time.Second, Do: func() { r.all = was }})
		})
		gtx.Execute(op.InvalidateCmd{})
	}
	acts := []layout.FlexChild{layout.Rigid(g.pace)}
	if gtx.Constraints.Max.X >= gtx.Dp(720) { // or the title has no room
		acts = append(acts, layout.Rigid(layout.Spacer{Width: rime.SpaceL}.Layout), layout.Rigid(g.pick("rows", &r.size, heights)))
	}
	d := g.pane(gtx, "Runs", func(gtx layout.Context) layout.Dimensions {
		return layout.Inset{Top: rime.SpaceM, Left: rime.SpaceL, Right: rime.SpaceL, Bottom: rime.SpaceS}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					search := func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &r.search) }
					only := func(gtx layout.Context) layout.Dimensions { return th.Segmented(gtx, bs, filters, filters, r.only) }
					end := func(gtx layout.Context) layout.Dimensions {
						if n := r.picks; n > 0 {
							return th.Button(gtx, g.btn("delete runs"), rime.Standard, "delete", "Delete "+number(n))
						}
						return th.Line(rime.Body, th.Fg3, count(len(rows), "run")).Layout(gtx)
					}
					if gtx.Constraints.Max.X < gtx.Dp(640) { // the search has a line of its own
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, layout.Rigid(search), layout.Rigid(layout.Spacer{Height: rime.SpaceS}.Layout),
							layout.Rigid(func(gtx layout.Context) layout.Dimensions {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx, layout.Rigid(only), layout.Flexed(1, layout.Spacer{}.Layout), layout.Rigid(end))
							}))
					}
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							gtx.Constraints.Max.X = gtx.Dp(230)
							return search(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: rime.SpaceM}.Layout), layout.Rigid(only), layout.Flexed(1, layout.Spacer{}.Layout), layout.Rigid(end))
				}),
				layout.Rigid(layout.Spacer{Height: rime.SpaceM}.Layout),
				layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					if len(rows) == 0 {
						return th.Empty(gtx, "search", "No runs found", "Try another word, or show all of them.")
					}
					return th.Table(gtx, &r.table, columns, len(rows), picked, func(gtx layout.Context, i, col int) layout.Dimensions {
						first = min(first, i)
						return g.runCell(gtx, rows[i], col)
					})
				}))
		})
	}, acts...)
	r.pace.frame(gtx, first, time.Since(start))
	return d
}

func (r *runs) pick(rows []*job, on bool) {
	by := -1
	if on {
		by = 1
	}
	for _, j := range rows {
		if r.picked[j.id] != on {
			r.picked[j.id] = on
			r.picks += by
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
		day := j.day
		if day == "" {
			day = time.Unix(j.at, 0).UTC().Format("Jan 2 2006, 15:04")
		}
		return th.Line(rime.Body, th.Fg2, day).Layout(gtx)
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
