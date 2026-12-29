//go:build chrome

package layout_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/ui"
)

// textTags are the text elements of pages, as a JavaScript alternation.
const textTags = "ul|ol|li|menu|dl|dt|dd|h5|h6|blockquote|figure|figcaption|form|address|hgroup|search|center|" +
	"fieldset|legend|a|b|i|u|s|small|sub|sup|big|abbr|cite|mark|var|dfn|del|ins|q|br"

// ownDefaults drops from the page every rule of ember's user-agent sheet that names one of
// tags, so Chrome lays them out by its own, and returns each element's box.
func ownDefaults(tags string) string {
	return `
const tags = /(^|[\s,>+~(])(` + tags + `)(?![\w-])/;
for (const sheet of document.styleSheets) {
	for (const layer of sheet.cssRules) {
		if (!(layer instanceof CSSLayerBlockRule)) continue;
		for (let i = layer.cssRules.length - 1; i >= 0; i--) {
			if (tags.test(layer.cssRules[i].selectorText || "")) layer.deleteRule(i);
		}
	}
}
return [document.documentElement, document.body, ...document.body.querySelectorAll("*:not([data-ember-implied])")]
	.map(e => { const r = e.getBoundingClientRect(); return [r.x, r.y, r.width, r.height]; });`
}

// matchesChromesDefaults compares d's boxes with Chrome's where Chrome styles the text
// elements by its own user-agent sheet instead of ember's.
func matchesChromesDefaults(t *testing.T, d *ui.Document, size geom.Vec2) {
	t.Helper()
	matchesChromesOwn(t, d, size, textTags)
}

// matchesChromesOwn compares d's boxes with Chrome's where Chrome styles tags, a
// JavaScript alternation, by its own user-agent sheet instead of ember's.
func matchesChromesOwn(t *testing.T, d *ui.Document, size geom.Vec2, tags string) {
	t.Helper()
	out, err := uichrome.Eval(d, size, ownDefaults(tags))
	require.NoError(t, err)
	var want [][4]float32
	require.NoError(t, json.Unmarshal(out, &want))
	d.Layout(size)
	var got []*ui.Node
	dom.Walk(d.HTML(), func(n *ui.Node) bool {
		if !n.IsText() {
			got = append(got, n)
		}
		return true
	})
	require.Len(t, got, len(want))
	for i, n := range got {
		g, w := d.BorderBox(n), geom.Rect{X: want[i][0], Y: want[i][1], W: want[i][2], H: want[i][3]}
		delta := math.Max(math.Max(math.Abs(float64(g.X-w.X)), math.Abs(float64(g.Y-w.Y))),
			math.Max(math.Abs(float64(g.X+g.W-w.X-w.W)), math.Abs(float64(g.Y+g.H-w.Y-w.H))))
		if delta > float64(uichrome.Tolerance) {
			t.Errorf("%d <%s> %q: ember %v, Chrome %v", i, dom.TagOf(n), n.Text(), g, w)
		}
	}
}

func TestTheTextElementsDefaultsMatchChromes(t *testing.T) {
	item := func(s string) *ui.Node { return html.Li(ui.Text(s)) }
	cases := map[string]*ui.Document{
		"lists": styled("",
			html.Ul(item("Rope"), item("Lantern oil, two flasks, and a wick that lasts the whole way down"),
				html.Li(ui.Text("Food"), html.Ul(item("Bread"), html.Li(ui.Text("Cheese"), html.Ul(item("Hard")))))),
			html.Ol(item("Light the lantern"), item("Open the gate"), html.Li(html.P(ui.Text("Go down")))),
			html.Ol(ui.Attr("start", "9"), item("Nine"), item("Ten")),
			html.Menu(item("Cut"), item("Paste")),
			html.Dl(html.Dt(ui.Text("Lantern")), html.Dd(ui.Text("Lights the way")), html.Dt(ui.Text("Rope")),
				html.Dd(ui.Text("Fifty feet"))),
		),
		"blocks": styled("",
			html.H5(ui.Text("The fifth")), html.H6(ui.Text("The sixth")),
			html.Blockquote(ui.Text(sentence)),
			html.Figure(
				html.Div(css.Style("width: 80px; height: 40px; background: #888")),
				html.Figcaption(ui.Text("A grey box")),
			),
			html.Address(ui.Text("The gatehouse")), html.Hgroup(html.H5(ui.Text("Title")), html.P(ui.Text("Subtitle"))),
			html.Form(html.P(ui.Text("A form"))), html.Search(ui.Text("A search")),
			html.Center(ui.Text("Centred"), html.P(ui.Text("and its paragraph"))),
		),
		"inline text": styled("",
			html.P(html.A(ui.Attr("href", "/x"), ui.Text("a link")), ui.Text(" "), html.B(ui.Text("bold")), ui.Text(" "),
				html.I(ui.Text("italic")), ui.Text(" "), html.U(ui.Text("under")), ui.Text(" "), html.S(ui.Text("struck")),
				ui.Text(" "), html.Small(ui.Text("small")), ui.Text(" "), html.Big(ui.Text("big")), ui.Text(" "),
				html.Abbr(ui.Attr("title", "Hit points"), ui.Text("HP")), ui.Text(" "), html.Cite(ui.Text("cite")),
				ui.Text(" "), html.Mark(ui.Text("mark")), ui.Text(" "), html.Var(ui.Text("x")), ui.Text(" "),
				html.Dfn(ui.Text("dfn")), ui.Text(" "), html.Del(ui.Text("del")), ui.Text(" "), html.Ins(ui.Text("ins")),
				ui.Text(" "), html.Time(ui.Text("noon")), ui.Text(" "), html.Data(ui.Text("12")), ui.Text(" "),
				html.Bdi(ui.Text("bdi")), ui.Text(" "), html.Font(ui.Text("font"))),
			html.P(ui.Text("One line"), html.Br(), ui.Text("and the next"), html.Br(), html.Br(), ui.Text("after a gap")),
		),
		"a line break ending its block": styled("",
			html.Div(html.Br()), html.Div(ui.Text("One line"), html.Br()), html.Div(ui.Text("One line"), html.Br(), html.Br()),
			html.Div(html.Br(), html.Div(ui.Text("a block after the break"))),
			html.Div(html.B(ui.Text("in bold"), html.Br())), html.Div(ui.Text("before "), html.I(html.Br())),
			html.Div(ui.Text("One line"), html.Br(), html.Span(css.Style("padding: 0 4px"))),
		),
		"sub and sup": styled("", html.P(ui.Text("H"), html.Sub(ui.Text("2")), ui.Text("O and x"), html.Sup(ui.Text("2")))),
		"a quotation": styled("", html.P(ui.Text("They said "), html.Q(ui.Text("mind the gap")), ui.Text("."))),
		"a fieldset":  styled("", html.Fieldset(html.Legend(ui.Text("Sound")), html.P(ui.Text("Volume")))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) { matchesChromesDefaults(t, d, geom.V2(400, 600)) })
	}
}
