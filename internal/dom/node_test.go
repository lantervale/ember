package dom //nolint:testpackage // tests unexported internals

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func clean(nodes ...*Node) {
	for _, n := range nodes {
		Walk(n, func(d *Node) bool { Data(d).Dirty = 0; return true })
	}
}

func TestAppendOfAnAncestorSaysWhichAndWhere(t *testing.T) {
	outer, middle, inner := NewElement(Section), NewElement(Div), NewElement(Span)
	outer.Append(middle)
	middle.Append(inner)

	assert.PanicsWithValue(t, "ui: Append to a span: node 2 of 2 is a section that holds it", func() {
		inner.Append(NewText("a"), outer)
	})
	assert.Nil(t, outer.Parent())
	assert.Same(t, middle, inner.Parent())
}

func TestAppendOfANodeToItselfPanics(t *testing.T) {
	alone := NewElement(Div)

	assert.PanicsWithValue(t, "ui: Append to a div: node 1 of 1 is that div itself", func() {
		alone.Append(alone)
	})
	assert.Nil(t, alone.Parent())
	assert.Empty(t, alone.Children())
}

func TestAppendOfATableToItsOwnRowLeavesTheTreeAsItWas(t *testing.T) {
	table, row := NewElement(Table), NewElement(Tr)
	row.Apply(table)
	body := row.Parent()

	assert.PanicsWithValue(t, "ui: Append to a tr: node 1 of 1 is a table that holds it", func() {
		row.Append(table)
	})
	assert.Same(t, body, row.Parent())
	assert.Same(t, table, body.Parent())
}

func TestAppendReparentsAndMarksTheAncestors(t *testing.T) {
	a, b, c := NewElement(Div), NewElement(Section), NewElement(Span)
	a.Append(b)
	a.Append(c)
	b.Append(c)
	clean(a)
	assert.True(t, slices.Equal([]*Node{b}, a.Children()))
	assert.Same(t, b, c.Parent())

	c.AddClass("x")
	assert.Equal(t, DirtyStyle|DirtyTree, Data(c).Dirty)
	assert.Equal(t, DirtyDescendant, Data(b).Dirty)
	assert.Equal(t, DirtyDescendant, Data(a).Dirty)
}

func TestSettersMarkOnlyRealChanges(t *testing.T) {
	n := NewElement(Div)
	n.SetAttr("type", "text")
	n.AddClass("a")
	SetState(n, Hover, true)
	n.SetAttr("style", "")
	clean(n)
	n.SetAttr("type", "text")
	n.AddClass("a")
	SetState(n, Hover, true)
	n.SetAttr("style", "")
	assert.Zero(t, Data(n).Dirty)
}

func TestAttrReadsIDClassAndStyleToo(t *testing.T) {
	n := NewElement(Input)
	n.SetAttr("id", "solid")
	n.SetAttr("class", "a  b")
	n.SetAttr("style", "width: 4px")
	n.SetAttr("type", "checkbox")
	for name, want := range map[string]string{"id": "solid", "class": "a  b", "style": "width: 4px", "type": "checkbox"} {
		v, ok := n.Attr(name)
		assert.True(t, ok, name)
		assert.Equal(t, want, v, name)
	}
	assert.True(t, n.HasClass("b"))
	n.RemoveClass("a")
	assert.Equal(t, []string{"b"}, ClassNames(n))
}

func TestTextIsTheSubtreesText(t *testing.T) {
	p := NewElement(P)
	p.Append(NewText("a "), NewElement(Strong))
	p.Children()[1].SetText("b")
	assert.Equal(t, "a b", p.Text())
	p.SetText("c")
	assert.Equal(t, "c", p.Text())
	assert.Len(t, p.Children(), 1)
}

func TestTagNames(t *testing.T) {
	for tag := HTML; tag < Unknown; tag++ {
		got, ok := TagNamed(tag.String())
		assert.True(t, ok)
		assert.Equal(t, tag, got)
	}
	_, ok := TagNamed("marquee")
	assert.False(t, ok)
	assert.True(t, Input.Void())
}

func TestANamedElementIsOfTheUnknownTagAndCarriesItsName(t *testing.T) {
	marquee := NewNamedElement("MARQUEE")
	div := NewElement(Div)

	assert.Equal(t, Unknown, TagOf(marquee))
	assert.Equal(t, "marquee", marquee.TagName(), "its own name, in lower case")
	assert.Equal(t, "div", div.TagName(), "a tag's name")
	assert.Equal(t, "", Unknown.String(), "the tag alone has no name")
	_, ok := TagNamed("")
	assert.False(t, ok)
}

func TestAShadowIsOutsideTheChildren(t *testing.T) {
	n := NewElement(Input)
	clean(n)
	SetShadow(n, "Heron", false)
	s := Data(n).Shadow()
	assert.Equal(t, "Heron", s.Text())
	assert.Same(t, n, s.Parent())
	assert.Empty(t, n.Children())
	assert.Equal(t, DirtyLayout, Data(n).Dirty)

	clean(n)
	SetShadow(n, "Heron", false)
	assert.Zero(t, Data(n).Dirty)
	SetShadow(n, "who", true)
	assert.True(t, Data(n).Placeholder())
	assert.Same(t, s, Data(n).Shadow())
}

