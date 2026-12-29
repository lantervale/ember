//go:build chrome

package layout_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"golang.org/x/text/cases"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/fonts"
	"github.com/lantervale/ember/ui/layout"
)

// textLines is, for every text node under body with more than spaces,
// in document order, its
// lines in Chrome: the text of each, spaces at either end trimmed, and the
// rectangle of its other characters.
const textLines = `
const out = [];
const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
const range = document.createRange();
for (let n = walk.nextNode(); n; n = walk.nextNode()) {
	if (n.data.trim() === "") continue;
	const lines = [];
	let cur = null;
	const chars = Array.from(n.data);
	let off = 0;
	for (const ch of chars) {
		range.setStart(n, off); range.setEnd(n, off + ch.length); off += ch.length;
		const rects = range.getClientRects();
		if (rects.length === 0) continue;
		const r = rects[rects.length - 1];
		if (r.width === 0 && r.height === 0) continue;
		if (!cur || Math.abs(r.top - cur.top) > 0.5) {
			cur = {text: "", top: r.top, x0: Infinity, y0: Infinity, x1: -Infinity, y1: -Infinity};
			lines.push(cur);
		}
		cur.text += ch;
		if (ch.trim() !== "") {
			cur.x0 = Math.min(cur.x0, r.left); cur.x1 = Math.max(cur.x1, r.right);
			cur.y0 = Math.min(cur.y0, r.top); cur.y1 = Math.max(cur.y1, r.bottom);
		}
	}
	const kept = lines.filter(l => l.text.trim() !== "");
	out.push(kept.map(l => ({text: l.text.trim(), rect: [l.x0, l.y0, l.x1 - l.x0, l.y1 - l.y0]})));
}
return out;`

type chromeLine struct {
	Text string     `json:"text"`
	Rect [4]float32 `json:"rect"`
}

// ourLines is every text node's fragments in the layout of d, in the
// root's space, the same way: ellipses and edge spaces aside.
func ourLines(d *ui.Document, size geom.Vec2) ([][]chromeLine, []*dom.Node) {
	d.Layout(size)
	fs := fonts.Of(d)
	tree := layout.Layout(d.HTML(), size, fs)
	runs := map[*dom.Node]*box.Box{}
	var walk func(b *box.Box)
	walk = func(b *box.Box) {
		if b.Kind == box.TextRun {
			runs[b.Node] = b
		}
		for _, c := range b.Children {
			walk(c)
		}
	}
	walk(tree.Root)
	var out [][]chromeLine
	var nodes []*dom.Node
	dom.Walk(d.Body(), func(n *dom.Node) bool {
		if !n.IsText() || strings.TrimSpace(n.Text()) == "" {
			return true
		}
		nodes = append(nodes, n)
		var ls []chromeLine
		if b := runs[n]; b != nil {
			o := b.Rect()
			font := b.Style.Font
			ascent := fs.Metrics(font).Ascent
			for _, f := range b.Lines {
				trimmed := strings.TrimSpace(f.Text)
				if trimmed == "" {
					continue
				}
				lead := strings.TrimSuffix(f.Text, strings.TrimLeft(f.Text, " "))
				trail := strings.TrimPrefix(f.Text, strings.TrimRight(f.Text, " "))
				lw := fs.Advance(font, lead) + b.Style.Spacing(lead)
				if f.Unspaced && lead != "" {
					lw -= b.Style.WordGap()
				}
				tw := fs.Advance(font, trail) + b.Style.Spacing(trail)
				r := [4]float32{o.X + f.Rect.X + lw, o.Y + f.Baseline - ascent, f.Rect.W - lw - tw, 0}
				if f.Ellipsis && len(ls) > 0 {
					ls[len(ls)-1].Text += trimmed
					continue
				}
				if n := len(ls); n > 0 && ls[n-1].Rect[1] == r[1] {
					// a justified line: one fragment a word
					prev := &ls[n-1]
					prev.Text += " " + trimmed
					prev.Rect[2] = r[0] + r[2] - prev.Rect[0]
					continue
				}
				ls = append(ls, chromeLine{Text: trimmed, Rect: r})
			}
		}
		out = append(out, ls)
		return true
	})
	return out, nodes
}

