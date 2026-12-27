package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
)

const clampSheet = `
body {
	margin: 0;
	font: 16px / 20px monospace;
}
.scroller {
	overflow: hidden;
	height: 40px;
	width: 200px;
}
.clamp {
	line-clamp: 2;
	white-space: pre;
}
.webkit {
	display: -webkit-box;
	-webkit-box-orient: vertical;
	-webkit-line-clamp: 2;
	white-space: pre;
}
.short, .tall {
	float: left;
	width: 30px;
	height: 30px;
}
.tall {
	height: 90px;
}
.block {
	height: 50px;
}
.padded {
	padding-bottom: 8px;
}
.sized {
	height: 60px;
}
`

// The heights are Chrome 158's, with its CSSLineClamp feature on (ember#690).
func TestNothingPastALineClampMakesItsScrollerLonger(t *testing.T) {
	said := func(text string) *Node { return Div(Text(text)) }
	short := func() *Node { return Div(Class("short")) }
	tall := func() *Node { return Div(Class("tall")) }

	for name, c := range map[string]struct {
		clamp          *Node
		height, scroll float32
	}{
		"no float":                          {Div(Class("clamp"), Text("1\n2\n3\n4")), 40, 40},
		"a float on a hidden line":          {Div(Class("clamp"), Text("1\n2\n3\n4"), short()), 40, 40},
		"a tall float on a hidden line":     {Div(Class("clamp"), Text("1\n2\n3\n4"), tall()), 40, 40},
		"a float on the last line":          {Div(Class("clamp"), Text("1\n2"), short(), Text("\n3")), 40, 40},
		"a tall float on the first line":    {Div(Class("clamp"), tall(), Text("1\n2\n3")), 40, 40},
		"a tall float, fewer lines":         {Div(Class("clamp"), tall(), Text("1")), 90, 90},
		"a tall float, as many lines":       {Div(Class("clamp"), tall(), Text("1\n2")), 90, 90},
		"a tall float in a paragraph":       {Div(Class("clamp"), Div(tall(), Text("1\n2\n3"))), 40, 40},
		"a tall float before the end":       {Div(Class("clamp"), said("1"), tall(), said("2\n3")), 40, 40},
		"a tall float after the end":        {Div(Class("clamp"), said("1\n2"), tall(), said("3")), 40, 40},
		"a block after the end":             {Div(Class("clamp"), said("1\n2"), Div(Class("block")), said("3")), 40, 40},
		"text after the end":                {Div(Class("clamp"), said("1\n2"), said("3\n4\n5\n6")), 40, 40},
		"padding under a tall float":        {Div(Class("clamp", "padded"), tall(), Text("1\n2\n3")), 48, 48},
		"a height of its own, a tall float": {Div(Class("clamp", "sized"), tall(), Text("1\n2\n3")), 60, 60},
		"-webkit, a float on a hidden line": {Div(Class("webkit"), Text("1\n2\n3\n4"), short()), 40, 40},
		"-webkit, a tall float":             {Div(Class("webkit"), tall(), Text("1\n2\n3")), 40, 40},
	} {
		t.Run(name, func(t *testing.T) {
			scroller := Div(Class("scroller"), c.clamp)
			d := usualDocument(sheetText(clampSheet))
			d.Body().Append(scroller)
			d.Layout(geom.V2(400, 300))

			assert.InDelta(t, c.height, d.tree.Of[c.clamp].Size.Y, 0.01, "the clamp's height")
			assert.InDelta(t, c.scroll, d.tree.Of[scroller].Content.Y, 0.01, "what its scroller scrolls")
		})
	}
}
