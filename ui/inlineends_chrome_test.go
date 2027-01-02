//go:build chrome

package ui_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// TestTheBoxOfAnInlineThatEndsInABreakIsChromes asks for the box of a relative inline element, and for the
// one it places by, where it holds breaks or words that wrap. Left out, as ember#1903 says: the lines that
// break in Chrome before its end edge, and an empty element with borders before it in a line of rtl.
func TestTheBoxOfAnInlineThatEndsInABreakIsChromes(t *testing.T) {
	const sheet = `
		body { margin: 0; }
		.page { height: 120px; margin-left: 100px; font: 16px/18px Go; }
		.placing { position: relative; }
		.padded { padding: 0 5px 0 9px; }
		.framed { border: solid; border-width: 0 7px 0 3px; }
		.block { display: inline-block; width: 15px; height: 10px; }
		.tip { position: absolute; inset: 0; }
	`
	d := usual.Document(css.CSS(sheet))
	lines := inlineLines()
	var pages, placings, tips []*ui.Node
	for _, l := range lines {
		tip := html.Div(ui.Class("tip"))
		placing := html.Span(ui.Attr("class", l.own))
		fillInline(placing, l.inside)
		placing.Append(tip)

		page := html.Div(ui.Class("page"), ui.Attr("dir", l.dir), css.Style("width: "+l.width))
		fillInline(page, l.before)
		page.Append(placing)
		fillInline(page, l.after)
		d.Body().Append(page)

		pages = append(pages, page)
		placings = append(placings, placing)
		tips = append(tips, tip)
	}
	size := geom.V2(500, 120*float32(len(pages)))
	found, err := uichrome.Eval(d, size, `return [...document.querySelectorAll(".page")].map(page => {
		const from = page.getBoundingClientRect();
		return [".placing", ".tip"].flatMap(name => {
			const at = page.querySelector(name).getBoundingClientRect();
			return [at.x - from.x, at.y - from.y, at.width, at.height];
		});
	});`)
	require.NoError(t, err)
	var want [][]float32
	require.NoError(t, json.Unmarshal(found, &want))

	d.Layout(size)

	for i, page := range pages {
		from := d.BorderBox(page)
		var got []float32
		for _, n := range []*ui.Node{placings[i], tips[i]} {
			at := d.BorderBox(n)
			got = append(got, at.X-from.X, at.Y-from.Y, at.W, at.H)
		}
		assert.InDeltaSlice(t, want[i], got, 0.7, "%+v: want %v, got %v", lines[i], want[i], got)
	}
}

// inlineLine is a relative inline element in a line: its classes, what it holds, and what stands before and
// after it, each a list of kinds.
type inlineLine struct {
	dir, width, own       string
	before, inside, after string
}

func inlineLines() []inlineLine {
	rounds := [][2]string{{"", ""}, {"block framed", ""}, {"text", "text"}, {"", "text"}, {"text", ""}}
	insides := []string{"br", "text br", "br text", "text br br", "framed br", "5 5", "5 5 5", "text"}

	var all []inlineLine
	for _, width := range []string{"60px", "90px", "200px"} {
		for _, round := range rounds {
			for _, inside := range insides {
				l := inlineLine{width: width, before: round[0], inside: inside, after: round[1]}
				all = append(all, l.ways()...)
			}
		}
	}

	return all
}

// ways are l in both directions, with and without padding, but for what the test leaves out.
func (l inlineLine) ways() []inlineLine {
	var ways []inlineLine
	for _, dir := range []string{"ltr", "rtl"} {
		if dir == "rtl" && strings.Contains(l.before, "framed") {
			continue
		}
		l.dir, l.own = dir, "placing"
		ways = append(ways, l)

		if strings.Contains(l.inside, "br") {
			l.own = "placing padded"
			ways = append(ways, l)
		}
	}

	return ways
}

// fillInline appends to into what each kind of kinds says: words, a break, or an empty element of that class.
func fillInline(into *ui.Node, kinds string) {
	for kind := range strings.FieldsSeq(kinds) {
		switch kind {
		case "text":
			into.Append(html.Span(ui.Text("aaaa ")))
		case "5":
			into.Append(html.Span(ui.Text("aaaaa ")))
		case "br":
			into.Append(html.Br())
		default:
			into.Append(html.Span(ui.Class(kind)))
		}
	}
}
