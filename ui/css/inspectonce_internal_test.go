package css

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// manyCustoms is a sheet defining n custom properties on the root, as a
// design system's tokens do, and using a few of them.
func manyCustoms(n int) string {
	var b strings.Builder
	b.WriteString(":root {")
	for i := range n {
		b.WriteString(" --token-" + strconv.Itoa(i) + ": calc(" + strconv.Itoa(i) + "px + var(--token-0, 1px));")
	}
	b.WriteString(" } p { margin-left: var(--token-7); overflow: hidden; position: relative; }")
	return b.String()
}

// Reading several properties of an element sets its cascade up once, the
// rules it matches and its custom properties: getComputedStyle asks for
// one property at a time, and a page with hundreds of custom properties
// paid for them all at each.
func TestReadingAnElementsPropertiesSetsItsCascadeUpOnce(t *testing.T) {
	p := el(dom.P, "p")
	root := page(p)
	sheets := []*Sheet{sheet(t, manyCustoms(300))}
	tr := NewTransitions()
	tr.Compute(root, sheets)

	before := tr.inspected
	for _, name := range []string{"overflow-x", "position", "margin-left", "display", "transform", "direction"} {
		Inspect(tr.Element(p)).ComputedValue(name)
	}
	assert.LessOrEqual(t, tr.inspected-before, 3, "six reads set the cascade up once for p and its ancestors, "+
		"what direction inherits from")
	before = tr.inspected
	for _, name := range []string{"overflow-y", "z-index", "margin-right", "contain", "will-change", "color"} {
		Inspect(tr.Element(p)).ComputedValue(name)
	}
	assert.Equal(t, 0, tr.inspected-before, "six more set nothing up again")

	value, _ := Inspect(tr.Element(p)).ComputedValue("margin-left")
	assert.Equal(t, "8px", value)
}

// A computed value read again follows what changed since, though no
// restyle ran between: a sibling's class a selector reads, the media,
// and an animation as it steps (and restyles, as a document does before
// it reads).
func TestAComputedValueReadAgainFollowsWhatChanged(t *testing.T) {
	a, p := el(dom.Div, "a"), el(dom.P, "p")
	root := page(a, p)
	sheets := []*Sheet{sheet(t, `.on + p { overflow: hidden }
@media (min-width: 500px) { p { position: relative } }
@keyframes k { from { anchor-name: none } to { anchor-name: --foo } }
p.go { animation: k 10s linear }`)}
	tr := NewTransitions()
	tr.SetMedia(Media{Width: 400, Height: 300})
	tr.Compute(root, sheets)

	read := func(name string) string {
		v, _ := Inspect(tr.Element(p)).ComputedValue(name)
		return v
	}
	assert.Equal(t, "visible", read("overflow-x"))
	assert.Equal(t, "static", read("position"))
	assert.Equal(t, "none", read("anchor-name"))

	a.AddClass("on")
	assert.Equal(t, "hidden", read("overflow-x"), "a sibling's class")

	tr.SetMedia(Media{Width: 600, Height: 300})
	assert.Equal(t, "relative", read("position"), "the media")

	p.AddClass("go")
	tr.Compute(root, sheets)
	tr.Step(2)
	tr.Compute(root, sheets)
	assert.Equal(t, "none", read("anchor-name"), "an animation's first half")
	tr.Step(5)
	tr.Compute(root, sheets)
	assert.Equal(t, "--foo", read("anchor-name"), "and its second, once it steps on")
}

// A computed value read again follows its container's size: a query
// answered anew changes it, as the document requeries and restyles
// before it reads.
func TestAComputedValueReadAgainFollowsItsContainer(t *testing.T) {
	box, p := el(dom.Div, "box"), el(dom.P, "p")
	box.Append(p)
	root := page(box)
	sheets := []*Sheet{sheet(t, `#box { container-type: inline-size }
@container (min-width: 300px) { p { z-index: 3 } }`)}
	tr := NewTransitions()
	tr.Compute(root, sheets)
	read := func() string {
		v, _ := Inspect(tr.Element(p)).ComputedValue("z-index")
		return v
	}
	requery(tr, root, sheets, boxes{box: {200, 100}})
	assert.Equal(t, "auto", read())

	requery(tr, root, sheets, boxes{box: {400, 100}})
	assert.Equal(t, "3", read(), "the container grew")

	requery(tr, root, sheets, boxes{box: {200, 100}})
	assert.Equal(t, "auto", read(), "and shrank")
}
