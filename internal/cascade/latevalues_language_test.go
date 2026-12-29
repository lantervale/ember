package cascade_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/internal/cascade"
	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/conditions"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

func element(tag dom.Tag, classes []string, children ...*dom.Node) *dom.Node {
	n := dom.NewElement(tag)
	for _, class := range classes {
		n.AddClass(class)
	}
	n.Append(children...)

	return n
}

func styleIn(n *dom.Node) *computed.Computed { return dom.Data(n).Style }

// Elements holding one custom property map share each var() value
// substituted for them, shorthands expanded once; one whose value reads
// the element (attr()) or whose map differs substitutes its own.
func TestElementsHoldingOneMapShareTheirSubstitutedValues(t *testing.T) {
	item := func(classes ...string) *dom.Node {
		return element(dom.Li, append([]string{"item"}, classes...), dom.NewText("x"))
	}
	a, b, read, other := item(), item(), item("read"), item("other")
	read.SetAttr("data-n", "7")
	list := element(dom.Ul, []string{"list"}, a, b, read, other)
	for _, n := range []*dom.Node{a, b, read, other} {
		n.SetAttr("lang", "en")
	}
	sheet, warns := css.Parse("late.css", `
.list {
	--pad: 4px;
}

.item {
	padding: var(--pad) 1px;
	width: var(--pad);
}

.read {
	height: calc(attr(data-n type(<number>)) * var(--pad));
}

.other {
	--pad: 6px;
}
`)
	require.Empty(t, warns)
	tr := cascade.NewTransitions()
	tr.BrowserSheets()
	tr.SetMedia(conditions.Media{Width: 1280, Height: 800, Resolution: 1})
	tr.Compute(element(dom.HTML, nil, element(dom.Body, nil, list)), []*rules.Sheet{sheet})

	for _, n := range []*dom.Node{a, b, read} {
		pad, width := styleIn(n).Padding, styleIn(n).Size.Width
		if pad.Top != computed.Px(4) || pad.Left != computed.Px(1) || width != computed.Px(4) {
			t.Errorf("%s: padding %v, width %v", dom.ClassNames(n), pad, width)
		}
	}
	if styleIn(other).Padding.Top != computed.Px(6) || styleIn(other).Size.Width != computed.Px(6) {
		t.Errorf("the other item: padding %v, width %v", styleIn(other).Padding, styleIn(other).Size.Width)
	}
	if styleIn(read).Size.Height != computed.Px(28) {
		t.Errorf("the reading item's height is %v, want 28px", styleIn(read).Size.Height)
	}
	// a, b and read hold one map and the other item its own: a's padding
	// and width are kept, and the other's, as late values settled (late.go,
	// lateshorthand.go); the reading item's height, which reads attr(), is
	// not. The padding shorthand is asked once a longhand, so a finds its
	// own three times after the first, b and read four times each and the
	// width once each, the other item its padding three times.
	kept, found := tr.SubstitutedValues()
	assert.Equal(t, 4, kept, "values kept")
	assert.Equal(t, 16, found, "substituted values found again")
}
