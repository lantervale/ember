//go:build chrome

package css_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/lantervale/ember"
	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/uichrome"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/platform"
	"github.com/lantervale/ember/ui"
)

// TestTheNewPseudoClassesMatchWhatChromeMatches asks Chrome which elements
// of a page :has(), :empty, :lang(), :read-only and :read-write match.
func TestTheNewPseudoClassesMatchWhatChromeMatches(t *testing.T) {
	d := usual.Document(ui.Language("fr-BE"))
	d.Body().Append(
		html.Div(ui.ID("card"), ui.Class("card"),
			html.Img(ui.ID("img")),
			html.P(ui.ID("p"), html.Span(ui.ID("deep"), ui.Class("x"), ui.Text("deep"))),
			html.P(ui.ID("blank"))),
		html.P(ui.ID("next"), ui.Text(" ")),
		html.Div(ui.ID("us"), ui.Attr("lang", "en-US"), html.Span(ui.ID("inner"), ui.Text("in"))),
		html.Div(ui.ID("ch"), ui.Attr("lang", "de-Latn-CH")),
		html.Div(ui.ID("odd"), ui.Attr("lang", "en_US")),
		html.Div(ui.ID("unset"), ui.Attr("lang", ""), ui.Text("x")),
		html.Input(ui.ID("text")),
		html.Input(ui.ID("ro"), ui.Attr("readonly", "")),
		html.Input(ui.ID("off"), ui.Attr("disabled", "")),
		html.Input(ui.ID("num"), ui.Type("number")),
		html.Input(ui.ID("upper"), ui.Type("EMAIL")),
		html.Input(ui.ID("check"), ui.Type("checkbox")),
		html.Input(ui.ID("range"), ui.Type("range")),
		html.Textarea(ui.ID("area")),
		html.Div(ui.ID("edit"), ui.Attr("contenteditable", ""),
			html.Span(ui.ID("editIn"), ui.Text("e")),
			html.Div(ui.ID("still"), ui.Attr("contenteditable", "false"), html.Span(ui.ID("stillIn"), ui.Text("s")))),
		html.Div(ui.ID("plain"), ui.Attr("contenteditable", "plaintext-only"), html.B(ui.ID("plainIn"), ui.Text("p"))),
		html.Div(ui.ID("last"), ui.Class("tail")),
	)
	sels := []string{
		".card:has(img)", ":has(> img)", ":has(> span)", ":has(span)", ":has(p > .x)", ":has(> p > .x)", ":has(img + p)",
		":has(img ~ span)", ":has(+ p)", ":has(+ div)", ":has(~ .tail)", ":has(~ div)", ":has(+ p .x)", ":has(.card img)",
		":has(blink, img)", ":has(:is(body img))", ":has(img):has(.x)", "div:not(:has(*))", ":is(:has(> img), #text)",
		"body:has(.x) > div", ":has(+ p) ~ div", ":has(> :empty)", ":has(:not(span))", ":has(input:read-only)",
		":empty", "p:empty", "div:empty + *", ":not(:empty)",
		":lang(en)", ":lang(EN-us)", ":lang(e)", ":lang(de)", ":lang(de-CH)", `:lang(\*-CH)`, ":lang(fr)",
		":lang(fr-BE)", ":lang(en_US)", ":lang(en-)",
		":read-only", ":read-write", "input:read-write", "div:read-only", ":read-write > b",
	}
	list, _ := json.Marshal(sels)
	raw, err := uichrome.Eval(d, geom.V2(400, 300),
		`return `+string(list)+`.map(s => [...document.querySelectorAll(s)].map(e => e.id).filter(id => id));`)
	if err != nil {
		t.Fatal(err)
	}
	var chromes [][]string
	if err = json.Unmarshal(raw, &chromes); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	d.Layout(geom.V2(400, 300))
	for i, src := range sels {
		parsed, unread := css.ParseSelectors(src)
		if unread != nil {
			t.Errorf("%s: %v", src, unread)
			continue
		}
		var got []string
		d.HTML().Walk(func(n *ui.Node) bool {
			if !n.IsText() && n.ID() != "" && parsed[0].Matches(n) {
				got = append(got, n.ID())
			}
			return true
		})
		if !slices.Equal(got, chromes[i]) {
			t.Errorf("%s: ui matches %v, Chrome %v", src, got, chromes[i])
		}
	}
}

