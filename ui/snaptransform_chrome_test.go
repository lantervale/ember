//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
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

// snapTransformSheet has one area to a scroller, 200×200 in a 2000×2000
// content, laid out at 50, 60.
const snapTransformSheet = `
body { margin: 0; display: flex; flex-wrap: wrap; }
.s { overflow: hidden; scroll-snap-type: both mandatory; width: 300px; height: 300px; position: relative; }
.space { position: absolute; width: 2000px; height: 2000px; }
.area { position: absolute; left: 50px; top: 60px; width: 200px; height: 200px; scroll-snap-align: start; }
.s:not(.cut) .round { position: absolute; width: 1000px; height: 1000px; }
.cut { scroll-snap-type: x mandatory; height: 100px; columns: 3; column-gap: 0; column-fill: auto; }
.cut .area { position: static; width: auto; }
.before, .after { height: 300px; }
.s[dir=rtl] .area { left: auto; right: 50px; }
`

// snapTransformCases are the styles of the area, and of the box round it
// where it has one.
//
//nolint:gochecknoglobals // the cases both browsers run
var snapTransformCases = []struct {
	area, round string
	rtl, cut    bool
}{
	{area: "transform: translate(300px, 400px)"},
	{area: "transform: translate(300px, 400px); scroll-snap-align: end"},
	{area: "transform: translate(300px, 400px); scroll-snap-align: center"},
	{area: "transform: translate(-100px, -100px)"},
	{area: "translate: 300px 400px"},
	{area: "left: 500px; top: 500px; scale: 0.5"},
	{area: "left: 500px; top: 500px; scale: 0.5; scroll-snap-align: end; scroll-margin: 10px"},
	{area: "left: 500px; top: 500px; rotate: 45deg"},
	{area: "left: 500px; top: 500px; transform: rotate(30deg) scale(0.5); transform-origin: 0 0; scroll-margin: 7px"},
	{area: "left: 500px; top: 500px; scale: 3"},
	{area: "", round: "transform: translate(300px, 400px)"},
	{area: "rotate: 20deg", round: "left: 400px; top: 400px; transform: scale(1.5) rotate(10deg)"},
	{area: "transform: translate(-300px, 400px)", rtl: true},
	{area: "height: 50px; rotate: 90deg", round: "height: 200px; transform: scale(0.5)", cut: true},
}

// TestSnapAreasUnderATransformLandWhereChromes scrolls each scroller to 10,
// 10, then clears the transforms alone, which snaps again.
func TestSnapAreasUnderATransformLandWhereChromes(t *testing.T) {
	d := usual.Document(css.CSS(snapTransformSheet))
	var scrollers, turned []*ui.Node
	for _, c := range snapTransformCases {
		area := html.Div(ui.Class("area"), css.Style(c.area))
		inside := area
		if c.round != "" {
			inside = html.Div(ui.Class("round"), css.Style(c.round), area)
		}

		s := html.Div(ui.Class("s"), html.Div(ui.Class("space")), inside)
		if c.cut {
			s = html.Div(ui.Class("s", "cut"), html.Div(ui.Class("before")), inside, html.Div(ui.Class("after")))
		}
		if c.rtl {
			s.SetAttr("dir", "rtl")
		}
		scrollers, turned = append(scrollers, s), append(turned, inside)
		d.Body().Append(s)
	}

	const moved = "transform: translate(120px, 130px)"
	size := geom.V2(1000, 1600)
	raw, err := uichrome.Eval(d, size, strings.ReplaceAll(`
const s = [...document.querySelectorAll(".s")];
const at = () => s.map(el => [el.scrollLeft, el.scrollTop]);
const wait = () => new Promise(r => setTimeout(r, 150));
const out = [at()];
for (const el of s) el.scrollTo(el.dir === "rtl" ? -10 : 10, 10);
await wait();
out.push(at());
for (const el of s) el.children[1].style.cssText += ";MOVED";
await wait();
out.push(at());
return out;`, "MOVED", moved))
	require.NoError(t, err)
	var want [][][2]float32
	require.NoError(t, json.Unmarshal(raw, &want))

	var got [][]geom.Vec2
	note := func() {
		d.Layout(size)
		var at []geom.Vec2
		for _, s := range scrollers {
			at = append(at, d.Scroll(s))
		}
		got = append(got, at)
	}
	note()
	for i, s := range scrollers {
		to := geom.V2(10, 10)
		if snapTransformCases[i].rtl {
			to.X = -10
		}
		d.SetScroll(s, to)
	}
	note()
	for i, n := range turned {
		c := snapTransformCases[i]
		was := c.area
		if c.round != "" {
			was = c.round
		}
		n.SetAttr("style", was+";"+moved)
	}
	note()

	require.Len(t, want, len(got))
	for step, name := range []string{"laid out", "scrolled", "moved"} {
		for i := range snapTransformCases {
			what := fmt.Sprintf("%s: case %d %+v", name, i, snapTransformCases[i])
			assert.InDelta(t, want[step][i][0], got[step][i].X, 0.5, "%s: x", what)
			assert.InDelta(t, want[step][i][1], got[step][i].Y, 0.5, "%s: y", what)
		}
	}
	assert.Empty(t, d.Warnings())
}
