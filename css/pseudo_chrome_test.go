//go:build chrome

package css_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

func TestChromeReadsThePseudoElementsOfTheTable(t *testing.T) {
	table := css.PseudoElements()
	var sels []string
	for _, pe := range table {
		sels = append(sels, pe.Selector)
	}
	// Names beside the table's, to see Chrome refuse what the table leaves out.
	sels = append(sels, "::cue-region", "::nope", "::interest-hint", "::-moz-selection")
	names, _ := json.Marshal(sels)
	var got map[string]bool
	ask(t, geom.V2(400, 300), fmt.Sprintf(
		`return Object.fromEntries(%s.map(s => [s, CSS.supports("selector(" + s + ")")]));`, names), &got)
	for _, pe := range table {
		if !got[pe.Selector] {
			t.Errorf("Chrome doesn't read %s, which the table lists", pe.Selector)
		}
		_, err := css.ParseSelectors("div" + pe.Selector)
		if (err != nil) != pe.Refused {
			t.Errorf("div%s: %v, refused in the table: %v", pe.Selector, err, pe.Refused)
		}
	}
	for _, s := range sels[len(table):] {
		if got[s] {
			t.Errorf("Chrome reads %s, which the table leaves out", s)
		}
		if _, err := css.ParseSelectors("div" + s); err == nil {
			t.Errorf("div%s: ui reads what Chrome doesn't", s)
		}
	}
}

// Where a pseudo-element may stand in a selector, as Chrome has it, the
// pseudo-classes of a pseudo-element among them.
func TestPseudoElementsStandWhereChromeTakesThem(t *testing.T) {
	sels := []string{"div::before", "div:before", "div:after", "div::BEFORE", "::before", "*::after",
		"div:hover::before", "ul li:nth-child(2)::before", "div > p::after", "li::marker", "div.a#b::before",
		"div::before:hover", "div::before:not(.x)", "div::before.x", "div::before span", "div::before > span",
		"div :: before", "div::after::before", "li::marker::before", "div::before:first-child", "div:marker",
		"div:placeholder", "div:selection", "div:backdrop", "div::before::before", "input::placeholder:hover",
		"div::marker:hover", "div::before:active",
		"div::before::marker", "div::after::marker", "div::selection:window-inactive", "::selection:window-inactive",
		"div::selection:WINDOW-INACTIVE", "div::before:window-inactive", "div:window-inactive",
		"div::selection:window-inactive:hover", "div::selection::window-inactive"}
	names, _ := json.Marshal(sels)
	var got map[string]bool
	ask(t, geom.V2(400, 300), fmt.Sprintf(
		`return Object.fromEntries(%s.map(s => [s, CSS.supports("selector(" + s + ")")]));`, names), &got)
	for _, s := range sels {
		_, err := css.ParseSelectors(s)
		ours := err == nil
		want := got[s]
		if ours != want {
			t.Errorf("%s: ui reads it: %v (%v), Chrome: %v", s, ours, err, got[s])
		}
	}
}

func TestPseudoElementStylesMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { color: #123456; font-size: 20px; }
.card { color: #a00; position: relative; letter-spacing: 1px; word-spacing: 3px; }
.card::before { content: "a"; font-size: 150%; font-weight: 700; padding-left: 0.5em; background-color: #0a0; }
.card::after { content: ""; position: absolute; display: inline; opacity: 0.5; margin-top: 2em; color: #00a; }
.card:first-child::before { font-style: italic; }
.row { display: flex; }
.row::before { content: "x"; }
.row::after { content: "y"; display: inline-flex; float: left; }
p, p::before { color: #0aa; content: "both"; }
p::after { content: none; color: #f00; }
ol { color: #333; }
li::marker { color: #b0b; font-size: 12px; font-weight: 700; letter-spacing: 2px; word-spacing: 0.5em;
  padding-left: 9px; background-color: #ff0; }
li.plain { font-style: italic; }
.over::before { content: "1"; color: #111; }
#over.over::before { color: #222; }
div.over::before { color: #333 !important; }
`))
	d.Body().Append(
		html.Div(ui.Class("card"), ui.Text("one")), html.Div(ui.Class("card"), ui.Text("two")),
		html.Div(ui.Class("row"), ui.Text("row")), html.P(ui.Text("p")),
		html.Ol(html.Li(ui.Text("styled")), html.Li(ui.Class("plain"), ui.Text("too"))),
		html.Div(ui.ID("over"), ui.Class("over"), ui.Text("over")),
	)
	props := []string{"color", "font-size", "font-weight", "font-style", "letter-spacing", "word-spacing", "display",
		"position", "padding-left", "margin-top", "opacity", "background-color"}
	markerProps := []string{"color", "font-size", "font-weight", "font-style", "letter-spacing", "word-spacing"}
	names, _ := json.Marshal(props)
	raw, err := uichrome.Eval(d, geom.V2(800, 600), fmt.Sprintf(`
return Array.from(document.body.querySelectorAll("*")).map(e => Object.fromEntries(
	["::before", "::after", "::marker"].map(pe => {
		const s = getComputedStyle(e, pe);
		return [pe, Object.fromEntries(%s.concat(["content"]).map(p => [p, s.getPropertyValue(p)]))];
	})));`, names))
	if err != nil {
		t.Fatal(err)
	}
	var want []map[string]map[string]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	d.Layout(geom.V2(800, 600))
	var els []*dom.Node
	dom.Walk(d.Body(), func(n *dom.Node) bool {
		if !n.IsText() && n != d.Body() {
			els = append(els, n)
		}
		return true
	})
	if len(els) != len(want) {
		t.Fatalf("ember has %d elements, Chrome %d", len(els), len(want))
	}
	checked := 0
	check := func(n *dom.Node, pe string, st *computed.Computed, chromes map[string]string, props []string) {
		for _, p := range props {
			if ours := compared[p](st); !same(p, ours, chromes[p]) {
				t.Errorf("%s%s %s: ember %q, Chrome %q", where(n), pe, p, ours, chromes[p])
			}
			checked++
		}
	}
	for i, n := range els {
		data := dom.Data(n)
		for pe, g := range map[string]*dom.Node{"::before": data.Before, "::after": data.After} {
			content := want[i][pe]["content"]
			if (g != nil) != (content != "none" && content != "normal") {
				t.Errorf("%s%s: ember has a box: %v, Chrome's content is %s", where(n), pe, g != nil, content)
				continue
			}
			if g != nil {
				check(n, pe, dom.Data(g).Style, want[i][pe], props)
			}
		}
		if m := data.Marker(); m != nil {
			check(n, "::marker", m, want[i]["::marker"], markerProps)
		} else if data.Style.ListItem {
			check(n, "::marker", data.Style, want[i]["::marker"], markerProps)
		}
	}
	if checked < 90 {
		t.Errorf("%d values compared", checked)
	}
	t.Logf("%d values compared", checked)
}

// The styles of ::first-line and ::first-letter take the properties
// Chrome's do and leave the others out, a first letter inheriting from
// the element its text is in.
func TestFirstLineAndLetterStylesMatchChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
body { color: #123456; font-size: 20px; }
p { letter-spacing: 1px; }
b { font-style: italic; }
p::first-line { color: #a00; font-size: 150%; font-weight: 700; background-color: #0a0; margin-left: 9px;
  padding-left: 7px; word-spacing: 3px; display: block; position: absolute; opacity: 0.5; }
p::first-letter { color: #00a; font-size: 2em; float: left; margin-left: 4px; padding-left: 3px;
  border-left: 2px solid #fa0; background-color: #ff0; opacity: 0.5; letter-spacing: 3px; position: absolute;
  width: 50px; display: block; line-height: 1; }
.plain::first-line { color: #070; }
`))
	d.Body().Append(html.P(ui.Text("Lantern light")), html.P(html.B(ui.Text("Bold")), ui.Text(" start")),
		html.Div(ui.Class("plain"), ui.Text("plain")))
	props := []string{"color", "font-size", "font-weight", "font-style", "letter-spacing", "word-spacing",
		"background-color", "margin-left", "padding-left", "border-left-width", "border-left-color", "opacity",
		"position", "display", "line-height"}
	names, _ := json.Marshal(props)
	raw, err := uichrome.Eval(d, geom.V2(600, 400), fmt.Sprintf(`
return Array.from(document.body.children).map(e => Object.fromEntries(
	["::first-line", "::first-letter"].map(pe => {
		const s = getComputedStyle(e, pe);
		return [pe, Object.fromEntries(%s.concat(["float"]).map(p => [p, s.getPropertyValue(p)]))];
	})));`, names))
	if err != nil {
		t.Fatal(err)
	}
	var want []map[string]map[string]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	d.Layout(geom.V2(600, 400))
	var els []*dom.Node
	for _, n := range d.Body().Children() {
		if !n.IsText() {
			els = append(els, n)
		}
	}
	checked := 0
	for i, n := range els {
		data := dom.Data(n)
		styles := map[string]*computed.Computed{"::first-line": data.FirstLine()}
		if data.FirstLetter() != nil {
			styles["::first-letter"] = dom.Data(data.FirstLetter()).Style
		}
		for pe, st := range styles {
			if st == nil {
				t.Errorf("%s%s: no style", where(n), pe)
				continue
			}
			for _, p := range props {
				get := compared[p]
				if get == nil {
					get = everything[p]
				}
				if ours := get(st); !same(p, ours, want[i][pe][p]) {
					t.Errorf("%s%s %s: ember %q, Chrome %q", where(n), pe, p, ours, want[i][pe][p])
				}
				checked++
			}
			if pe == "::first-letter" {
				float := map[computed.Float]string{computed.FloatNone: "none", computed.FloatLeft: "left",
					computed.FloatRight: "right"}[st.Float]
				if float != want[i][pe]["float"] {
					t.Errorf("%s%s float: ember %q, Chrome %q", where(n), pe, float, want[i][pe]["float"])
				}
			}
		}
	}
	if checked < 60 {
		t.Errorf("%d values compared", checked)
	}
	t.Logf("%d values compared", checked)
}
