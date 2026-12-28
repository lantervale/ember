//go:build chrome

package ui_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

const snapFollowSheet = `
body { margin: 0; }
.s { overflow: hidden; position: relative; width: 300px; height: 200px; }
.space { position: absolute; width: 3000px; height: 3000px; }
.t { position: absolute; width: 50px; height: 50px; scroll-snap-align: start; }
`

// snapFollowCase is a scroller of three areas, a, b and c, c inside b where
// nested, scrolled to at once focus and target, "" for none, are set. Then
// moved goes 7 points down and right.
type snapFollowCase struct {
	name          string
	kind          string
	a, b, c       string
	nested        bool
	focus, target string
	to            geom.Vec2
	moved         string
}

// snapFollowCases are run by both browsers.
func snapFollowCases() []snapFollowCase {
	const (
		left   = "top: 300px; left: 0"
		middle = "top: 300px; left: 60px"
		right  = "top: 300px; left: 120px"
		big    = "top: 300px; left: 60px; width: 200px; height: 100px"
		inside = "top: 0; left: 0"
		yOnly  = "; scroll-snap-align: start none"
	)
	down := geom.V2(0, 300)
	var out []snapFollowCase
	for _, moved := range []string{"a", "b", "c"} {
		for _, c := range []snapFollowCase{
			{name: "the first", a: left, b: middle, c: right, to: down},
			{name: "the focused", a: left, b: middle, c: right, focus: "b", to: down},
			{name: "the target", a: left, b: middle, c: right, target: "c", to: down},
			{name: "the focused before the target", a: left, b: middle, c: right, focus: "b", target: "c", to: down},
			{name: "the focused out of view", a: left, b: "top: 300px; left: 700px", c: right, focus: "b", to: down},
			{name: "the first, not the nested", a: left, b: big, c: inside, nested: true, to: down},
			{name: "the innermost holding the focus", a: left, b: big, c: inside, nested: true, focus: "c", to: down},
			{name: "the focused holding another", a: left, b: big, c: inside, nested: true, focus: "b", to: down},
			{name: "the innermost in the first", a: "top: 900px", b: big, c: inside, nested: true, to: down},
			{name: "the one aligned on both axes", kind: "both", a: "top: 300px; left: 320px" + yOnly,
				b: "top: 300px; left: 300px", c: "top: 900px; left: 900px", to: geom.V2(300, 300)},
			{name: "the focused before the one on both", kind: "both", a: "top: 300px; left: 320px" + yOnly,
				b: "top: 300px; left: 300px", c: "top: 900px; left: 900px", focus: "a", to: geom.V2(300, 300)},
		} {
			c.moved = moved
			out = append(out, c)
		}
	}

	return out
}

func (c snapFollowCase) scroller() (*ui.Node, map[string]*ui.Node) {
	kind := c.kind
	if kind == "" {
		kind = "y"
	}

	areas := map[string]*ui.Node{}
	for id, style := range map[string]string{"a": c.a, "b": c.b, "c": c.c} {
		areas[id] = html.Div(ui.Class("t", id), css.Style(style))
		areas[id].SetAttr("tabindex", "-1")
	}

	s := html.Div(ui.Class("s"), css.Style("scroll-snap-type: "+kind+" mandatory"),
		html.Div(ui.Class("space")), html.Div(ui.Class("t"), css.Style("top: 0; left: 0")), areas["a"], areas["b"])
	if c.nested {
		areas["b"].Append(areas["c"])
	} else {
		s.Append(areas["c"])
	}

	return s, areas
}

