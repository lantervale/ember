package dom_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/dom"
	engine "github.com/lantervale/ember/internal/dom"
)

const (
	htmlSpace   = "http://www.w3.org/1999/xhtml"
	svgSpace    = "http://www.w3.org/2000/svg"
	mathSpace   = "http://www.w3.org/1998/Math/MathML"
	xlinkSpace  = "http://www.w3.org/1999/xlink"
	xmlnsSpace  = "http://www.w3.org/2000/xmlns/"
	feedSpace   = "http://www.w3.org/2005/Atom"
	secondSpace = "urn:second"
)

func TestAnElementKeepsItsNamespaceAndItsName(t *testing.T) {
	for _, c := range []struct{ space, name string }{
		{htmlSpace, "div"}, {htmlSpace, "DIV"}, {htmlSpace, "x-card"}, {htmlSpace, "svg"},
		{svgSpace, "svg"}, {svgSpace, "linearGradient"}, {svgSpace, "a"},
		{mathSpace, "mi"},
		{feedSpace, "title"}, {feedSpace, "div"},
		{"", "div"}, {"", "Own"},
	} {
		n := dom.NewElementNS(c.space, c.name)

		assert.Equal(t, c.space, dom.NamespaceOf(n), "%s of %q", c.name, c.space)
		assert.Equal(t, c.name, n.TagName(), "%s of %q", c.name, c.space)
		assert.False(t, n.IsText())
	}
}

func TestANameOfHTMLIsAnElementOfItsOwnInAnotherNamespace(t *testing.T) {
	button := dom.NewElementNS(htmlSpace, "button")
	other := dom.NewElementNS(feedSpace, "button")

	assert.NotEqual(t, engine.TagOf(button), engine.TagOf(other))
	capitals := dom.NewElementNS(htmlSpace, "BUTTON")
	assert.Equal(t, engine.TagOf(other), engine.TagOf(capitals), "in capitals, no script means a button")
}

func TestAttributesAreReadAsTheyWereWritten(t *testing.T) {
	n := dom.NewElementNS(svgSpace, "use")
	n.SetAttr("id", "one")
	dom.SetAttrNS(n, xlinkSpace, "xlink:href", "#a")
	dom.SetAttrNS(n, xmlnsSpace, "xmlns", svgSpace)
	dom.SetAttrNS(n, feedSpace, "f:kind", "b")
	dom.SetAttrNS(n, secondSpace, "kind", "c")
	dom.SetAttrNS(n, "", "x:y", "d")

	want := []dom.Attribute{
		{Name: "id", Value: "one"},
		{Namespace: xlinkSpace, Prefix: "xlink", Name: "xlink:href", Value: "#a"},
		{Namespace: xmlnsSpace, Name: "xmlns", Value: svgSpace},
		{Namespace: feedSpace, Prefix: "f", Name: "f:kind", Value: "b"},
		{Namespace: secondSpace, Name: "kind", Value: "c"},
		{Name: "x:y", Value: "d"},
	}
	assert.Equal(t, want, slices.Collect(dom.AttributesOf(n)))
	assert.Equal(t, "href", want[1].Local())
	assert.Equal(t, "x:y", want[5].Local())
}

func TestAnAttributeIsFoundByItsNamespaceAndItsLocalName(t *testing.T) {
	n := dom.NewElementNS(svgSpace, "use")
	n.SetAttr("href", "plain")
	dom.SetAttrNS(n, xlinkSpace, "xlink:href", "linked")
	dom.SetAttrNS(n, feedSpace, "f:href", "fed")

	for space, want := range map[string]string{"": "plain", xlinkSpace: "linked", feedSpace: "fed"} {
		got, has := dom.AttrNS(n, space, "href")
		assert.True(t, has, space)
		assert.Equal(t, want, got, space)
	}
	_, has := dom.AttrNS(n, secondSpace, "href")
	assert.False(t, has)
	written, _ := n.Attr("xlink:href")
	assert.Equal(t, "linked", written)

	dom.RemoveAttrNS(n, xlinkSpace, "href")
	_, has = n.Attr("xlink:href")
	assert.False(t, has)
	fed, _ := dom.AttrNS(n, feedSpace, "href")
	assert.Equal(t, "fed", fed, "the others keep their namespace")
}

func TestAnAttributeSetAgainKeepsItsPrefixAndOneReplacedTakesTheNew(t *testing.T) {
	n := dom.NewElementNS(svgSpace, "use")
	dom.SetAttrNS(n, xlinkSpace, "xlink:href", "1")
	n.SetAttr("class", "after")

	dom.SetAttrNS(n, xlinkSpace, "l:href", "2")
	assert.Equal(t, []string{"xlink:href=2", "class=after"}, written(n))

	dom.ReplaceAttrNS(n, xlinkSpace, "l:href", "3")
	assert.Equal(t, []string{"l:href=3", "class=after"}, written(n))

	dom.ReplaceAttrNS(n, xlinkSpace, "l:title", "new")
	dom.ReplaceAttrNS(n, "", "class", "first")
	assert.Equal(t, []string{"l:href=3", "class=first", "l:title=new"}, written(n))
	assert.True(t, n.HasClass("first"))
}

// TestAnIDWithANamespaceIsNoID holds what the DOM has: an element's id, classes and style are
// the attributes of no namespace, though n.Attr finds the first written so.
func TestAnIDWithANamespaceIsNoID(t *testing.T) {
	n := dom.NewElementNS(htmlSpace, "p")
	dom.SetAttrNS(n, feedSpace, "id", "fed")
	dom.SetAttrNS(n, feedSpace, "class", "fed")

	assert.Empty(t, n.ID())
	assert.False(t, n.HasClass("fed"))

	n.SetAttr("id", "still fed")
	assert.Empty(t, n.ID(), "SetAttr sets the first attribute written so")

	dom.SetAttrNS(n, "", "id", "own")
	assert.Equal(t, "own", n.ID())
	first, _ := n.Attr("id")
	assert.Equal(t, "still fed", first)

	n.RemoveAttr("id")
	assert.Equal(t, "own", n.ID(), "RemoveAttr takes the first written so")
	n.RemoveAttr("id")
	assert.Empty(t, n.ID())
}

func TestReadingAttributesAllocatesNothing(t *testing.T) {
	n := dom.NewElementNS(svgSpace, "use")
	n.SetAttr("class", "a b")
	dom.SetAttrNS(n, xlinkSpace, "xlink:href", "#a")
	dom.SetAttrNS(n, feedSpace, "f:kind", "b")
	found := 0

	allocated := testing.AllocsPerRun(100, func() {
		for a := range dom.AttributesOf(n) {
			if a.Prefix != "" && a.Local() != "" {
				found++
			}
		}
	})

	assert.Zero(t, allocated)
	assert.NotZero(t, found)
}

func written(n *dom.Node) []string {
	var all []string
	for a := range dom.AttributesOf(n) {
		all = append(all, a.Name+"="+a.Value)
	}

	return all
}
