package css //nolint:testpackage // reads computed styles off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/dom"
)

// images counts the background images n shows, a layer of none not one.
func images(n *dom.Node) int {
	count := 0
	for _, img := range shown(n).BackgroundImages {
		if img.Source != "" || img.Gradient != nil {
			count++
		}
	}
	return count
}

func TestAttrTaintRefusesAURL(t *testing.T) {
	s := sheet(t, `
.direct { background-image: attr(data-foo type(<url>)) }
.plain { background-image: url(x.png) }
.via { --u: attr(data-foo type(<url>)); background-image: var(--u) }
.beside { background-image: url(x.png), attr(data-foo type(<image>)) }
.whole { --iv: url(x.png), attr(data-foo type(<image>)); background-image: var(--iv) }
.custom { --x: image-set(attr(data-foo)) }
.short { background: attr(data-foo type(<url>)) }
.fallback { background-image: attr(data-missing type(<url>), url(x.png)) }
.length { width: attr(data-foo type(<length>)) }`)
	direct, plain, via := el(dom.Div, "", "direct"), el(dom.Div, "", "plain"), el(dom.Div, "", "via")
	beside, whole, custom := el(dom.Div, "", "beside"), el(dom.Div, "", "whole"), el(dom.Div, "", "custom")
	short, fallback, length := el(dom.Div, "", "short"), el(dom.Div, "", "fallback"), el(dom.Div, "", "length")
	all := []*dom.Node{direct, plain, via, beside, whole, custom, short, fallback, length}
	for _, n := range all {
		n.SetAttr("data-foo", "url(x.png)")
	}
	beside.SetAttr("data-foo", "linear-gradient(black, white)")
	whole.SetAttr("data-foo", "linear-gradient(black, white)")
	custom.SetAttr("data-foo", "x.png")
	length.SetAttr("data-foo", "10px")
	cascade.Compute(page(all...), []*Sheet{s})

	assert.Equal(t, 0, images(direct), "attr() typed as a url")
	assert.Equal(t, 1, images(plain), "the same url written out")
	assert.Equal(t, 0, images(via), "through a custom property")
	assert.Equal(t, 2, images(beside), "a tainted gradient beside an untainted url() is fine")
	assert.Equal(t, 0, images(whole), "but a var() substitution is tainted as a whole")
	assert.Equal(t, `image-set("x.png")`, customTextOf(styleOf(custom), "--x"), "a custom property keeps the value")
	assert.Equal(t, 0, images(short), "the shorthand")
	assert.Equal(t, 0, images(fallback), "the fallback attr() gives is its value too")
	assert.Equal(t, float32(10), styleOf(length).Size.Width.Px, "no url, no harm")
}

func TestAttrTaintCarriesThroughIf(t *testing.T) {
	s := sheet(t, `
div { --true: true; --v: 3 }
.has { --s: attr(data-foo); background-image: if(style(--s): url(x.png); else: none) }
.equal { background-image: if(style(--v: attr(data-foo type(*))): url(x.png); else: none) }
.branch { background-image: if(style(--true): url(x.png); else: attr(data-foo)) }
.range { background-image: if(style(--v >= attr(data-foo type(*))): url(x.png); else: none) }
.earlier { background-image: if(style(--v: attr(data-foo type(*))): url(x.png); style(--true): url(x.png); else: none) }
.nested { background-image: if(style(--v: if(style(--true): attr(data-foo type(*));)): url(x.png); else: none) }
.custom { --x: if(style(--v >= attr(data-foo type(*))): url(x.png); else: none) }`)
	has, equal, branch := el(dom.Div, "", "has"), el(dom.Div, "", "equal"), el(dom.Div, "", "branch")
	rng, earlier, nested := el(dom.Div, "", "range"), el(dom.Div, "", "earlier"), el(dom.Div, "", "nested")
	custom := el(dom.Div, "", "custom")
	all := []*dom.Node{has, equal, branch, rng, earlier, nested, custom}
	for _, n := range all {
		n.SetAttr("data-foo", "3")
	}
	earlier.SetAttr("data-foo", "1")
	cascade.Compute(page(all...), []*Sheet{s})

	assert.Equal(t, 0, images(has), "a condition on a tainted property")
	assert.Equal(t, 0, images(equal), "a condition comparing with attr()")
	assert.Equal(t, 1, images(branch), "an untainted branch chosen without reading attr()")
	assert.Equal(t, 0, images(rng), "a range query against attr()")
	assert.Equal(t, 0, images(earlier), "a tainted condition before the one that holds")
	assert.Equal(t, 0, images(nested), "attr() in an if() inside the condition")
	assert.Equal(t, "url(x.png)", customTextOf(styleOf(custom), "--x"), "a custom property keeps the branch")
}

