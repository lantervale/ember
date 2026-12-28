package cascade

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/internal/rules"
)

// A frame that changes one row of a long table asks that row alone what its cells asked of
// it: each row keeps an answer that is wrong here, which it drops as soon as it is asked.
func TestOnlyAnElementThatChangedIsAskedForItsChildren(t *testing.T) {
	changed, other := el(dom.Div, "", ""), el(dom.Div, "", "")
	root := page(changed, other)
	tr := NewUsualTransitions()
	tr.Compute(root, nil)

	ofHovered := rules.OfParent(rules.Condition{State: dom.Hover}).Parents[0]
	for _, row := range []*dom.Node{changed, other} {
		wrong := &askedBelow{}
		wrong.answers = append(wrong.answers, parentAnswer{asked: ofHovered, holds: true})
		dom.Data(row).SetAskedBelow(wrong)
	}

	changed.SetAttr("aria-selected", "true")
	tr.Compute(root, nil)

	assert.Empty(t, askedBelowOf(changed).answers)
	assert.Len(t, askedBelowOf(other).answers, 1)
}