// matchText checks that every text node breaks into the same lines as in
// Chrome, each line's glyphs within textTolerance points horizontally, and
// its glyphs' top (baseline minus ascent) within it vertically.
func matchText(t *testing.T, d *ui.Document, size geom.Vec2) {
	t.Helper()
	raw, err := uichrome.Eval(d, size, textLines)
	if err != nil {
		t.Fatal(err)
	}
	var want [][]chromeLine
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	got, nodes := ourLines(d, size)
	if len(got) != len(want) {
		t.Fatalf("ember has %d text nodes, Chrome %d", len(got), len(want))
	}
	for i := range want {
		g, w := got[i], want[i]
		if len(g) != len(w) {
			t.Errorf("%q: ember lines %s, Chrome %s", nodes[i].Text(), texts(g), texts(w))
			continue
		}
		for j := range w {
			gt := strings.TrimSuffix(g[j].Text, "…")
			// a tab splits ember's line into fragments joined back with a space,
			// as a justified line's words, and a soft hyphen and a carriage
			// return text keeps are no characters of ember's line, where one
			// that collapses is a space
			chars := strings.ReplaceAll(w[j].Text, "\u00ad", "")
			wt := strings.Join(strings.FieldsFunc(strings.ReplaceAll(chars, "\r", ""),
				func(r rune) bool { return r == '\t' }), " ")
			spaced := strings.Join(strings.Fields(chars), " ")
			if fold := cases.Fold(); fold.String(gt) != fold.String(wt) && fold.String(gt) != fold.String(spaced) &&
				!strings.HasPrefix(wt, gt) {
				t.Errorf("%q line %d: ember %q, Chrome %q", nodes[i].Text(), j, g[j].Text, w[j].Text)
				continue
			}
			if strings.HasSuffix(g[j].Text, "…") {
				continue
			}
			gr, wr := g[j].Rect, w[j].Rect
			dx := max(abs(gr[0]-wr[0]), abs(gr[0]+gr[2]-wr[0]-wr[2]))
			dy := abs(gr[1] - wr[1])
			if dx > textTolerance || dy > textTolerance {
				t.Errorf("%q line %d %q: ember %v, Chrome %v", nodes[i].Text(), j, w[j].Text, gr, wr)
			}
		}
	}
}

func texts(ls []chromeLine) string {
	var s []string
	for _, l := range ls {
		s = append(s, fmt.Sprintf("%q", l.Text))
	}
	return "[" + strings.Join(s, " ") + "]"
}

func abs(v float32) float32 { return float32(math.Abs(float64(v))) }