func TestAttrTaintFollowsCustomPropertiesDown(t *testing.T) {
	s := sheet(t, `
@property --n { syntax: "<number>"; inherits: true; initial-value: 0 }
@property --m { syntax: "<number>"; inherits: false; initial-value: 0 }
@property --u { syntax: "<url>"; inherits: false; initial-value: url("i.png") }
#parent { --n: attr(data-foo type(<number>)); --m: attr(data-foo type(<number>)); --plain: attr(data-foo) }
#child { background-image: if(style(--n: 42): url(x.png); else: none) }
#other { --u: attr(data-foo type(<url>)) }
#clean { --n: 42 }
#cleanchild { background-image: if(style(--n: 42): url(x.png); else: none) }`)
	parent, child := el(dom.Div, "parent"), el(dom.Div, "child")
	other, clean, cleanChild := el(dom.Div, "other"), el(dom.Div, "clean"), el(dom.Div, "cleanchild")
	parent.SetAttr("data-foo", "42")
	other.SetAttr("data-foo", "url(x.png)")
	parent.Append(child)
	clean.Append(cleanChild)
	cascade.Compute(page(parent, other, clean), []*Sheet{s})

	assert.Equal(t, "42", customTextOf(styleOf(child), "--n"), "the child inherits the value")
	assert.Equal(t, 0, images(child), "and its taint")
	assert.Equal(t, map[string]bool{"--n": true, "--m": true, "--plain": true}, taintsOf(styleOf(parent)))
	assert.Equal(t, map[string]bool{"--n": true, "--plain": true}, taintsOf(styleOf(child)),
		"a registered property that doesn't inherit leaves its taint behind")
	assert.Equal(t, `url("i.png")`, customTextOf(styleOf(other), "--u"),
		"a registered url from attr() is its initial value")
	assert.Equal(t, 1, images(cleanChild), "the same value without attr() shows")
	assert.Nil(t, taintsOf(styleOf(cleanChild)))
}

func TestAttrTaintSurvivesAnimations(t *testing.T) {
	neutral, keyed, clean := el(dom.Div, "neutral"), el(dom.Div, "keyed"), el(dom.Div, "clean")
	all := []*dom.Node{neutral, keyed, clean}
	for _, n := range all {
		n.SetAttr("data-foo", "42")
	}
	root := page(all...)
	sheets := []*Sheet{sheet(t, `
@property --n { syntax: "<number>"; inherits: false; initial-value: 0 }
@keyframes hold { to { --n: 0 } }
@keyframes from-attr { from { --n: attr(data-foo type(<number>)) } to { --n: 100 } }
div { background-image: if(style(--n >= 40): url(x.png); else: none) }
#neutral { --n: attr(data-foo type(<number>)); animation: hold 1000s linear paused }
#keyed { --n: 0; animation: from-attr 1000s linear paused }
#clean { --n: 42; animation: hold 1000s linear paused }`)}
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)

	assert.Equal(t, "42", customTextOf(styleOf(neutral), "--n"), "the neutral start keyframe is the element's value")
	assert.Equal(t, 0, images(neutral), "tainted as it is")
	assert.Equal(t, "42", customTextOf(styleOf(keyed), "--n"), "the keyframe with attr()")
	assert.Equal(t, 0, images(keyed), "tainted from it")
	assert.Equal(t, "42", customTextOf(styleOf(clean), "--n"))
	assert.Equal(t, 1, images(clean), "the same value written out is not tainted")
}

