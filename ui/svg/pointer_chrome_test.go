//go:build chrome

package svg_test

import (
	"encoding/json"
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

// TestThePointerFindsTheShapesChromeFinds asks both for the element at each fourth point of a page
// of svgs: moved, padded, scaled and turned, with a view box and without, shapes of each kind.
func TestThePointerFindsTheShapesChromeFinds(t *testing.T) {
	d := usual.Document(css.CSS(`
		body { margin: 0; }
		div { display: flex; }
		svg { width: 90px; height: 90px; margin: 5px; background: #eee; }
		.padded { padding: 7px 3px 0 11px; border: 2px solid; }
		.turned { transform: rotate(25deg) scale(0.8); }
		.clear { fill: none; stroke: black; stroke-width: 6px; }
		.off { pointer-events: none; }
	`))
	ids := 0
	named := func(name string, attributes ...string) *ui.Node {
		n := ofSVG(name, attributes...)
		if n.ID() == "" {
			ids++
			n.SetAttr("id", name+string(rune('a'+ids/26))+string(rune('a'+ids%26)))
		}

		return n
	}
	with := func(n *ui.Node, held ...*ui.Node) *ui.Node {
		n.Append(held...)

		return n
	}
	picture := func(class, box string) *ui.Node {
		return with(named("svg", "class", class, "viewBox", box),
			with(named("defs"),
				with(named("clipPath", "id", class+"clip"), named("circle", "cx", "70", "cy", "20", "r", "12")),
				with(named("symbol", "id", class+"mark", "viewBox", "0 0 10 10"), named("path", "d", "M0 0h10L5 10z"))),
			with(named("g", "transform", "translate(4 2) skewX(10)"),
				named("rect", "x", "2", "y", "5", "width", "24", "height", "20", "rx", "8"),
				named("circle", "class", "clear", "cx", "42", "cy", "15", "r", "10"),
				named("rect", "class", "off", "x", "2", "y", "30", "width", "10", "height", "10")),
			named("rect", "x", "55", "y", "5", "width", "35", "height", "30", "clip-path", "url(#"+class+"clip)"),
			named("path", "d", "M5 55c20-30 30 30 50 0z", "fill", "teal", "opacity", "0"),
			named("path", "class", "clear", "d", "M60 45l25 25M60 70h20", "stroke-linecap", "round"),
			named("path", "d", "M5 65h40v30h-40z M15 72h20v15h-20z", "fill-rule", "evenodd"),
			named("use", "href", "#"+class+"mark", "x", "60", "y", "75", "width", "20", "height", "20"),
			with(named("svg", "x", "80", "y", "78", "width", "18", "height", "18"),
				named("ellipse", "cx", "5", "cy", "9", "rx", "9", "ry", "5")),
		)
	}
	d.Body().Append(
		html.Div(picture("plain", "0 0 100 100"), picture("padded", "0 0 100 100"), picture("turned", "0 0 100 100")),
		html.Div(picture("wide", "0 0 200 100"), picture("moved", "-10 20 80 60")),
	)
	size := geom.V2(400, 240)

	raw, err := uichrome.Eval(d, size, `const found = [];
		for (let y = 0.5; y < 210; y += 2) for (let x = 0.5; x < 330; x += 2) {
			const e = document.elementFromPoint(x, y);
			found.push(e ? e.id || e.tagName.toLowerCase() : "");
		}
		return found;`)
	require.NoError(t, err)
	var want []string
	require.NoError(t, json.Unmarshal(raw, &want))

	d.Layout(size)

	at, differ, shapes := 0, 0, 0
	examples := map[string]int{}
	for y := float32(0.5); y < 210; y += 2 {
		for x := float32(0.5); x < 330; x += 2 {
			n := d.ElementAt(geom.V2(x, y))
			got := ""
			if n != nil {
				if got = n.ID(); got == "" {
					got = n.TagName()
				}
			}
			if got != want[at] && want[at] != "html" {
				differ++
				examples["Chrome "+want[at]+", ember "+got]++
			}
			if n != nil && n.TagName() != "svg" && n.TagName() != "div" && n.TagName() != "body" {
				shapes++
			}
			at++
		}
	}
	require.Equal(t, len(want), at)
	assert.Positive(t, shapes)
	// Points that lie on a curve or at the end of a stroke fall on either side.
	assert.LessOrEqual(t, differ, 10, "%v", examples)
	t.Logf("%d points, %d on shapes, %d differ", at, shapes, differ)
}
