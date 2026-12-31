package rime

import (
	"cmp"
	"flag"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"image"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

// go test . -size=dense runs the tests in that size.
func init() {
	flag.Func("size", "the Size to test in", func(s string) error { SetSize(Size(s)); return nil })
}

// Every size is in size.go. A part takes it from there by its name, so that all
// of them follow SetSize.
func TestSizesHaveNames(t *testing.T) {
	out, err := exec.Command("go", "list", "-export", "-deps", "-f", "{{.ImportPath}} {{.Export}}", ".").Output()
	if err != nil {
		t.Fatal(err)
	}
	built := map[string]string{}
	for _, l := range strings.Split(string(out), "\n") {
		if name, file, ok := strings.Cut(l, " "); ok {
			built[name] = file
		}
	}
	fset := token.NewFileSet()
	names, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, n := range names {
		if strings.HasSuffix(n.Name(), ".go") && !strings.HasSuffix(n.Name(), "_test.go") {
			f, err := parser.ParseFile(fset, n.Name(), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, f)
		}
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) { return os.Open(built[path]) })}
	if _, err := conf.Check("rime", fset, files, info); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if fset.Position(f.Pos()).Filename == "size.go" {
			continue
		}
		factor := map[ast.Expr]bool{} // 2 in 2*SpaceM is no size
		into := map[ast.Expr]bool{}   // 4 in unit.Dp(4 + n) is one
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr:
				if n.Op == token.MUL || n.Op == token.QUO {
					factor[n.X], factor[n.Y] = true, true
				}
				into[n.X], into[n.Y] = into[n], into[n]
			case *ast.CallExpr:
				if len(n.Args) == 1 && info.Types[n.Fun].IsType() && isSize(info.Types[n].Type) {
					into[n.Args[0]] = true
				}
			case *ast.BasicLit:
				if factor[n] || n.Value == "0" || n.Value == "1" || !into[n] && !isSize(info.Types[n].Type) { // 1 is a thin line
					return true
				}
				t.Errorf("%s: %s is a size without a name: take one from size.go", fset.Position(n.Pos()), n.Value)
			case *ast.Ident:
				c, ok := info.Uses[n].(*types.Const)
				if ok && c.Pkg() != nil && c.Pkg().Path() == "rime" && isSize(info.Types[n].Type) && fset.Position(c.Pos()).Filename != "size.go" {
					t.Errorf("%s: the size %s is not in size.go", fset.Position(n.Pos()), n.Name)
				}
			}
			return true
		})
	}
}

func isSize(t types.Type) bool {
	return t != nil && (t.String() == "gioui.org/unit.Dp" || t.String() == "gioui.org/unit.Sp")
}

// In each size, controls that stand beside each other are equally high, and the
// gap between panes can be set on its own.
func TestSetSize(t *testing.T) {
	defer SetSize(picked.size)
	defer SetGap("")
	th := New(true, NewShaper(), Accent{})
	menu := []MenuItem{{Label: "One", Checked: true}, {Label: "Two"}}
	for _, tt := range []struct {
		size    Size
		gap     PaneGap
		control int
		between unit.Dp
	}{
		{"", "", 32, 12},
		{"compact", "", 26, 6},
		{"dense", "", 22, 0},
		{"", "slim", 32, 4},
		{"", "none", 32, 0},
		{"dense", "wide", 22, 12},
	} {
		t.Run(cmp.Or(string(tt.size), "roomy")+" "+string(tt.gap), func(t *testing.T) {
			SetSize(tt.size)
			SetGap(tt.gap)
			if th.Gap() != tt.between {
				t.Errorf("the panes are %v apart, want %v", th.Gap(), tt.between)
			}
			if square := th.Corner() == 0; square != (tt.between == 0) {
				t.Errorf("a pane has corners of %v, with a gap of %v", th.Corner(), tt.between)
			}
			for name, w := range map[string]layout.Widget{
				"Button": func(gtx layout.Context) layout.Dimensions {
					return th.Button(gtx, new(widget.Clickable), Primary, "add", "New")
				},
				"Field": func(gtx layout.Context) layout.Dimensions { return th.Field(gtx, &Field{Icon: "search", Hint: "Find"}) },
				"Segmented": func(gtx layout.Context) layout.Dimensions {
					return th.Segmented(gtx, []*widget.Clickable{{}, {}}, []string{"List", "Grid"}, nil, 0)
				},
				"SegmentedFill": func(gtx layout.Context) layout.Dimensions {
					return th.SegmentedFill(gtx, []*widget.Clickable{{}, {}}, []string{"List", "Grid"}, nil, 0)
				},
				"Menu": func(gtx layout.Context) layout.Dimensions {
					d, _ := th.Menu(gtx, &Menu{Field: true}, "", "One", menu, false)
					return d
				},
				"DatePicker": func(gtx layout.Context) layout.Dimensions {
					d, _ := th.DatePicker(gtx, new(DatePicker))
					return d
				},
				"TimePicker": func(gtx layout.Context) layout.Dimensions {
					d, _ := th.TimePicker(gtx, new(TimePicker))
					return d
				},
				"ColorButton": func(gtx layout.Context) layout.Dimensions { return th.ColorButton(gtx, new(ColorPicker)) },
				"NumberField": func(gtx layout.Context) layout.Dimensions {
					d, _ := th.NumberField(gtx, new(NumberField))
					return d
				},
				"Combobox": func(gtx layout.Context) layout.Dimensions {
					d, _ := th.Combobox(gtx, &Combobox{Several: true, Picked: []string{"One"}}, menu)
					return d
				},
				"Stepper": func(gtx layout.Context) layout.Dimensions {
					return th.Stepper(gtx, new(widget.Clickable), new(widget.Clickable), "1", "day")
				},
			} {
				gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(300, 600)}}
				if d := w(gtx); d.Size.Y != tt.control {
					t.Errorf("%s is %d high, want %d", name, d.Size.Y, tt.control)
				}
			}
		})
	}
}

// The names people read, such as "Rounded", work in small letters too. A name
// that rime does not know would set everything to nothing.
func TestNamesWork(t *testing.T) {
	was := picked
	defer func() { picked = was; measure() }()
	look := func() any {
		return [...]any{RadiusC, RadiusM, RadiusL, RadiusX, ControlHeight, RowHeight, SpaceM, Body, paneGap}
	}
	type pick struct{ name, value string }
	set := map[string]func(string){
		"size":    func(s string) { SetSize(Size(s)) },
		"gap":     func(s string) { SetGap(PaneGap(s)) },
		"corners": func(s string) { SetCorners(Corners(s)) },
	}
	picks := map[string][]pick{}
	for i, n := range SizeNames {
		picks["size"] = append(picks["size"], pick{n, string(AllSizes[i])})
	}
	for i, n := range GapNames[1:] { // the first is no name of its own
		picks["gap"] = append(picks["gap"], pick{n, string(AllGaps[i+1])})
	}
	for i, n := range CornerNames {
		picks["corners"] = append(picks["corners"], pick{n, string(AllCorners[i])})
	}
	for of, all := range picks {
		for _, p := range all {
			t.Run(of+" "+p.name, func(t *testing.T) {
				set[of](p.value)
				want := look()
				if set[of](strings.ToLower(p.name)); look() != want {
					t.Errorf("%q gives %v, want %v", strings.ToLower(p.name), look(), want)
				}
				set[of]("")
			})
		}
	}
}