// TestAScrollerLaidOutAgainFollowsTheAreaChromeFollows snaps each scroller where areas line
// up alike, moves one of them and asks where the scroller went.
func TestAScrollerLaidOutAgainFollowsTheAreaChromeFollows(t *testing.T) {
	cases := snapFollowCases()
	d := usual.Document(css.CSS(snapFollowSheet))
	var scrollers []*ui.Node
	var areas []map[string]*ui.Node
	for i, c := range cases {
		s, in := c.scroller()
		for id, n := range in {
			n.SetAttr("id", fmt.Sprint(id, i))
		}
		scrollers, areas = append(scrollers, s), append(areas, in)
		d.Body().Append(s)
	}

	var script strings.Builder
	script.WriteString(`const s = [...document.querySelectorAll(".s")], out = [];
const wait = () => new Promise(r => setTimeout(r, 60));
const at = el => [el.scrollLeft, el.scrollTop];
`)
	for i, c := range cases {
		if c.target != "" {
			fmt.Fprintf(&script, "location.hash = '%s%d'; await wait();\n", c.target, i)
		}
		if c.focus != "" {
			fmt.Fprintf(&script, "document.getElementById('%s%d').focus({preventScroll: true});\n", c.focus, i)
		}
		fmt.Fprintf(&script, `{ const el = s[%d]; el.scrollTo(0, 0); el.scrollTo(%g, %g); const was = at(el);
const m = document.getElementById('%s%d'), st = getComputedStyle(m);
m.style.left = parseFloat(st.left) + 7 + 'px'; m.style.top = parseFloat(st.top) + 7 + 'px';
out.push([...was, ...at(el)]); document.activeElement.blur(); location.hash = 'none'; await wait(); }
`, i, c.to.X, c.to.Y, c.moved, i)
	}
	script.WriteString("return out;")

	size := geom.V2(400, 600)
	raw, err := uichrome.Eval(d, size, script.String())
	require.NoError(t, err)
	var want [][4]float32
	require.NoError(t, json.Unmarshal(raw, &want))
	require.Len(t, want, len(cases))

	win := platform.NewWindow(platform.Size(int(size.X), int(size.Y)))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	for i, c := range cases {
		s := scrollers[i]
		d.SetTarget(areas[i][c.target])
		if c.focus != "" {
			d.Focus(areas[i][c.focus])
			w.RunFrames(2)
			require.True(t, d.Focused(areas[i][c.focus]), c.name)
		}
		d.SetScroll(s, geom.Vec2{})
		d.SetScroll(s, c.to)
		w.RunFrames(2)
		was := d.Scroll(s)

		m := areas[i][c.moved]
		style, _ := m.Attr("style")
		at := d.BorderBox(m)
		from := d.BorderBox(m.Parent())
		if m.Parent() == s {
			from.X -= was.X
			from.Y -= was.Y
		}
		m.SetAttr("style", fmt.Sprintf("%s; left: %gpx; top: %gpx", style, at.X-from.X+7, at.Y-from.Y+7))
		w.RunFrames(2)
		now := d.Scroll(s)
		assert.Equal(t, want[i], [4]float32{was.X, was.Y, now.X, now.Y}, "%s, %s moved", c.name, c.moved)

		d.Blur()
		d.SetTarget(nil)
	}
	assert.Empty(t, d.Warnings())
}

// TestAreasNoLongerSeenTogetherKeepTheOneChromeKeeps has a scroller snapped
// across to b and down to a, and moves a out of the view of b.
func TestAreasNoLongerSeenTogetherKeepTheOneChromeKeeps(t *testing.T) {
	cases := []struct{ mode, focus, target string }{
		{}, {focus: "a"}, {focus: "b"}, {target: "a"}, {target: "b"}, {target: "b", focus: "a"},
		{mode: "vertical-lr"}, {mode: "vertical-lr", focus: "a"}, {mode: "vertical-lr", target: "a"},
	}
	d := usual.Document(css.CSS(snapFollowSheet + ".s { scroll-snap-type: both mandatory; }"))
	var areas []map[string]*ui.Node
	for i, c := range cases {
		a := html.Div(ui.Class("t"), ui.ID(fmt.Sprint("a", i)), css.Style("left: 150px; top: 0"))
		b := html.Div(ui.Class("t"), ui.ID(fmt.Sprint("b", i)), css.Style("left: 0; top: 150px"))
		a.SetAttr("tabindex", "-1")
		b.SetAttr("tabindex", "-1")
		areas = append(areas, map[string]*ui.Node{"a": a, "b": b})

		s := html.Div(ui.Class("s"), html.Div(ui.Class("space")), a, b)
		if c.mode != "" {
			s.SetAttr("style", "writing-mode: "+c.mode)
		}
		d.Body().Append(s)
	}

	var script strings.Builder
	script.WriteString(`const s = [...document.querySelectorAll(".s")], out = [];
const wait = () => new Promise(r => setTimeout(r, 60));
`)
	for i, c := range cases {
		if c.target != "" {
			fmt.Fprintf(&script, "location.hash = '%s%d'; await wait();\n", c.target, i)
		}
		fmt.Fprintf(&script, "s[%d].scrollTo(0, 0);\n", i)
		if c.focus != "" {
			fmt.Fprintf(&script, "document.getElementById('%s%d').focus({preventScroll: true});\n", c.focus, i)
		}
		fmt.Fprintf(&script, `{ const el = s[%d]; const was = [el.scrollLeft, el.scrollTop];
document.getElementById('a%d').style.left = '400px';
out.push([...was, el.scrollLeft, el.scrollTop]); document.activeElement.blur(); location.hash = 'none'; await wait(); }
`, i, i)
	}
	script.WriteString("return out;")

	size := geom.V2(400, 600)
	raw, err := uichrome.Eval(d, size, script.String())
	require.NoError(t, err)
	var want [][4]float32
	require.NoError(t, json.Unmarshal(raw, &want))
	require.Len(t, want, len(cases))

	win := platform.NewWindow(platform.Size(int(size.X), int(size.Y)))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(2)
	for i, c := range cases {
		s := areas[i]["a"].Parent()
		d.SetTarget(areas[i][c.target])
		if c.focus != "" {
			d.Focus(areas[i][c.focus])
		}
		w.RunFrames(2)
		was := d.Scroll(s)

		areas[i]["a"].SetAttr("style", "left: 400px; top: 0")
		w.RunFrames(2)
		now := d.Scroll(s)
		assert.Equal(t, want[i], [4]float32{was.X, was.Y, now.X, now.Y}, "%+v", c)

		d.Blur()
		d.SetTarget(nil)
	}
	assert.Empty(t, d.Warnings())
}