func TestAttrTaintSurvivesTransitions(t *testing.T) {
	b := el(dom.Button, "b")
	b.SetAttr("data-foo", "42")
	root := page(b)
	sheets := []*Sheet{sheet(t, `
@property --n { syntax: "<number>"; inherits: false; initial-value: 0 }
button { --n: attr(data-foo type(<number>)); transition: --n 1000s steps(1, end);
  background-image: if(style(--n: 42): url(x.png); else: none) }
button.on { --n: -1 }`)}
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.5)

	assert.Equal(t, "42", customTextOf(shown(b), "--n"), "the transition holds its start")
	assert.Equal(t, 0, images(b), "which keeps its taint")
	assert.True(t, taintsOf(shown(b))["--n"])
}

func TestATaintOnlyChangeRetargetsATransition(t *testing.T) {
	tr, root, b, sheets := transitionPage(t, `
@property --n { syntax: "<number>"; inherits: false; initial-value: 0 }
button { --n: 0; transition: --n 1000s steps(1, start);
  background-image: if(style(--n: 4096): url(x.png); else: none) }
button.on { --n: 4096 }
button.on.tainted { --n: min(attr(data-secret type(<number>)), 4096) }`)
	b.SetAttr("data-secret", "7193")
	tr.Compute(root, sheets)
	b.AddClass("on")
	tr.Compute(root, sheets)
	tr.Step(0.5)
	assert.Equal(t, "4096", customTextOf(shown(b), "--n"))
	assert.Equal(t, 1, images(b), "untainted while running")

	b.AddClass("tainted")
	tr.Compute(root, sheets)
	tr.Step(0.5)
	assert.Equal(t, "4096", customTextOf(shown(b), "--n"), "the same number")
	assert.Equal(t, 0, images(b), "now tainted")
}

func TestAttrTaintLeavesContainerQueriesAlone(t *testing.T) {
	s := sheet(t, `
.c { container-type: normal; --state: attr(data-state); --len: attr(data-len type(<length>)) }
@container style(--state: "good") { .a { background-image: url(a.png) } }
@container style(--len >= 40px) { .b { background-image: url(b.png) } }`)
	a, b := el(dom.Div, "", "a"), el(dom.Div, "", "b")
	c := el(dom.Div, "", "c")
	c.SetAttr("data-state", "good")
	c.SetAttr("data-len", "42px")
	c.Append(a, b)
	cascade.Compute(page(c), []*Sheet{s})

	assert.Equal(t, 1, images(a), "a rule a tainted condition picks is no substitution: Chrome fetches its url")
	assert.Equal(t, 1, images(b), "a range query alike")
}

func TestAttrTaintHoldsThroughADiscreteTransition(t *testing.T) {
	b := el(dom.Button, "b")
	b.SetAttr("data-leak", `url("private")`)
	root := page(b)
	sheets := []*Sheet{sheet(t, `
button { --w: attr(data-leak type(<url>)); background-image: var(--w); transition: --w 100s allow-discrete }
button.go { --w: url("data:,harmless") }`)}
	tr := cascade.NewTransitions()
	tr.Compute(root, sheets)
	b.AddClass("go")
	tr.Compute(root, sheets)

	assert.Equal(t, 0, images(b), "the first half shows the tainted start")
	text, _ := Inspect(tr.Element(b)).ComputedValue("background-image")
	assert.Equal(t, "none", text, "and reads so")
}
