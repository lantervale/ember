package dom_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/dom"
)

// slotNamed is a slot of HTML, of that name, "" for the one without.
func slotNamed(name string) *dom.Node {
	slot := dom.NewElement("slot")
	if name != "" {
		slot.SetAttr("name", name)
	}

	return slot
}

func askingFor(slot, tag string) *dom.Node {
	n := dom.NewElement(tag)
	n.SetAttr("slot", slot)

	return n
}

func TestAShadowTreeHangsOnItsHostAndIsNoneOfItsChildren(t *testing.T) {
	host := dom.NewElement("div")
	host.Append(dom.NewText("light"))
	assert.Nil(t, dom.ShadowOf(host))

	root := dom.AttachShadow(host)
	inside := dom.NewElement("p")
	inside.SetAttr("id", "inside")
	root.Append(inside)
	inside.Append(dom.NewText("shadow"))

	assert.Equal(t, dom.KindFragment, dom.KindOf(root))
	assert.Same(t, root, dom.ShadowOf(host))
	assert.Same(t, host, dom.HostOf(root))
	assert.Nil(t, root.Parent())

	assert.Equal(t, "light", host.Text())
	assert.Len(t, host.Children(), 1)
	assert.Nil(t, host.ByID("inside"))
	assert.Same(t, inside, root.ByID("inside"))
	for d := range host.Descendants() {
		assert.True(t, d.IsText(), "the shadow tree is walked from its root alone")
	}
}

func TestAShadowTreeGoesWhereItsHostGoes(t *testing.T) {
	one, other := dom.NewElement("div"), dom.NewElement("div")
	host := dom.NewElement("span")
	one.Append(host)
	root := dom.AttachShadow(host)

	other.Append(host)
	assert.Same(t, root, dom.ShadowOf(host))

	host.Remove()
	assert.Same(t, host, dom.HostOf(root))
}

func TestANodeThatIsNoShadowRootHasNoHost(t *testing.T) {
	template := dom.NewElement("template")
	host := dom.NewElement("div")
	inside := dom.NewElement("p")
	dom.AttachShadow(host).Append(inside)

	for name, n := range map[string]*dom.Node{
		"a host":                 host,
		"a node of the tree":     inside,
		"a fragment":             dom.NewOfKind(dom.KindFragment, "", ""),
		"a template's content":   dom.ContentOf(template),
		"a document":             dom.NewOfKind(dom.KindDocument, "", ""),
		"a text":                 dom.NewText("words"),
		"a template of the page": template,
	} {
		assert.Nil(t, dom.HostOf(n), name)
	}
}

func TestAShadowTreeIsGivenOnceAndToAnElement(t *testing.T) {
	host := dom.NewElement("div")
	dom.AttachShadow(host)

	assert.PanicsWithValue(t, "dom: AttachShadow: the div has a shadow tree already", func() {
		dom.AttachShadow(host)
	})
	assert.PanicsWithValue(t, "dom: AttachShadow: a #text is no element", func() {
		dom.AttachShadow(dom.NewText("words"))
	})
	assert.Panics(t, func() { dom.AttachShadow(dom.NewOfKind(dom.KindFragment, "", "")) })
	assert.NotPanics(t, func() { dom.AttachShadow(dom.NewElementNS(svgSpace, "g")) })
}

func TestNothingIsPutInWhatHangsOnIt(t *testing.T) {
	above, host := dom.NewElement("main"), dom.NewElement("div")
	above.Append(host)
	root := dom.AttachShadow(host)
	inside := dom.NewElement("p")
	root.Append(inside)
	deeper := dom.AttachShadow(inside)

	for name, into := range map[string]*dom.Node{"the root": root, "below it": inside, "a tree in the tree": deeper} {
		assert.Panics(t, func() { into.Append(host) }, name)
		assert.Panics(t, func() { into.Append(above) }, name)
	}
	assert.Panics(t, func() { above.Append(root) }, "a shadow root is in no other node")
	assert.Same(t, above, host.Parent(), "what was refused stays where it was")

	template := dom.NewElement("template")
	item := dom.NewElement("li")
	dom.ContentOf(template).Append(item)
	assert.Panics(t, func() { dom.ContentOf(template).Append(template) })
	assert.Panics(t, func() { item.Append(template) })
	assert.NotPanics(t, func() { host.Append(template) })
}