// TestAnAreaBiggerThanTheViewIsHeldWhereChromeHoldsIt has b, 400 tall and
// end-aligned in a view 200 tall, inside a, start-aligned at its top.
func TestAnAreaBiggerThanTheViewIsHeldWhereChromeHoldsIt(t *testing.T) {
	cases := []struct {
		name   string
		alone  bool
		scroll float32
		moves  [2]float32
	}{
		{"at both tops", false, 300, [2]float32{300, 340}},
		{"b alone, at its top", true, 300, [2]float32{300, 340}},
		{"b alone, inside it", true, 400, [2]float32{340, 420}},
		{"inside b", false, 400, [2]float32{340, 280}},
		{"b alone, at its end", true, 500, [2]float32{310, 200}},
	}
	d := usual.Document(css.CSS(snapFollowSheet + ".s { scroll-snap-type: y mandatory; }"))
	var outer []*ui.Node
	for i, c := range cases {
		b := html.Div(ui.Class("t"), css.Style("left: 0; top: 0; height: 400px; scroll-snap-align: end"))
		align := "start"
		if c.alone {
			align = "none"
		}
		place := css.Style("left: 0; top: 300px; scroll-snap-align: " + align)
		a := html.Div(ui.Class("t"), ui.ID(fmt.Sprint("a", i)), place, b)
		outer = append(outer, a)
		d.Body().Append(html.Div(ui.Class("s"), html.Div(ui.Class("space")), a))
	}

	var script strings.Builder
	script.WriteString(`const s = [...document.querySelectorAll(".s")], out = [];
`)
	for i, c := range cases {
		fmt.Fprintf(&script, `{ const el = s[%d], a = document.getElementById("a%d");
el.scrollTo(0, 0); el.scrollTo(0, %v); const got = [el.scrollTop];
for (const top of [%v, %v]) { a.style.top = top + "px"; got.push(el.scrollTop); }
out.push(got); }
`, i, i, c.scroll, c.moves[0], c.moves[1])
	}
	script.WriteString("return out;")

	size := geom.V2(400, 600)
	raw, err := uichrome.Eval(d, size, script.String())
	require.NoError(t, err)
	var want [][3]float32
	require.NoError(t, json.Unmarshal(raw, &want))
	require.Len(t, want, len(cases))

	d.Layout(size)
	for i, c := range cases {
		s := outer[i].Parent()
		d.SetScroll(s, geom.V2(0, c.scroll))
		got := [3]float32{d.Scroll(s).Y}
		for k, top := range c.moves {
			align := "start"
			if c.alone {
				align = "none"
			}
			outer[i].SetAttr("style", fmt.Sprintf("left: 0; top: %vpx; scroll-snap-align: %s", top, align))
			d.Layout(size)
			got[k+1] = d.Scroll(s).Y
		}
		assert.Equal(t, want[i], got, c.name)
	}
	assert.Empty(t, d.Warnings())
}
