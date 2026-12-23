package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/ui/internal/computed"
	"github.com/lantervale/ember/ui/internal/dom"
)

// placed is an element that is only its place among its siblings, with the
// custom properties it holds.
type placed struct {
	index, count int
	vars         customs
}

func (p placed) Custom(name string) (any, bool) { return p.vars.Custom(name) }
func (placed) Environment(string) (any, bool)   { return nil, false }
func (placed) Attribute(string) (string, bool)  { return "", false }
func (p placed) SiblingPlace() (int, int)       { return p.index, p.count }

func TestALateWidthAsksTheElementItsPlaceAmongItsSiblings(t *testing.T) {
	t.Parallel()

	index, ok := lateWidth(t, "width: calc(sibling-index() * 10px)").For(placed{index: 2, count: 3})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(2 * 10px)"), index.Specified)

	count, ok := lateWidth(t, "width: calc(sibling-count() * 10px)").For(placed{index: 2, count: 3})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(3 * 10px)"), count.Specified)

	through := placed{index: 2, count: 3, vars: customs{"--w": "calc(sibling-index() * 10px)"}}
	viaVariable, ok := lateWidth(t, "width: var(--w)").For(through)
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(2 * 10px)"), viaVariable.Specified,
		"a variable holds the function, the element answers it")

	fallback, ok := lateWidth(t, "width: var(--none, calc(sibling-count() * 1px))").For(placed{index: 1, count: 4})
	require.True(t, ok)
	assert.Equal(t, lengthOf(t, "calc(4 * 1px)"), fallback.Specified)
}

func TestOnlyTheBareSiblingFunctionsAreLateAtParse(t *testing.T) {
	t.Parallel()

	late := map[string]bool{
		"width: calc(sibling-index() * 10px)":             true,
		"width: calc(sibling-count() * 10px)":             true,
		"width: calc(sibling-index(1) * 10px)":            false,
		"width: calc(random(1px, 2px) * sibling-index())": false,
	}
	for text, isLate := range late {
		d := declaration(t, text)
		if isLate {
			assert.NotNil(t, d.Late(), text)
		} else {
			assert.Nil(t, d.Late(), text)
		}
	}
}

func TestASiblingWidthComputesAsSubstitutingDid(t *testing.T) {
	t.Parallel()
	sh, warns := Parse("siblings.css", `
		.i { width: calc(sibling-index() * 10px) }
		.n { width: calc(sibling-count() * 10px) }
	`, Browser())
	require.Empty(t, warns)
	a, b, c := el(dom.Div, "a", "i"), el(dom.Div, "b", "i"), el(dom.Div, "c", "n")
	parent := with(el(dom.Div, "p"), a, dom.NewText("between"), b, c)
	Compute(page(parent), []*Sheet{sh})

	assert.Equal(t, float32(10), styleOf(a).Size.Width.Px)
	assert.Equal(t, float32(20), styleOf(b).Size.Width.Px, "a text between counts for nothing")
	assert.Equal(t, float32(30), styleOf(c).Size.Width.Px, "three elements")
	assert.Equal(t, computed.Fixed, styleOf(c).Size.Width.Kind)
}

func TestASiblingWidthIsTheElementsOwn(t *testing.T) {
	sh, warns := Parse("siblings.css", ".i { width: calc(sibling-index() * 10px) }", Browser())
	require.Empty(t, warns)
	settled := countingWidth(t, sh)
	a, b := el(dom.Div, "a", "i"), el(dom.Div, "b", "i")
	root := page(a, b)
	tr := NewTransitions()

	tr.Compute(root, []*Sheet{sh})
	assert.Equal(t, float32(10), styleOf(a).Size.Width.Px)
	assert.Equal(t, float32(20), styleOf(b).Size.Width.Px, "alike but for the place: no style shared")
	assert.Equal(t, 2, *settled, "settled on each element")
	for _, e := range tr.vars.subs.entries {
		assert.False(t, e.isSettled, "a place's answer is kept for no other element")
	}
}

// A variable's value is final: what it holds is answered for the sibling
// functions and nothing else, so a value that is itself a var() reads as
// one, instead of being followed again without end.
func TestAVariablesValueIsNotFollowedAgain(t *testing.T) {
	t.Parallel()
	el := placed{index: 1, count: 1, vars: customs{"--w": "var(--w)", "--v": "calc(sibling-index() * var(--w))"}}

	_, ok := lateWidth(t, "width: var(--w)").For(el)
	assert.False(t, ok, "a var() is no width")
	_, ok = lateWidth(t, "width: var(--v)").For(el)
	assert.False(t, ok, "the sibling function is answered, the var() left")
}