func TestInlineTextMatchesChrome(t *testing.T) {
	cases := map[string]*ui.Document{
		"a paragraph": page(html.P(css.Style("width: 140px"), ui.Text(sentence))),
		"hyphens and slashes": page(html.P(css.Style("width: 90px"),
			ui.Text("State-of-the-art anti-aliasing, read/write and/or well-known."))),
		"a hyphen across spans": page(html.P(css.Style("width: 60px"), ui.Text("tile"),
			html.Span(css.Style("font-weight: bold"), ui.Text("-corner-north")), ui.Text("-east"))),
		"padded spans": page(html.P(css.Style("width: 220px"),
			ui.Text("Press "),
			html.Span(css.Style("padding: 2px 6px; border: 1px solid #888; margin: 0 4px"), ui.Text("Enter")),
			ui.Text(" to start, or "),
			html.Span(css.Style("padding-left: 10px; border-right: 3px solid"),
				ui.Text("a long span that breaks across lines"), html.Span(css.Style("padding: 0 5px"), ui.Text("nested"))),
			ui.Text(" end."))),
		"spans in tall lines": page(html.P(css.Style("width: 160px; line-height: 2"), ui.Text("Tall "),
			html.Span(css.Style("font-size: 24px; padding: 3px"), ui.Text("big words")), ui.Text(" and small."))),
		"an empty span": page(html.P(ui.Text("before"),
			html.Span(css.Style("padding: 0 8px; border: 1px solid")), ui.Text("after"))),
		"overflow-wrap": page(
			html.P(css.Style("width: 100px; overflow-wrap: break-word"),
				ui.Text("Open assets/tilesets/dungeon_walls_north_east.tsj now")),
			html.P(css.Style("width: 100px; overflow-wrap: anywhere"),
				ui.Text("Open assets/tilesets/dungeon_walls_north_east.tsj now")),
			html.Div(css.Style("display: flex; width: 50px"),
				html.Div(css.Style("overflow-wrap: anywhere"), ui.Text("supercalifragilistic"))),
			html.Div(css.Style("display: flex; width: 50px"),
				html.Div(css.Style("overflow-wrap: break-word"), ui.Text("supercalifragilistic"))),
		),
		"justified": page(
			html.P(css.Style("width: 170px; text-align: justify"), ui.Text(sentence+" "),
				html.Span(css.Style("font-weight: bold; padding: 0 3px"), ui.Text("Bold words")),
				ui.Text(" in the middle of it all, then the end.")),
			html.P(css.Style("width: 170px; text-align: justify; white-space: pre-line"),
				ui.Text("A short line\nthen a much longer line that wraps around\nend")),
		),
		"text-transform": page(
			html.P(css.Style("width: 160px; text-transform: uppercase"), ui.Text("Die Straße der Gießerei, weiß und groß")),
			html.P(css.Style("width: 160px; text-transform: lowercase"), ui.Text("ÉCOLE DES BEAUX-ARTS ET MÉTIERS")),
			html.P(css.Style("width: 160px; text-transform: capitalize"), ui.Text("(hello) o'neil's well-known "),
				html.Span(css.Style("font-weight: bold"), ui.Text("tile")), ui.Text("set, 3rd row \"quoted\" words")),
			html.P(css.Style("width: 160px; text-transform: uppercase"), ui.Text("none "),
				html.Span(css.Style("text-transform: none"), ui.Text("kept as typed")), ui.Text(" again")),
		),
		"letter-spacing": page(
			html.P(css.Style("width: 180px; letter-spacing: 2px"), ui.Text(sentence)),
			html.P(css.Style("width: 180px"), ui.Text("Normal then "),
				html.Span(css.Style("letter-spacing: 0.3em"), ui.Text("SPACED OUT")), ui.Text(" and normal again.")),
		),
		"word-spacing": page(
			html.P(css.Style("width: 180px; word-spacing: 6px"), ui.Text(sentence)),
			html.P(css.Style("width: 180px"), ui.Text("Normal then "),
				html.Span(css.Style("word-spacing: 0.5em"), ui.Text("three spaced words")), ui.Text(" and normal again.")),
			html.P(css.Style("width: 180px; word-spacing: -2px"), ui.Text(sentence)),
			html.P(css.Style("width: 180px; letter-spacing: 1px; word-spacing: 5px"), ui.Text(sentence)),
			html.P(css.Style("width: 120px; word-spacing: 10px; text-align: right"), ui.Text(sentence)),
			html.P(css.Style("word-spacing: 8px"), ui.Text("no\u00a0break\u00a0spaces widen too, "),
				html.Span(ui.Text("a span ")), html.Span(css.Style("word-spacing: 0"), ui.Text("then none ")), ui.Text("end")),
		),
		"word-spacing in children": page(
			html.P(css.Style("width: 220px; word-spacing: 1em; font-size: 12px"), ui.Text("An em here, "),
				html.Span(css.Style("font-size: 24px"), ui.Text("the same in a bigger span")), ui.Text(" and back.")),
			html.P(css.Style("width: 220px; word-spacing: 50%"), ui.Text("Half an em, "),
				html.Span(css.Style("font-size: 24px"), ui.Text("then half a bigger one")), ui.Text(" and back.")),
			html.P(css.Style("width: 220px; word-spacing: calc(25% + 2px)"), ui.Text("A sum, "),
				html.Span(css.Style("font-size: 24px"), ui.Text("in a bigger span")), ui.Text(" and back.")),
		),
		"letter-spacing as a percentage": page(
			html.P(css.Style("width: 220px; letter-spacing: 10%; font-size: 12px"), ui.Text("A tenth of an em, "),
				html.Span(css.Style("font-size: 24px"), ui.Text("then of a bigger one")), ui.Text(" and back.")),
			html.P(css.Style("width: 220px; letter-spacing: calc(5% + 1px)"),
				ui.Text("A sum of both, wrapped where Chrome wraps it.")),
		),
		"word-spacing justified": page(
			html.P(css.Style("width: 170px; text-align: justify; word-spacing: 4px"), ui.Text(sentence)),
			html.P(css.Style("width: 170px; text-align: justify"), ui.Text("Justified with a "),
				html.Span(css.Style("word-spacing: 12px"), ui.Text("span of wider spaces")),
				ui.Text(" in the middle of it all, then the end.")),
		),
		"word-spacing and kept spaces": page(
			html.Div(css.Style("width: 200px; white-space: pre-wrap; word-spacing: 5px"), ui.Text("one  two\n  three   four "),
				html.Span(ui.Text("five  six")), ui.Text("  seven")),
			html.Div(
				css.Style("white-space: pre; word-spacing: 5px"),
				ui.Text("  pre  keeps   each "),
				html.Span(ui.Text(" one ")),
			),
			html.Div(css.Style("width: 100px; white-space: pre-wrap; word-spacing: 30px"), ui.Text("aaa   bbb")),
		),
		"word-spacing and content widths": page(
			html.Div(css.Style("display: flex"),
				html.Div(css.Style("word-spacing: 10px"), ui.Text("max content width ")),
				html.Div(css.Style("word-spacing: 10px; width: min-content"), ui.Text("min content width"))),
			html.Div(css.Style("display: inline-block; word-spacing: -3px"), ui.Text("an inline block of tighter words")),
			html.Div(css.Style("width: 126px; word-spacing: 30px"), html.Span(ui.Text("aaa bbb ccc"))),
		),
		"ellipses": page(
			html.Div(
				css.Style("width: 120px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; letter-spacing: 1px"),
				ui.Text(sentence),
			),
			html.Div(css.Style("width: 120px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis"),
				ui.Text("Item: "), html.Span(css.Style("font-weight: bold"), ui.Text("grass_corner_north_east_long"))),
		),
		"fallback glyphs stretch the line": page(
			html.P(html.Span(ui.Text("▸ tile 0 ✓ ▾ done → next"))),
			html.P(css.Style("line-height: 1.2"), ui.Text("plain, then "), html.Span(ui.Text("✓ done")), ui.Text(" and on")),
			html.P(css.Style("width: 120px"), ui.Text("wrapping text with a ✓ on the second line maybe")),
		),
		"word-break": page(
			html.P(css.Style("width: 100px; word-break: break-all"),
				ui.Text("Open assets/tilesets/dungeon_walls_north_east.tsj now, (really) 12345.678 well-known!")),
			html.P(css.Style("width: 90px; word-break: break-word"),
				ui.Text("Open assets/tilesets/dungeon_walls_north_east.tsj now")),
			html.Div(css.Style("display: flex; width: 50px"),
				html.Div(css.Style("word-break: break-all"), ui.Text("supercalifragilistic"))),
			html.Div(css.Style("display: flex; width: 50px"),
				html.Div(css.Style("word-break: break-word"), ui.Text("supercalifragilistic"))),
			html.P(css.Style("width: 140px; word-break: keep-all"), ui.Text(sentence)),
			html.P(css.Style("width: 70px; word-break: break-all; text-align: center"),
				ui.Text("Lorem ipsum "), html.Span(css.Style("font-weight: bold"), ui.Text("dolorsitamet")), ui.Text(" end")),
		),
		"line-break": page(
			html.P(css.Style("width: 80px; line-break: anywhere"), ui.Text("Hello, world! (a) b-c and/or 3.14")),
			html.Div(css.Style("display: flex; width: 30px"),
				html.Div(css.Style("line-break: anywhere"), ui.Text("min-content"))),
			html.P(css.Style("width: 100px; line-break: strict"), ui.Text(sentence)),
		),
		"small caps": page(
			html.P(css.Style("width: 160px; font-variant: small-caps"), ui.Text(sentence)),
			html.P(css.Style("font-variant-caps: all-small-caps"), ui.Text("Hello World, ÉTÉ ß 42")),
			html.P(css.Style("font: small-caps 20px Go; letter-spacing: 1px; word-spacing: 4px"), ui.Text("Mixed Case Text")),
			html.P(css.Style("font-variant-caps: unicase"), ui.Text("The Quick Brown Fox")),
			html.P(css.Style("font-variant-caps: small-caps; font-size: 18px"), ui.Text("Eighteen halves up")),
			html.P(css.Style("font-variant-caps: small-caps; font-size: 15px"), ui.Text("Fifteen halves")),
			html.P(css.Style("font-variant-caps: petite-caps; text-transform: capitalize"), ui.Text("petite caps here"),
				html.Span(css.Style("font-variant: normal"), ui.Text(" normal again"))),
			html.P(css.Style("font-variant-caps: titling-caps"), ui.Text("Titling is not synthesised")),
		),
		"tabs": page(
			html.Div(css.Style("white-space: pre"), ui.Text("a\tb\tcc\tddd\t\te")),
			html.Div(css.Style("white-space: pre; tab-size: 4"), ui.Text("a\tbbbbbbb\tc")),
			html.Div(css.Style("white-space: pre; tab-size: 30px; letter-spacing: 3px"), ui.Text("ab\tc\td")),
			html.Div(css.Style("white-space: pre-wrap; width: 120px"), ui.Text("one\ttwo\tthree\tfour\tfive six")),
			html.Div(css.Style("white-space: pre"), ui.Text("x"), html.Span(css.Style("font-size: 24px"), ui.Text("span")),
				ui.Text("\tend")),
			html.Div(css.Style("white-space: pre; text-indent: 20px"), ui.Text("in\tdent")),
			html.Div(css.Style("white-space: pre; text-align: right; width: 300px"), ui.Text("right\taligned")),
			html.Div(css.Style("white-space: pre; tab-size: 0"), ui.Text("no\tstop")),
			html.Div(ui.Text("collapsed\ttab")),
		),
		"pre and spans": page(html.Div(css.Style("width: 200px; white-space: pre-wrap"), ui.Text("one  two\nthree "),
			html.Span(css.Style("font-size: 22px"), ui.Text("four five")), ui.Text(" six"))),
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			r := uichrome.Match(t, d, geom.V2(800, 600))
			t.Logf("%d boxes, max delta %.3f pt", r.Boxes, r.MaxDelta)
			matchText(t, d, geom.V2(800, 600))
			if name != "ellipses" {
				// Chrome splits a span its ellipsis cuts into several rects, an artefact
				// of how it draws the ellipsis, not a box.
				matchSpanFragments(t, d, geom.V2(800, 600))
			}
		})
	}
}