func TestAppendPutsARowAndAColExactlyThere(t *testing.T) {
	table, row, col := NewElement(Table), NewElement(Tr), NewElement(Col)

	table.Append(col, row)

	assert.Equal(t, []*Node{col, row}, table.Children())
}

func TestANilNodeAmongOptionsIsRefusedByName(t *testing.T) {
	var none *Node

	assert.PanicsWithValue(t, "ui: Append to a table: node 1 of 1 is nil", func() {
		none.Apply(NewElement(Table))
	})
}

func TestRowsWrittenInATableGoInATbody(t *testing.T) {
	table, head, a, b := NewElement(Table), NewElement(Thead), NewElement(Tr), NewElement(Tr)
	head.Apply(table)
	a.Apply(table)
	b.Apply(table)
	require.Len(t, table.Children(), 2)
	body := table.Children()[1]
	assert.Equal(t, Tbody, TagOf(body))
	assert.True(t, slices.Equal([]*Node{a, b}, body.Children()), "one implied tbody for consecutive rows")

	c := NewElement(Tr)
	head.Append(c)
	assert.Same(t, head, c.Parent(), "rows in a section stay there")
}

func TestAMarkReachesTheRootPastAFlaggedAncestor(t *testing.T) {
	a, b, c := NewElement(Div), NewElement(Section), NewElement(Span)
	a.Append(b)
	b.Append(c)
	clean(a)
	Data(b).Dirty = DirtyDescendant

	c.AddClass("x")
	assert.Equal(t, DirtyDescendant, Data(a).Dirty, "the root tells whether anything below changed")
}

func TestSettingAnElementsTextToWhatItHoldsChangesNothing(t *testing.T) {
	root := NewElement(Div)
	span := NewElement(Span)
	root.Append(span)
	span.SetText("HP 40")
	text := span.Children()[0]
	clean := func() {
		for _, n := range []*Node{root, span, text} {
			Data(n).Dirty = 0
		}
	}
	clean()
	span.SetText("HP 40")
	assert.Zero(t, Data(root).Dirty, "nothing to restyle or lay out")
	assert.Same(t, text, span.Children()[0], "the same text node kept")

	span.SetText("HP 39")
	assert.Same(t, text, span.Children()[0], "a new string changes the text node in place")
	assert.Equal(t, "HP 39", span.Text())
	assert.NotZero(t, Data(text).Dirty&DirtyLayout, "which lays out again")
	assert.NotZero(t, Data(root).Dirty&DirtyDescendant)
}

func TestColsWrittenInATableGoInAColgroup(t *testing.T) {
	table := NewElement(Table)
	a, b := NewElement(Col), NewElement(Col)
	a.Apply(table)
	b.Apply(table)
	require.Len(t, table.Children(), 1)
	group := table.Children()[0]
	assert.Equal(t, Colgroup, TagOf(group))
	assert.True(t, slices.Equal([]*Node{a, b}, group.Children()), "one implied colgroup for consecutive cols")
	assert.True(t, Col.Void())
	tag, ok := TagNamed("colgroup")
	assert.True(t, ok)
	assert.Equal(t, Colgroup, tag)
}

func TestAnElementKeepsWhetherItIsEmpty(t *testing.T) {
	div, span := NewElement(Div), NewElement(Span)
	assert.True(t, StateOf(div).Has(Empty))
	text := NewText("")
	div.Append(text)
	assert.True(t, StateOf(div).Has(Empty), "empty text leaves it empty")
	clean(div)
	text.SetText("x")
	assert.False(t, StateOf(div).Has(Empty))
	assert.Equal(t, DirtyState|DirtyDescendant, Data(div).Dirty, "a state css reads, with no style of its own to redo")
	text.Remove()
	assert.True(t, StateOf(div).Has(Empty))
	div.Append(span)
	assert.False(t, StateOf(div).Has(Empty))
	div.SetText("")
	assert.True(t, StateOf(div).Has(Empty))
}

func TestTheRootKeepsTheLanguageAndWhatCssMustRedo(t *testing.T) {
	root, kid := NewElement(HTML), NewElement(Body)
	root.Append(kid)
	clean(root)
	Data(root).Changed = nil
	SetLanguage(root, "fr")
	assert.Equal(t, "fr", Data(root).Language())
	assert.Equal(t, DirtyStyle|DirtyTree, Data(root).Dirty)
	assert.Equal(t, []string{"[lang"}, Data(root).Changed)
	clean(root)
	Invalidate(kid, ":has")
	assert.Equal(t, DirtyStyle|DirtyTree, Data(kid).Dirty)
	assert.Equal(t, DirtyDescendant, Data(root).Dirty)
	assert.Contains(t, Data(kid).Changed, ":has")
}
