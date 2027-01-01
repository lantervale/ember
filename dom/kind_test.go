package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/dom"
)

func TestANodeOfEachKindSaysWhatItIs(t *testing.T) {
	for _, c := range []struct {
		kind               dom.Kind
		name, text         string
		wantName, wantText string
		isText, settable   bool
	}{
		{kind: dom.KindText, text: "a", wantName: "#text", wantText: "a", isText: true, settable: true},
		{kind: dom.KindCDATA, text: "a<b", wantName: "#cdata-section", wantText: "a<b", isText: true, settable: true},
		{kind: dom.KindComment, text: " a ", wantName: "#comment", wantText: " a ", settable: true},
		{
			kind:     dom.KindInstruction,
			name:     "xml-stylesheet",
			text:     "href",
			wantName: "xml-stylesheet",
			wantText: "href",
			settable: true,
		},
		{kind: dom.KindDoctype, name: "html", wantName: "html"},
		{kind: dom.KindDocument, wantName: "#document"},
		{kind: dom.KindFragment, wantName: "#document-fragment"},
	} {
		n := dom.NewOfKind(c.kind, c.name, c.text)

		assert.Equal(t, c.kind, dom.KindOf(n), c.wantName)
		assert.Equal(t, c.wantName, n.TagName())
		assert.Equal(t, c.wantText, n.Text(), c.wantName)
		assert.Equal(t, c.isText, n.IsText(), c.wantName)
		assert.Empty(t, dom.NamespaceOf(n), c.wantName)

		if c.settable {
			n.SetText("other")
			assert.Equal(t, "other", n.Text(), c.wantName)
			assert.Equal(t, c.wantName, n.TagName())
		}
	}

	assert.Equal(t, dom.KindElement, dom.KindOf(dom.NewElementNS(svgSpace, "g")))
	assert.Panics(t, func() { dom.NewOfKind(dom.KindElement, "p", "") })
}

func TestADoctypeHasTheIdentifiersThatWereWritten(t *testing.T) {
	doctype := dom.NewOfKind(dom.KindDoctype, "html", "")
	doctype.SetAttr("system", "")

	_, hasPublic := doctype.Attr("public")
	system, hasSystem := doctype.Attr("system")

	assert.False(t, hasPublic)
	assert.True(t, hasSystem, "written, and empty")
	assert.Empty(t, system)
}

// TestCommentsAreReadByTheNeighboursAlone holds decision 0322: Children()[0] stays right in a
// page that was read.
func TestCommentsAreReadByTheNeighboursAlone(t *testing.T) {
	page := dom.NewOfKind(dom.KindDocument, "", "")
	doctype := dom.NewOfKind(dom.KindDoctype, "html", "")
	before := dom.NewOfKind(dom.KindComment, "", "before")
	root := dom.NewElementNS(htmlSpace, "html")
	after := dom.NewOfKind(dom.KindInstruction, "after", "")
	page.Append(doctype, before, root, after)

	assert.Equal(t, []*dom.Node{root}, page.Children())
	for d := range page.Descendants() {
		assert.Same(t, root, d)
	}

	var all []*dom.Node
	for n := dom.FirstChild(page); n != nil; n = dom.NextSibling(n) {
		all = append(all, n)
	}
	assert.Equal(t, []*dom.Node{doctype, before, root, after}, all)
	assert.Same(t, after, dom.LastChild(page))
	assert.Same(t, before, dom.PreviousSibling(root))
	assert.Nil(t, dom.PreviousSibling(doctype))
}

func TestTheTextOfAnElementLeavesCommentsOut(t *testing.T) {
	p := dom.NewElementNS(htmlSpace, "p")
	p.Append(
		dom.NewOfKind(dom.KindText, "", "one "),
		dom.NewOfKind(dom.KindComment, "", "not this"),
		dom.NewOfKind(dom.KindCDATA, "", "two"),
	)
	assert.Equal(t, "one two", p.Text())

	p.SetText("three")
	assert.Equal(t, dom.KindText, dom.KindOf(dom.FirstChild(p)))
	assert.Nil(t, dom.NextSibling(dom.FirstChild(p)), "the comment went with the rest")
}

func TestADocumentAndAFragmentAreInNoOtherNode(t *testing.T) {
	p := dom.NewElementNS(htmlSpace, "p")
	for _, kind := range []dom.Kind{dom.KindDocument, dom.KindFragment} {
		assert.Panics(t, func() { p.Append(dom.NewOfKind(kind, "", "")) })
	}
	assert.Panics(t, func() { dom.NewOfKind(dom.KindComment, "", "").Append(p) })
	assert.Nil(t, p.Parent())
}

func TestATemplateHoldsItsContentApart(t *testing.T) {
	template := dom.NewElementNS(htmlSpace, "template")
	content := dom.ContentOf(template)
	content.Append(dom.NewElementNS(htmlSpace, "li"))

	assert.Equal(t, dom.KindFragment, dom.KindOf(content))
	assert.Same(t, content, dom.ContentOf(template))
	assert.Nil(t, content.Parent())
	assert.Nil(t, dom.FirstChild(template))

	assert.Nil(t, dom.ContentOf(dom.NewElementNS(svgSpace, "template")))
	assert.Nil(t, dom.ContentOf(dom.NewElementNS(htmlSpace, "div")))
	assert.Nil(t, dom.ContentOf(dom.NewOfKind(dom.KindInstruction, "template", "")))
}
