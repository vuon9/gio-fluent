package rime

import "gioui.org/unit"

// Every size of rime is in this file, and nowhere else. A part takes it by its
// name, so that all of them follow SetSize and SetGap.

// Size is how much room the parts take: "roomy", "compact" or "dense". Set it
// with SetSize. An app starts with roomy, which "" is too.
type Size string

// AllSizes are the choices and their names, roomiest first.
var (
	AllSizes  = []Size{"", "compact", "dense"}
	SizeNames = []string{"Roomy", "Compact", "Dense"}
)

// PaneGap is the room between the window's panes. Set it with SetGap.
type PaneGap string

// AllGaps are the choices and their names. The first one goes with the size. With
// "none" the panes fill the window with square corners, and a line between two.
var (
	AllGaps  = []PaneGap{"", "wide", "narrow", "slim", "none"}
	GapNames = []string{"As the size", "Wide", "Narrow", "Slim", "None"}
)

// The room in and between parts, in steps named as in Fluent 2. An app uses them
// for its own layout, so that it follows the size too.
var (
	SpaceXXS    unit.Dp
	SpaceXS     unit.Dp
	SpaceSNudge unit.Dp
	SpaceS      unit.Dp
	SpaceMNudge unit.Dp
	SpaceM      unit.Dp
	SpaceL      unit.Dp
	SpaceXL     unit.Dp
)

// The heights of parts.
var (
	ControlHeight  unit.Dp // a control on its own
	SmallHeight    unit.Dp // a control in a slim bar or a row
	RowHeight      unit.Dp // a Row
	TitleBarHeight unit.Dp // a TitleBar, and the side column's top row

	twoLines   unit.Dp // a row of a Group, and a ListItem with something under its name
	rowHeight  unit.Dp // of a Table
	headHeight unit.Dp // the titles of a Table
	dayCell    unit.Dp // a day of a calendar, as wide as high
)

// The sizes of text, of the Fluent type ramp.
var (
	Caption  unit.Sp
	List     unit.Sp // the rows of a list you pick from
	Body     unit.Sp
	Subtitle unit.Sp
	Title    unit.Sp
)

// The corner radii of the choice set. There are two rules: what is small and
// pressed is a pill, and rows and surfaces are soft, where what sits in a
// surface takes its radius less the gap between them, so their corners run in
// parallel.
var (
	RadiusC unit.Dp // controls: buttons, tabs, one-line fields, switches between views
	RadiusM unit.Dp // rows
	RadiusL unit.Dp // cards, menus, toasts, fields of many lines
	RadiusX unit.Dp // dialogs, and the window's panes when there is a gap between them
)

// sizeSet is what one Size sets.
type sizeSet struct {
	space                                  [8]unit.Dp // SpaceXXS to SpaceXL
	control, small, row, title             unit.Dp
	twoLines, tableRow, tableHead, day     unit.Dp
	caption, list, body, subtitle, heading unit.Sp
	codeHeight                             unit.Sp
	round                                  unit.Dp // of the radii of the Corners, for less room less round
	gap                                    PaneGap
}

var roomy = sizeSet{
	space:   [8]unit.Dp{2, 4, 6, 8, 10, 12, 16, 20},
	control: 32, small: 28, row: 36, title: 52,
	twoLines: 50, tableRow: 42, tableHead: 34, day: 34,
	caption: 12, list: 13, body: 14, subtitle: 16, heading: 20, codeHeight: 20,
	round: 1, gap: "wide",
}

var sizes = map[Size]sizeSet{
	"":      roomy,
	"roomy": roomy,
	"compact": {
		space:   [8]unit.Dp{2, 2, 4, 6, 6, 8, 12, 16},
		control: 26, small: 22, row: 28, title: 40,
		twoLines: 40, tableRow: 30, tableHead: 28, day: 30,
		caption: 12, list: 13, body: 14, subtitle: 16, heading: 20, codeHeight: 18,
		round: .75, gap: "narrow",
	},
	"dense": {
		space:   [8]unit.Dp{2, 2, 2, 4, 4, 6, 8, 12},
		control: 22, small: 20, row: 24, title: 32,
		twoLines: 34, tableRow: 24, tableHead: 24, day: 28,
		caption: 11, list: 12, body: 13, subtitle: 15, heading: 18, codeHeight: 17,
		round: .5, gap: "none",
	},
}

// gaps are the room between two panes, and how much of its radius a pane keeps:
// round corners close to each other leave a hole.
var gaps = map[PaneGap]struct{ room, round unit.Dp }{
	"wide":   {12, 1},
	"narrow": {6, .75},
	"slim":   {4, .5},
	"none":   {0, 1}, // panes are square then, and this is for dialogs
}

