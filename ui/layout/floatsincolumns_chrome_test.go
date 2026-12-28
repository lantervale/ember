//go:build chrome

package layout_test

import (
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// TestLinesBelowAFloatInColumnsMatchChrome holds columns of blocks whose lines stand below
// a float, or beside it, to Chrome's.
func TestLinesBelowAFloatInColumnsMatchChrome(t *testing.T) {
	block := func(style string, args ...ui.Arg) *ui.Node {
		return html.Div(append([]ui.Arg{css.Style(style)}, args...)...)
	}
	const (
		font  = "font: 16px/18px sans-serif; "
		two   = font + "columns: 2; column-gap: 16px; width: 384px"
		three = font + "columns: 3; column-gap: 10px; width: 320px"
		ten   = "one two three four five six seven eight nine ten"
	)
	filled := func() *ui.Node { return block("height: 36px; width: 184px", ui.Text("some words")) }
	cases := map[string]*ui.Node{
		"below a float": block(two, block("", block("float: left", filled()), block("", ui.Text("x")))),
		"below a float of a float": block(two,
			block("float: left", block("float: left", filled()), block("", ui.Text("x")))),
		"below a float of a flow root": block(two,
			block("display: flow-root", block("float: left; height: 36px; width: 184px"), block("", ui.Text("x")))),
		"several lines below": block(two, block("float: left; width: 100px",
			block("float: left; height: 40px; width: 100px"), block("", ui.Text(ten)))),
		"many lines below": block(two,
			block("", block("float: left; height: 40px; width: 184px"), ui.Text(ten+" "+ten+" "+ten+" "+ten))),
		"two lines below": block(two,
			block("", block("float: left; height: 40px; width: 184px"), ui.Text(ten))),
		"three lines, a short float": block(two,
			block("", block("float: left; height: 10px; width: 184px"), ui.Text(ten+" "+ten))),
		"below a float of words": block(two,
			block("", block("float: left; width: 184px", ui.Text(ten+" "+ten)), ui.Text(ten))),
		"below it by clear": block(two,
			block("", block("float: left; height: 50px; width: 60px"), block("clear: left", ui.Text(ten)))),
		"in three columns": block(three,
			block("", block("float: left; height: 70px; width: 100px"), ui.Text(ten))),
		"beside a float": block(two,
			block("", block("float: left; height: 36px; width: 60px"), block("", ui.Text(ten)))),
		"beside a float of a float": block(two,
			block("float: left", block("float: left; height: 36px; width: 60px"), block("", ui.Text(ten)))),
		"no float": block(two, block("", block("height: 36px"), block("", ui.Text("x")))),
	}
	for name, n := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, page(n), geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
		})
	}
}
