package css //nolint:testpackage // holds the unexported test helper sheet and reads computed styles off dom

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// The matcher ranks the declarations of one rule by group, a level each (0.5 µs of a
// hover restyle, #1276): what !important does to one declaration of a rule, and the
// order inside a rule, hold as they did.
func TestDeclarationsOfOneRuleRankByTheirOwnLevel(t *testing.T) {
	alone := el(dom.Div, "alone")
	both := el(dom.Div, "both", "a")
	own := el(dom.Div, "own", "a")
	own.SetAttr("style", "color: #0f0; opacity: 0.4 !important")
	Compute(page(alone, both, own), []*Sheet{sheet(t, `
#alone, #both, #own { color: #f00 !important; opacity: 0.1; opacity: 0.2; }
.a { color: #00f !important; opacity: 0.3 !important; }
`)})

	assert.Equal(t, hex("#f00"), styleOf(alone).Color)
	assert.InDelta(t, 0.2, styleOf(alone).Opacity, 0.001, "the later of a rule's two")

	assert.Equal(t, hex("#f00"), styleOf(both).Color, "important, the more specific rule's")
	assert.InDelta(t, 0.3, styleOf(both).Opacity, 0.001, "important over the more specific rule's normal")

	assert.Equal(t, hex("#f00"), styleOf(own).Color, "a rule's important over the element's own normal")
	assert.InDelta(t, 0.4, styleOf(own).Opacity, 0.001, "the element's own important over a rule's")
}
