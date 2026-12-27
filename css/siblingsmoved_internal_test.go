package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

func TestASiblingRemovedCountsAgainInValuesAndKeyframes(t *testing.T) {
	target := el(dom.Div, "target")
	gone := el(dom.Div, "gone")
	root := page(gone, el(dom.Div, "other"), target)
	sheets := []*Sheet{sheet(t, `
@property --n { syntax: "<integer>"; initial-value: 0; inherits: false }
@keyframes place {
	from {
		--n: sibling-index();
		top: calc(10px * sibling-index());
		left: calc(10px * sibling-count());
	}
}
#target { animation: place 1s step-end; right: calc(1px * var(--n)) }
#target::before { content: ""; animation: place 1s step-end }
#other { width: calc(10px * sibling-index()) }`)}
	tr := NewTransitions()

	tr.Compute(root, sheets)
	assert.InDelta(t, 30, shown(target).Inset.Top.Px, 0)
	assert.InDelta(t, 30, shown(target).Inset.Left.Px, 0)
	assert.InDelta(t, 3, shown(target).Inset.Right.Px, 0)
	assert.InDelta(t, 30, shown(dom.Data(target).Before).Inset.Top.Px, 0)

	gone.Parent().Remove(gone)
	tr.Compute(root, sheets)
	assert.InDelta(t, 20, shown(target).Inset.Top.Px, 0, "its place in a keyframe")
	assert.InDelta(t, 20, shown(target).Inset.Left.Px, 0, "their count in a keyframe")
	assert.InDelta(t, 2, shown(target).Inset.Right.Px, 0, "a registered property a keyframe sets")
	assert.InDelta(t, 20, shown(dom.Data(target).Before).Inset.Top.Px, 0, "a keyframe of ::before")
}

func TestARegisteredPropertyCountsSiblingsInsideParentheses(t *testing.T) {
	for _, c := range []struct{ syntax, initial, declared, want string }{
		{"<length-percentage>", "0px", "calc((sibling-index() * 8px) + (sibling-count() * 5%))", "calc(10% + 16px)"},
		{"<length>", "0px", "calc((sibling-index() - 1) * 10px)", "10px"},
		{"<number>", "0", "calc(((sibling-count())) * 2)", "4"},
	} {
		target := el(dom.Div, "target")
		root := page(el(dom.Div, "other"), target)
		src := "@property --x { syntax: \"" + c.syntax + "\"; initial-value: " + c.initial + "; inherits: false }\n" +
			"#target { --x: " + c.declared + " }"

		tr := NewTransitions()
		tr.Compute(root, []*Sheet{sheet(t, src)})
		got, _ := dom.Data(target).Style.Customs.Get("--x")
		assert.Equal(t, c.want, customValueText(got.Value), c.declared)
	}
}