// radii are the four of each Corners, RadiusC to RadiusX.
var radii = map[Corners][4]unit.Dp{
	"square":  {0, 0, 0, 0},
	"subtle":  {8, 8, 14, 16},
	"":        rounded,
	"rounded": rounded,
	"round":   {pill, 16, 22, 30},
}

var rounded = [4]unit.Dp{pill, 12, 18, 24}

var picked struct {
	size    Size
	gap     PaneGap
	corners Corners
}

var (
	paneGap    unit.Dp
	codeHeight unit.Sp // of a row of code
)

func init() { measure() }

// SetSize sets the heights, the room and the text of every part. An app may call
// it at any time between two frames.
func SetSize(s Size) { picked.size = s; measure() }

// SetGap sets the room between panes on its own. With "" it goes with the size.
func SetGap(g PaneGap) { picked.gap = g; measure() }

// SetCorners sets the radii of everything.
func SetCorners(c Corners) { picked.corners = c; measure() }

func measure() {
	s := sizes[picked.size]
	SpaceXXS, SpaceXS, SpaceSNudge, SpaceS = s.space[0], s.space[1], s.space[2], s.space[3]
	SpaceMNudge, SpaceM, SpaceL, SpaceXL = s.space[4], s.space[5], s.space[6], s.space[7]
	ControlHeight, SmallHeight, RowHeight, TitleBarHeight = s.control, s.small, s.row, s.title
	twoLines, rowHeight, headHeight, dayCell = s.twoLines, s.tableRow, s.tableHead, s.day
	Caption, List, Body, Subtitle, Title, codeHeight = s.caption, s.list, s.body, s.subtitle, s.heading, s.codeHeight

	gap := gaps[picked.gap]
	if picked.gap == "" {
		gap = gaps[s.gap]
	}
	paneGap = gap.room
	r := radii[picked.corners]
	RadiusC, RadiusM, RadiusL, RadiusX = r[0]*s.round, r[1]*s.round, r[2]*s.round, r[3]*min(s.round, gap.round)
}