func TestASlotTakesTheHostsChildrenThatAskForItsName(t *testing.T) {
	host := dom.NewElement("div")
	title := askingFor("title", "h2")
	words := dom.NewText("words")
	comment := dom.NewOfKind(dom.KindComment, "", "aside")
	plain := dom.NewElement("p")
	second := askingFor("title", "h3")
	nowhere := askingFor("none", "p")
	host.Append(title, words, comment, plain, second, nowhere)

	root := dom.AttachShadow(host)
	section := dom.NewElement("section")
	named, unnamed, again := slotNamed("title"), slotNamed(""), slotNamed("title")
	root.Append(section, again)
	section.Append(named, unnamed)

	assert.Equal(t, []*dom.Node{title, second}, dom.AssignedTo(named), "in the order of the page")
	assert.Equal(t, []*dom.Node{words, plain}, dom.AssignedTo(unnamed), "a text asks for no name")
	assert.Nil(t, dom.AssignedTo(again), "the first slot of a name takes all")

	assert.Same(t, named, dom.SlotOf(second))
	assert.Same(t, unnamed, dom.SlotOf(words))
	assert.Nil(t, dom.SlotOf(comment))
	assert.Nil(t, dom.SlotOf(nowhere))
	assert.Nil(t, dom.SlotOf(host))

	named.Remove()
	assert.Equal(t, []*dom.Node{title, second}, dom.AssignedTo(again), "worked out as the tree stands")
	assert.Nil(t, dom.AssignedTo(named), "out of the tree")

	plain.SetAttr("slot", "title")
	assert.Same(t, again, dom.SlotOf(plain))
	again.SetAttr("name", "other")
	assert.Nil(t, dom.SlotOf(plain))
}

func TestOnlyTheHostsOwnChildrenGoInItsSlots(t *testing.T) {
	host := dom.NewElement("div")
	child, below := dom.NewElement("p"), dom.NewElement("b")
	host.Append(child)
	child.Append(below)
	slot := slotNamed("")
	dom.AttachShadow(host).Append(slot)

	assert.Equal(t, []*dom.Node{child}, dom.AssignedTo(slot))
	assert.Nil(t, dom.SlotOf(below))

	alone := slotNamed("")
	host.Append(alone)
	assert.Nil(t, dom.AssignedTo(alone), "a slot out of a shadow tree takes nothing")
	assert.Same(t, slot, dom.SlotOf(alone), "and is a child as any other")
}

func TestASlotOfAnInnerTreeIsItsOwn(t *testing.T) {
	outer, inner := dom.NewElement("div"), dom.NewElement("span")
	words := dom.NewText("words")
	outer.Append(words)
	passing, last := slotNamed(""), slotNamed("")
	inner.Append(passing)
	dom.AttachShadow(outer).Append(inner)
	dom.AttachShadow(inner).Append(last)

	assert.Equal(t, []*dom.Node{words}, dom.AssignedTo(passing), "it is of the outer tree, a child of a host in it")
	assert.Equal(t, []*dom.Node{passing}, dom.AssignedTo(last))
	assert.Same(t, passing, dom.SlotOf(words))
	assert.Same(t, last, dom.SlotOf(passing))
}

func TestASlotIsAnElementOfHTMLOutOfATemplate(t *testing.T) {
	host := dom.NewElement("div")
	host.Append(dom.NewText("words"))
	template := dom.NewElement("template")
	dom.ContentOf(template).Append(slotNamed(""))
	drawn := dom.NewElementNS(svgSpace, "slot")
	slot := slotNamed("")

	dom.AttachShadow(host).Append(template, drawn, slot)

	assert.Nil(t, dom.AssignedTo(drawn))
	assert.Len(t, dom.AssignedTo(slot), 1)
}