// TestTheNewPseudoClassesWeighAsInChrome styles a page whose rules
// compete by the weight :has() and the others give.
func TestTheNewPseudoClassesWeighAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div { color: #000; }
.card:has(#img) { color: #f00; }
.card.card { color: #0f0; }
.box:has(.a, #b) { background-color: #00f; }
.box.box.box { background-color: #ff0; }
p:where(:has(span)) { color: #0f0; }
p { color: #00f; }
span:lang(fr) { color: #f00; }
span.s { color: #0f0; }
input:read-write { background-color: #f00; }
input.i { background-color: #0f0; }
:empty { padding-left: 3px; }
i:empty { padding-left: 5px; }
`))
	d.Body().Append(
		html.Div(ui.Class("card"), html.Img(ui.ID("img"))),
		html.Div(ui.Class("box"), html.Span(ui.ID("b"), ui.Text("b"))),
		html.P(html.Span(ui.Class("s"), ui.Attr("lang", "fr"), ui.Text("s"))),
		html.Input(ui.Class("i")),
		html.I(),
	)
	props := map[string]func(*computed.Computed) string{
		"color": compared["color"], "background-color": compared["background-color"],
		"padding-left": compared["padding-left"],
	}
	matchChromeProps(t, d, props, 0)
}

// TestHasFollowsTheTreeAsChrome changes a page under and beside the
// elements :has() reads from, in Chrome by a script and in ui by the same
// changes, and compares the styles each restyle leaves.
func TestHasFollowsTheTreeAsChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div, p, span, b, li { color: #000; }
.card:has(.on) { color: #f00; }
.card:has(> b) { background-color: #0f0; }
.card:not(:has(img)) span { color: #00f; }
li:has(+ .pick) { color: #f00; }
li:has(~ li .pick) { background-color: #ff0; }
ul:has(> li:nth-child(2n).pick) { color: #0f0; }
.card:has(p:empty) ~ ul li { padding-left: 2px; }
:has(> [data-x]) { padding-top: 3px; }
body:has(input:checked) b { color: #f0f; }
`))
	deep := html.Span(ui.Class("deep"), ui.Text("deep"))
	img := html.Img()
	p := html.P(html.Span(ui.Class("gone"), ui.Text("gone")))
	card := html.Div(ui.Class("card"), img, html.P(deep), p)
	items := []*ui.Node{html.Li(ui.Text("one")), html.Li(ui.Text("two")), html.Li(html.Span(ui.Text("three"))),
		html.Li(ui.Text("four"))}
	list := html.Ul(items[0], items[1], items[2], items[3])
	box := html.Input(ui.Type("checkbox"))
	d.Body().Append(card, list, html.Div(box, html.B(ui.Text("b"))))
	d.Layout(geom.V2(800, 600))
	script := `
document.querySelector(".deep").classList.add("on");
document.querySelector(".card img").remove();
document.querySelector(".card").append(document.createElement("b"));
document.querySelector(".gone").remove();
const items = document.querySelectorAll("li");
items[3].classList.add("pick");
items[2].querySelector("span").classList.add("pick");
items[1].setAttribute("data-x", "");
document.querySelector("input").checked = true;
`
	props := []string{"color", "background-color", "padding-left", "padding-top"}
	names, _ := json.Marshal(props)
	raw, err := uichrome.Eval(d, geom.V2(800, 600), script+`
return [document.documentElement, document.body, ...document.body.querySelectorAll("*")].map(e => {
	const s = getComputedStyle(e);
	return `+string(names)+`.map(p => s.getPropertyValue(p));
});`)
	if err != nil {
		t.Fatal(err)
	}
	var want [][]string
	if err = json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	deep.AddClass("on")
	card.Remove(img)
	card.Append(html.B())
	p.Remove(p.Children()[0])
	items[3].AddClass("pick")
	items[2].Children()[0].AddClass("pick")
	items[1].SetAttr("data-x", "")
	d.SetChecked(box, true)
	d.Layout(geom.V2(800, 600))
	var got []*dom.Node
	d.HTML().Walk(func(n *dom.Node) bool {
		if !n.IsText() {
			got = append(got, n)
		}
		return true
	})
	if len(got) != len(want) {
		t.Fatalf("ember has %d elements, Chrome %d", len(got), len(want))
	}
	for i, n := range got {
		for j, p := range props {
			if ours := compared[p](dom.Data(n).Style); !same(p, ours, want[i][j]) {
				t.Errorf("%s %s: ember %q, Chrome %q", where(n), p, ours, want[i][j])
			}
		}
	}
}

// TestTargetAndFocusWithinStyleAsInChrome goes to a fragment and focuses
// a field, in Chrome by a script and in ui through the Document.
func TestTargetAndFocusWithinStyleAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div, p, span, form { color: #000; }
:target { color: #f00; }
:target > span { background-color: #0f0; }
form:focus-within { color: #00f; }
:focus-within > p { background-color: #ff0; }
section:has(:target) p { padding-left: 4px; }
`))
	field := html.Input()
	target := html.Div(ui.ID("t"), html.Span(ui.Text("t")))
	d.Body().Append(
		html.Section(target, html.P(ui.Text("p"))),
		html.Form(html.Div(html.P(ui.Text("q")), field), html.P(ui.Text("r"))),
	)
	d.Layout(geom.V2(800, 600))
	then := func() {
		win := platform.NewWindow(platform.Size(800, 600))
		win.Add(d)
		w := ember.New().AddEntities(win)
		w.RunFrames(1)
		d.SetTarget(target)
		d.Focus(field)
		w.RunFrames(2)
		if d.Target() != target {
			t.Error("the Document's target is not the one set")
		}
	}
	props := map[string]func(*computed.Computed) string{
		"color": compared["color"], "background-color": compared["background-color"],
		"padding-left": compared["padding-left"],
	}
	matchChromeFocused(t, d, props, 2, `location.hash = "#t"; document.querySelector("input").focus();`, then,
		func(n *dom.Node) *computed.Computed { return dom.Data(n).Style })
}

// TestWhatHasAndDirReadAboveOrBelowRestylesAsInChrome changes what an
// :is() in a :has() reads above the element the :has() is on, and the
// text under elements of dir="auto", in Chrome by a script and in ui
// through the tree.
func TestWhatHasAndDirReadAboveOrBelowRestylesAsInChrome(t *testing.T) {
	d := usual.Document(css.CSS(`
div, p, span, b { color: #000; }
.card:has(:is(.dark img)) { color: #f00; }
.card:not(:has(img:not(.light *))) { background-color: #0f0; }
.card:has(:is(:target > .card img)) { padding-left: 2px; }
.card:has(:is(.on ~ div img)) { padding-top: 3px; }
:dir(rtl) > b { color: #00f; }
`))
	field := html.Input()
	auto := html.Span(ui.Text("hello"))
	second := html.Div(ui.Attr("dir", "auto"), ui.Text("שלום"), html.Span(ui.Text("abc")), html.B(ui.Text("b")))
	bdi := html.Bdi(ui.Text("abc"), html.B(ui.Text("b")))
	before := html.P(ui.Text("before"))
	wrap := html.Div(
		ui.ID("w"),
		ui.Class("wrap"),
		field,
		before,
		html.Div(ui.Class("card"), html.Img(), html.B(ui.Text("b"))),
	)
	d.Body().Append(wrap,
		html.Div(ui.Attr("dir", "auto"), auto, html.B(ui.Text("b"))),
		second,
		html.P(bdi))
	d.Layout(geom.V2(800, 600))
	then := func() {
		win := platform.NewWindow(platform.Size(800, 600))
		win.Add(d)
		w := ember.New().AddEntities(win)
		w.RunFrames(1)
		d.Body().AddClass("dark")
		wrap.AddClass("light")
		before.AddClass("on")
		d.SetTarget(wrap)
		auto.Children()[0].SetText("שלום")
		second.Remove(second.Children()[0])
		bdi.Children()[0].SetText("עברית")
		w.RunFrames(2)
	}
	props := map[string]func(*computed.Computed) string{
		"color": compared["color"], "background-color": compared["background-color"],
		"padding-left": compared["padding-left"], "padding-top": compared["padding-top"],
		"direction": func(c *computed.Computed) string {
			if c.Dir == computed.RTL {
				return "rtl"
			}
			return "ltr"
		},
	}
	matchChromeShown(t, d, props, 2, `
document.body.classList.add("dark");
document.querySelector(".wrap").classList.add("light");
document.querySelector(".wrap > p").classList.add("on");
location.hash = "#w";
const autos = document.querySelectorAll("[dir=auto]");
autos[0].firstElementChild.firstChild.data = "שלום";
autos[1].firstChild.remove();
document.querySelector("bdi").firstChild.data = "עברית";`, then,
		func(n *dom.Node) *computed.Computed { return dom.Data(n).Style })
}
