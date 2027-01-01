//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestAMarkersCursorAndTransitionsAsInChrome has a list item's ::marker
// transition halfway (a negative delay of half its length) and asks
// Chrome and ui for its colour, its size and its cursor, and for the
// element over its bullet.
func TestAMarkersCursorAndTransitionsAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
li::marker { color: #000; font-size: 10px; cursor: pointer;
	transition: color 1000s linear -500s, font-size 1000s linear -500s; }
li.on::marker { color: #fff; font-size: 20px; }
li { cursor: default; }
`))
	item := html.Li(ui.Text("item"))
	d.Body().Append(html.Ul(item))
	d.Layout(geom.V2(800, 600))
	raw, err := uichrome.Eval(d, geom.V2(800, 600), `
const li = document.querySelector("li");
const r = li.getBoundingClientRect();
const at = document.elementFromPoint(r.left - 12, r.top + 11);
li.classList.add("on");
const s = getComputedStyle(li, "::marker");
return [s.color, s.fontSize, s.cursor, at.tagName.toLowerCase(), r.left, r.top + 11];`)
	if err != nil {
		t.Fatal(err)
	}
	var want []any
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	left, _ := want[4].(float64)
	top, _ := want[5].(float64)
	at := d.ElementAt(geom.V2(float32(left)-12, float32(top)))
	item.AddClass("on")
	w.RunFrames(1)
	data := dom.Data(item)
	g := data.MarkerNode()
	if g == nil {
		t.Fatal("no ::marker node")
	}
	marker := data.Marker()
	got := []string{
		rgb(dom.Data(g).Shown.Color),
		fmt.Sprintf("%gpx", marker.Font.Size),
		string(marker.Cursor),
		dom.TagOf(at).String(),
	}
	for i, name := range []string{"color", "font-size", "cursor", "element over the bullet"} {
		if !same(name, got[i], fmt.Sprint(want[i])) {
			t.Errorf("%s: ui %q, Chrome %q", name, got[i], want[i])
		}
	}
}

// TestAMarkerFollowsItsItemsColourTransitionAsInChrome has list items
// transition their colour halfway while a rule styles their ::marker
// without a colour of its own, and once with one, and asks Chrome and ui
// for each marker's colour.
func TestAMarkerFollowsItsItemsColourTransitionAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
li { color: #000; transition: color 1000s linear -500s; }
li.on { color: #fff; }
li::marker { font-size: 20px; }
.own::marker { color: #08f; }
.inherit::marker { color: inherit; }
`))
	items := []*ui.Node{html.Li(ui.Text("a")), html.Li(ui.Class("own"), ui.Text("b")),
		html.Li(ui.Class("inherit"), ui.Text("c"))}
	d.Body().Append(html.Ul(items[0], items[1], items[2]))
	d.Layout(geom.V2(800, 600))
	raw, err := uichrome.Eval(d, geom.V2(800, 600), `
const lis = [...document.querySelectorAll("li")];
lis.forEach(li => li.classList.add("on"));
return lis.map(li => getComputedStyle(li, "::marker").color);`)
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	win := platform.NewWindow(platform.Size(800, 600))
	win.Add(d)
	w := ember.New().AddEntities(win)
	w.RunFrames(1)
	for _, li := range items {
		li.AddClass("on")
	}
	w.RunFrames(1)
	for i, li := range items {
		g := dom.Data(li).MarkerNode()
		if g == nil {
			t.Fatalf("%d: no ::marker node", i)
		}
		if got := rgb(dom.Data(g).Shown.Color); !same("color", got, want[i]) {
			t.Errorf("%d: ui %q, Chrome %q", i, got, want[i])
		}
	}
}
