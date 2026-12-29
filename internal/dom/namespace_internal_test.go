package dom

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	feed  = "http://www.w3.org/2005/Atom"
	other = "urn:other"
)

func TestTheCaseOfNamesCountsOutsideHTML(t *testing.T) {
	assert.False(t, NewElementNS(namespaceHTML, "div").ExactNames())
	for _, space := range []string{namespaceSVG, namespaceMathML, feed, ""} {
		n := NewElementNS(space, "div")

		assert.True(t, n.ExactNames(), space)
		n.SetExactNames(false)
		assert.True(t, n.ExactNames(), space)
		assert.Equal(t, space, NamespaceOf(n), "as before")
	}

	n := NewElement(Div)
	n.SetExactNames(true)
	assert.Equal(t, namespaceHTML, NamespaceOf(n), "in an XML document, still of HTML")
	n.SetExactNames(false)
	assert.False(t, n.ExactNames())
}

func TestAnAttributeWithANamespaceMarksItsElement(t *testing.T) {
	n := NewElement(Svg)
	for _, change := range []struct {
		name string
		do   func()
		keys []string
	}{
		{"set", func() { SetAttrNS(n, namespaceXLink, "xlink:href", "1") }, []string{"[xlink:href", "[href"}},
		{"set again", func() { SetAttrNS(n, namespaceXLink, "xlink:href", "1") }, nil},
		{"another value", func() { SetAttrNS(n, namespaceXLink, "xlink:href", "2") }, []string{"[xlink:href", "[href"}},
		{"by its name", func() { n.SetAttr("xlink:href", "3") }, []string{"[xlink:href", "[href"}},
		{
			"another prefix",
			func() { ReplaceAttrNS(n, namespaceXLink, "l:href", "3") },
			[]string{"[xlink:href", "[href", "[l:href"},
		},
		{"taken away", func() { RemoveAttrNS(n, namespaceXLink, "href") }, []string{"[l:href", "[href"}},
		{"not there", func() { RemoveAttrNS(n, namespaceXLink, "href") }, nil},
	} {
		clean(n)
		Data(n).Changed = nil

		change.do()

		assert.Equal(t, change.keys, Data(n).Changed, change.name)
		assert.Equal(t, change.keys != nil, Data(n).Dirty&DirtyStyle != 0, change.name)
	}
}

func TestANamespaceIsKeptOnceAndItsPlaceStays(t *testing.T) {
	n := NewElement(Div)
	SetAttrNS(n, feed, "f:a", "1")
	SetAttrNS(n, other, "o:a", "2")
	SetAttrNS(n, feed, "f:b", "3")
	assert.Equal(t, []string{feed, other}, Data(n).Namespaces())

	RemoveAttrNS(n, feed, "a")
	RemoveAttrNS(n, feed, "b")

	value, has := AttrNS(n, other, "a")
	assert.True(t, has)
	assert.Equal(t, "2", value)
}

// TestANamespaceEmberKnowsIsNotWrittenInTheNode holds that a page of HTML and SVG pays nothing
// for them.
func TestANamespaceEmberKnowsIsNotWrittenInTheNode(t *testing.T) {
	n := NewElementNS(namespaceSVG, "use")
	SetAttrNS(n, namespaceXLink, "xlink:href", "#a")

	assert.Nil(t, Data(n).rare)
}