// What is the same in every size: what one drawing is made of, and how far a card
// may grow.
const (
	pill      unit.Dp = 100 // more than half the height of any control
	roundPart unit.Dp = 8   // the most for a part in a control
	roundMark unit.Dp = 6   // the most for a checkbox
	roundBar  unit.Dp = 4   // the most for a bar of a chart

	focusLine unit.Dp = 2 // around what has the keys
	lineLow   unit.Dp = 2 // from the letters to the line under a text
	ringOut   unit.Dp = 2 // how far a focus ring reaches out of its control
	ringWide  unit.Dp = 3
	caretWide unit.Dp = 2 // of a CodeField

	icon10 unit.Dp = 10
	icon12 unit.Dp = 12
	icon14 unit.Dp = 14
	icon16 unit.Dp = 16
	icon18 unit.Dp = 18
	icon20 unit.Dp = 20
	icon28 unit.Dp = 28

	leadWidth          = icon18 // the room for an item's icon, so the names under each other line up
	treeIndent         = icon18 // for each row it is in
	treeArrow  unit.Dp = 24

	dotSize  unit.Dp = 8 // of a Status, and of a radio button that is on
	smallDot unit.Dp = 6 // for what changed

	markSize   unit.Dp = 18 // a checkbox and a radio button
	markLarge  unit.Dp = 24 // the tick on a picture that is picked
	markIn     unit.Dp = 2  // from its edge to what is in it
	switchWide unit.Dp = 44
	switchHigh unit.Dp = 24
	knobLong   unit.Dp = 26 // of a switch and a slider, the way it goes
	knobHigh   unit.Dp = 20
	markLine   unit.Dp = 2 // a mark on the line of a slider
	markHigh   unit.Dp = 10
	barHigh    unit.Dp = 6 // of a Meter, and of the track of a slider

	progressHigh unit.Dp = 10
	progressGlow unit.Dp = 45 // half of the light that goes over it

	chartHigh unit.Dp = 200 // a chart with no Height
	chartBar  unit.Dp = 24  // the widest bar
	chartLine unit.Dp = 2

	foldWide    unit.Dp = 20 // the "…" after a closed block of code
	stepRoom    unit.Dp = 30 // at the end of a box, for its two small arrows
	stepperWide unit.Dp = 44 // the value of a Stepper
	clockWide   unit.Dp = 28 // the hour, and the minute

	colorWidth     unit.Dp = 280
	colorHigh      unit.Dp = 160 // the area to pick from
	colorDot       unit.Dp = 3   // of the area, before the GPU enlarges it
	colorKnob      unit.Dp = 20
	colorRim       unit.Dp = 3 // the white of the knob
	colorStripHigh unit.Dp = 12
	colorCheck     unit.Dp = 6 // of the pattern behind a color that is see-through
	swatchSize     unit.Dp = 24
	swatchGap      unit.Dp = 8 // nine of them are colorWidth wide
	swatchLarge    unit.Dp = 40
	hexWide        unit.Sp = 68 // the widest color, as text
	percentWide    unit.Sp = 42

	tileWide unit.Dp = 72 // a CornerTile
	tileHigh unit.Dp = 44
	tileX    unit.Dp = 20 // where the corner in it starts
	tileY    unit.Dp = 14

	narrowest unit.Dp = 48  // a column can be dragged to
	fillLeast unit.Dp = 120 // a column with no Width, while the others can give it room
	gripNear  unit.Dp = 5   // beside the line of a column or the edge of a drawer, where it can be dragged
	gripLong  unit.Dp = 14

	scrollerWidth unit.Dp = 12 // what takes the pointer; the thumb is thinner
	scrollerThin  unit.Dp = 5  // the thumb
	scrollerIn    unit.Dp = 2  // off the edges of the pane it is in
	scrollerLeast unit.Dp = 28 // the shortest thumb
	barLane       unit.Dp = 10 // the room for a scroller beside the rows
	thumbLane     unit.Dp = 6  // and for the thin thumb of a menu
	thumbThin     unit.Dp = 3
	thumbLeast    unit.Dp = 16
	fadeLong      unit.Dp = 28 // the soft end of a ScrollArea
	scrollStep    unit.Dp = 40 // an arrow key goes

	knobShadow unit.Dp = 1.5
	cardShadow unit.Dp = 12
	paneShadow unit.Dp = 24
	frostBlur  unit.Dp = 16
	rise       unit.Dp = 8  // how far what opens comes up
	dragEach   unit.Dp = 2  // of a drag for a step of a number
	wheelEach  unit.Dp = 16 // how far the mouse wheel turns for a step
	pressSlop  unit.Dp = 4  // a press may move, and still be a click
	dragSlop   unit.Dp = 8  // a tab moves, before it is dragged
	edge               = 12 // the room a popup keeps from the window's edge
	windowRoom unit.Dp = 24 // and a dialog

	sideSize  unit.Dp = 216 // a SideColumn
	sideLeast unit.Dp = 180
	pageLeast unit.Dp = 480 // the page beside it

	drawerSize    unit.Dp = 340
	drawerLeast   unit.Dp = 220
	drawerRest    unit.Dp = 160 // of the window, that stays free of it
	drawerBar     unit.Dp = 4   // the short bar at the edge that drags
	drawerBarIn   unit.Dp = 6
	drawerBarLong unit.Dp = 36

	stackLess  float32 = .05 // how much smaller a drawer gets under another one
	behindLess float32 = .04 // and the window

	tabWidest    unit.Dp = 200 // a longer name is cut
	itemLeast    unit.Dp = 160 // the text of an Item, before its controls go under it
	typeLeast    unit.Dp = 72  // the room to type in after the picks of a Combobox
	iconOverWide unit.Dp = 52  // a button with its text under its icon

	tipFromX      unit.Dp = 12 // a title that follows the pointer, from it
	tipFromY      unit.Dp = 18
	tipWide       unit.Dp = 320
	tipHigh       unit.Dp = 200
	noteWide      unit.Dp = 240
	cardWide      unit.Dp = 520 // a TextCard
	cardHigh      unit.Dp = 400
	menuLeast     unit.Dp = 160
	menuWide      unit.Dp = 360
	menuHigh      unit.Dp = 440
	suggestLeast  unit.Dp = 160 // the suggestions go over the field with less room under it
	suggestHigh   unit.Dp = 300
	popoverWide   unit.Dp = 320
	arrowWide     unit.Dp = 16 // of the arrow of a popover
	arrowHigh     unit.Dp = 7
	popoverMost   unit.Dp = 400
	popoverHigh   unit.Dp = 480
	dialogWide    unit.Dp = 400
	paletteWide   unit.Dp = 560
	paletteHigh   unit.Dp = 478
	crumbWide     unit.Dp = 160 // the most for the name of a list, before the search in it
	toastWide     unit.Dp = 380 // the most
	toastHeadWide unit.Dp = 260 // the least, with the line over more than one
	findWide      unit.Dp = 380 // the bar of a Find
	findRoom      unit.Dp = 60  // around what it scrolls to
	searchWide    unit.Dp = 200 // a Search that is open
)
