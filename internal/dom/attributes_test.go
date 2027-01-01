package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// written is n's attributes as text, in order.
func written(n *dom.Node) string {
	text := ""
	for _, a := range dom.AttributesOf(n) {
		text += " " + a.Name + `="` + a.Value + `"`
	}

	return text
}

func TestAttributesAreKeptAsWritten(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	n.SetAttr("title", "a tip")
	n.SetAttr("class", "  one two\n one ")
	n.SetAttr("id", "")
	n.SetAttr("style", "color:red;;")

	assert.Equal(t, " title=\"a tip\" class=\"  one two\n one \" id=\"\" style=\"color:red;;\"", written(n))
	class, _ := n.Attr("class")
	assert.Equal(t, "  one two\n one ", class)
	_, has := n.Attr("id")
	assert.True(t, has, "an empty one is there")
	assert.Equal(t, []dom.Attr{{Name: "title", Value: "a tip"}}, dom.OtherAttrs(n))
}

func TestAClassAddedOrTakenAwayIsWrittenInTheAttribute(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	n.SetAttr("class", " one  two ")

	n.AddClass("two")
	assert.Equal(t, ` class=" one  two "`, written(n), "it had it")
	n.AddClass("three")
	assert.Equal(t, ` class="one two three"`, written(n))
	n.RemoveClass("one")
	assert.Equal(t, []string{"two", "three"}, dom.ClassNames(n))
	assert.Equal(t, ` class="two three"`, written(n))
}

func TestAnAttributeTakenAwayLeavesNothingOfIt(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	for _, name := range []string{"id", "class", "style", "title"} {
		n.SetAttr(name, "x")
		n.RemoveAttr(name)
		_, has := n.Attr(name)
		assert.False(t, has, name)
	}

	n.SetAttr("id", "x")
	n.RemoveAttr("id")

	assert.Empty(t, written(n))
	assert.Empty(t, n.ID())
	assert.Empty(t, dom.ClassNames(n))
	assert.Zero(t, dom.IDHash(n))
}

// Writing what is there already, or taking away what is not, has nothing styled again.
func TestAnAttributeThatDoesNotChangeMarksNothing(t *testing.T) {
	t.Parallel()
	n := dom.NewElement(dom.Div)
	for _, name := range []string{"id", "class", "style", "title"} {
		n.SetAttr(name, "x")
		dom.Data(n).Dirty = 0

		n.SetAttr(name, "x")
		assert.Zero(t, dom.Data(n).Dirty, "%s written again", name)

		n.RemoveAttr(name)
		dom.Data(n).Dirty = 0
		n.RemoveAttr(name)
		assert.Zero(t, dom.Data(n).Dirty, "%s taken away again", name)
	}
}