// textTolerance is how far, in points, text and span boxes may stand from
// Chrome's.
const textTolerance = 0.5

// spanRects is every span's getClientRects, in document order.
const spanRects = `return Array.from(document.body.querySelectorAll("span"))
	.map(e => Array.from(e.getClientRects()).map(r => [r.x, r.y, r.width, r.height]));`

// matchSpanFragments checks every span's per-line border boxes against Chrome's
// getClientRects, within textTolerance points.
func matchSpanFragments(t *testing.T, d *ui.Document, size geom.Vec2) {
	t.Helper()
	raw, err := uichrome.Eval(d, size, spanRects)
	if err != nil {
		t.Fatal(err)
	}
	var want [][][4]float32
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	d.Layout(size)
	tree := layout.Layout(d.HTML(), size, fonts.Of(d))
	var spans []*dom.Node
	dom.Walk(d.Body(), func(n *dom.Node) bool {
		if !n.IsText() && dom.TagOf(n) == dom.Span {
			spans = append(spans, n)
		}
		return true
	})
	if len(spans) != len(want) {
		t.Fatalf("ember has %d spans, Chrome %d", len(spans), len(want))
	}
	for i, n := range spans {
		b := tree.Of[n]
		o := b.Rect()
		if len(b.Fragments) != len(want[i]) {
			t.Errorf("span %d %q: ember %d fragments, Chrome %d", i, n.Text(), len(b.Fragments), len(want[i]))
			continue
		}
		for j, f := range b.Fragments {
			w := want[i][j]
			g := [4]float32{o.X + f.X, o.Y + f.Y, f.W, f.H}
			for k := range g {
				if abs(g[k]-w[k]) > textTolerance {
					t.Errorf("span %d %q fragment %d: ember %v, Chrome %v", i, n.Text(), j, g, w)
					break
				}
			}
		}
	}
}

