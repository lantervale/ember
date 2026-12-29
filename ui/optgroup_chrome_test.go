//go:build chrome

package ui_test

import (
	"encoding/json"
	"runtime"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func groupedSelects() []*ui.Node {
	return []*ui.Node{
		html.Select(html.Option(ui.Text("Sword")),
			html.Optgroup("Magic weapons, a label wider than any option",
				html.Option(ui.Text("Wand")), html.Option(ui.Text("Staff")))),
		html.Select(html.Option(ui.Text("Sword")), html.Optgroup("M", html.Option(ui.Text("Wand")))),
		html.Select(html.Option(ui.Text("Sword"))),
		html.Select(html.Optgroup("Cursed", ui.Disabled(), html.Option(ui.Text("Skull")), html.Option(ui.Text("Bone"))),
			html.Option(ui.Text("Bow"))),
		html.Select(
			html.Option(ui.Text("Sword")),
			html.Optgroup("Empty"),
			html.Optgroup("Long", html.Option(ui.Text("Wandwandwand"))),
		),
		html.Select(css.Style("font-size: 20px"), html.Optgroup("", html.Option(ui.Text("Aa"))), html.Option(ui.Text("Bb"))),
		html.Select(ui.Attr("required", ""), html.Optgroup("G", html.Option(ui.Value(""), ui.Text("none")))),
		html.Select(ui.Placeholder("Pick one"), html.Optgroup("Ranged", html.Option(ui.Text("Bow")))),
		html.Select(html.Optgroup("Empty"), html.Optgroup("Long", html.Option(ui.Text("Bone flail of the crypt")))),
		html.Select(ui.Attr("required", ""), html.Option(ui.Value(""), ui.Text("none")),
			html.Optgroup("G", html.Option(ui.Text("a")))),
	}
}

// TestASelectWithOptgroupsIsAsWideAsChromes: its width counts its
// options, those of a group behind four spaces, never the labels.
func TestASelectWithOptgroupsIsAsWideAsChromes(t *testing.T) {
	d := usual.Document()
	d.Body().Append(groupedSelects()...)
	// Chrome on Linux makes a select of the system font a point shorter
	// (21 for ui's and macOS's 22), the rows below it two higher.
	within := float32(uichrome.Tolerance)
	if runtime.GOOS != "darwin" {
		within = 2
	}
	r := uichrome.MatchWithin(t, d, geom.V2(640, 200), within)
	t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
}

// TestOptgroupsChooseAndDisableAsChromes: a select's options run across
// its groups as selectedIndex counts them, the first enabled one chosen
// where none is selected; a disabled optgroup and its options match
// :disabled, an enabled one :enabled; a required select's empty first
// option is a placeholder only outside any group.
func TestOptgroupsChooseAndDisableAsChromes(t *testing.T) {
	d := usual.Document()
	sels := groupedSelects()
	d.Body().Append(sels...)
	raw, err := uichrome.Eval(d, geom.V2(640, 200), `const sels = [...document.querySelectorAll("select")];
const items = [...document.querySelectorAll("optgroup, option:not([data-ember-implied])")];
return {
	index: sels.map(s => {
		const c = s.cloneNode(true);
		c.querySelectorAll("[selected]").forEach(o => o.removeAttribute("selected"));
		return c.selectedIndex;
	}),
	value: sels.map(s => s.value),
	count: sels.map(s => s.options.length),
	valid: sels.map(s => s.validity.valid),
	disabled: items.map(e => e.matches(":disabled")),
	enabled: items.map(e => e.matches(":enabled")),
};`)
	if err != nil {
		t.Fatal(err)
	}
	var want struct {
		Index    []int    `json:"index"`
		Count    []int    `json:"count"`
		Value    []string `json:"value"`
		Valid    []bool   `json:"valid"`
		Disabled []bool   `json:"disabled"`
		Enabled  []bool   `json:"enabled"`
	}
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	d.Layout(geom.V2(640, 200))
	for i, s := range sels {
		if _, ok := s.Attr("placeholder"); ok {
			// ui's own: the page holds an option standing for it.
			continue
		}
		if got := d.Selected(s); got != want.Index[i] {
			t.Errorf("select %d: ui chooses %d, Chrome %d", i, got, want.Index[i])
		}
		if got := d.Value(s); got != want.Value[i] {
			t.Errorf("select %d: ui's value %q, Chrome's %q", i, got, want.Value[i])
		}
		if got := len(dom.Options(s)); got != want.Count[i] {
			t.Errorf("select %d: ui has %d options, Chrome %d", i, got, want.Count[i])
		}
		if got := d.Valid(s); got != want.Valid[i] {
			t.Errorf("select %d: ui valid %v, Chrome %v", i, got, want.Valid[i])
		}
	}
	enabled, err := css.ParseSelectors(":enabled")
	if err != nil {
		t.Fatal(err)
	}
	k := 0
	dom.Walk(d.Body(), func(n *ui.Node) bool {
		if dom.TagOf(n) != dom.Optgroup && dom.TagOf(n) != dom.Option {
			return true
		}
		if got := dom.StateOf(n).Has(dom.Disabled); got != want.Disabled[k] {
			t.Errorf("%s %d: ui :disabled %v, Chrome %v", dom.TagOf(n), k, got, want.Disabled[k])
		}
		if got := enabled[0].Matches(n); got != want.Enabled[k] {
			t.Errorf("%s %d: ui :enabled %v, Chrome %v", dom.TagOf(n), k, got, want.Enabled[k])
		}
		k++
		return true
	})
}
