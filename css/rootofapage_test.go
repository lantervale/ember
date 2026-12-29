package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/dom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
	"github.com/lantervale/ember/ui/selector"
)

// rootCase is an element, made in Go and by a script of Chrome's, and whether it is a page's :root.
type rootCase struct {
	name   string
	made   func() *ui.Node
	script string
	want   bool
}

// rootCases are answered by Chrome 158.
func rootCases() []rootCase {
	pagesTop := func() *ui.Node {
		page, top := dom.NewOfKind(dom.KindDocument, "", ""), dom.NewElement("html")
		page.Append(dom.NewOfKind(dom.KindComment, "", "c"), top)

		return top
	}
	holding := func(holder, held *ui.Node) *ui.Node {
		holder.Append(held)

		return held
	}

	return []rootCase{
		{
			"a page's html",
			pagesTop,
			`document.documentElement`,
			true,
		},
		{
			"its body",
			func() *ui.Node { return holding(pagesTop(), dom.NewElement("body")) },
			`document.body`,
			false,
		},
		{
			"the root of a page nobody shows",
			func() *ui.Node {
				return holding(dom.NewOfKind(dom.KindDocument, "", ""), dom.NewElementNS("urn:other", "top"))
			},
			`new DOMParser().parseFromString("<top xmlns='urn:other'/>", "text/xml").documentElement`,
			true,
		},
		{
			"an html taken out of its page",
			func() *ui.Node {
				top := pagesTop()
				top.Remove()

				return top
			},
			`(() => { const page = document.implementation.createHTMLDocument(""), top = page.documentElement;
				top.remove(); return top; })()`,
			false,
		},
		{
			"an element in no page",
			func() *ui.Node { return dom.NewElement("div") },
			`document.createElement("div")`,
			false,
		},
		{
			"what it holds",
			func() *ui.Node { return holding(dom.NewElement("div"), dom.NewElement("p")) },
			`document.createElement("div").appendChild(document.createElement("p"))`,
			false,
		},
		{
			"what a fragment holds",
			func() *ui.Node {
				return holding(dom.NewOfKind(dom.KindFragment, "", ""), dom.NewElement("div"))
			},
			`document.createDocumentFragment().appendChild(document.createElement("div"))`,
			false,
		},
		{
			"what a shadow root holds",
			func() *ui.Node { return holding(dom.AttachShadow(dom.NewElement("div")), dom.NewElement("div")) },
			`document.createElement("div").attachShadow({ mode: "open" }).appendChild(document.createElement("div"))`,
			false,
		},
	}
}

func TestOnlyThePageHasARoot(t *testing.T) {
	read, err := css.ParseSelectors(":root")
	assert.NoError(t, err)

	for _, c := range rootCases() {
		t.Run(c.name, func(t *testing.T) {
			n := c.made()

			assert.Equal(t, c.want, read[0].Matches(n), "read from text")
			assert.Equal(t, c.want, selector.Any().Root().Matches(n), "written in Go")
		})
	}
}

// TestTheHTMLOfAnAppsDocumentIsItsRoot has a Document that made its own html: no document node
// holds it.
func TestTheHTMLOfAnAppsDocumentIsItsRoot(t *testing.T) {
	loose := html.Div()
	d := usual.Document(css.CSS(`:root { --gap: 3px } div:root { --gap: 9px }`))
	d.Body().Append(loose)

	gap, _ := css.ComputedValue(d, loose, "--gap")
	assert.Equal(t, "3px", gap)

	root := selector.Any().Root()
	assert.True(t, root.Matches(d.HTML()))
	assert.False(t, root.Matches(d.Body()))

	loose.Remove()
	assert.False(t, root.Matches(loose), "once it is out of the page")
}