// TestKeepAllKeepsIdeographsTogetherAsChrome compares where lines of
// Chinese, Japanese and Korean words break under word-break: keep-all,
// only by their text: Chrome draws them in a face of the system's.
func TestKeepAllKeepsIdeographsTogetherAsChrome(t *testing.T) {
	d := page(
		html.P(css.Style("width: 40px; word-break: keep-all"), ui.Text("日本語 テキスト 한국어 단어")),
		html.P(css.Style("width: 40px; word-break: keep-all"), ui.Text("中文，文字。再见")),
	)
	raw, err := uichrome.Eval(d, geom.V2(800, 600), textLines)
	if err != nil {
		t.Fatal(err)
	}
	var want [][]chromeLine
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	got, nodes := ourLines(d, geom.V2(800, 600))
	for i := range want {
		if texts(got[i]) != texts(want[i]) {
			t.Errorf("%q: ember lines %s, Chrome %s", nodes[i].Text(), texts(got[i]), texts(want[i]))
		}
	}
}

// TestACarriageReturnTakesNoRoomAsChrome sets each text through the DOM,
// as an HTML page can't carry a lone carriage return past its parser, and
// compares the box it makes with ui's.
func TestACarriageReturnTakesNoRoomAsChrome(t *testing.T) {
	texts := []string{"a\rb", "a\r\rbc\r", "\ra\tb\rc", "ab"}
	d := usual.Document()
	var nodes []*ui.Node
	for range texts {
		n := html.Span(css.Style("white-space: pre"), ui.Text("ab"))
		nodes = append(nodes, n)
		d.Body().Append(n, html.Br())
	}
	list, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := uichrome.Eval(d, geom.V2(800, 600), `const texts = `+string(list)+`;
return Array.from(document.body.querySelectorAll("span")).map((e, i) => {
	e.textContent = texts[i]; const r = e.getBoundingClientRect(); return [r.width, r.height]; });`)
	if err != nil {
		t.Fatal(err)
	}
	var want [][2]float32
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for i, n := range nodes {
		n.SetText(texts[i])
	}
	d.Layout(geom.V2(800, 600))
	for i, n := range nodes {
		r, _ := d.BoxOf(n)
		if abs(r.W-want[i][0]) > 0.05 || abs(r.H-want[i][1]) > 0.05 {
			t.Errorf("%q: ember %v×%v, Chrome %v", texts[i], r.W, r.H, want[i])
		}
	}
}
