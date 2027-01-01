package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
	"github.com/lantervale/ember/internal/dom"
	"github.com/lantervale/ember/ui/internal/box"
)

// element is b as the element tag of id and classes.
func element(b *box.Box, tag dom.Tag, id string, classes ...string) *box.Box {
	b.Node = dom.NewElement(tag)
	b.Node.SetAttr("id", id)
	for _, c := range classes {
		b.Node.AddClass(c)
	}
	return b
}

func TestAnElementsPicturesAreNamedAfterIt(t *testing.T) {
	glow := element(el(10, 10, 20, 20, filtered(computed.Filter{Kind: computed.Blur, Amount: 2})), dom.Span, "", "glow",
		"big")
	hero := element(el(0, 0, 200, 100, func(s *computed.Computed) {
		s.BackdropFilters = []computed.Filter{{Kind: computed.Blur, Amount: 50}}
	}, glow), dom.Div, "hero", "ignored")
	plain := element(el(0, 120, 50, 50, filtered(computed.Filter{Kind: computed.Invert, Amount: 1})), dom.Div, "")
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue), hero, plain)))
	assert.Equal(t, []string{"", "div#hero", "filter span.glow.big", "filter div"}, r.begun,
		"what is under the backdrop begun before it, the rest of the page under the element, its child's "+
			"filter under its cause and the child, then the third's")
	assert.Empty(t, r.name, "the name before them is put back")
}

func TestAnElementsPicturesAreNamedAfterWhatMakesThem(t *testing.T) {
	glow := element(el(10, 10, 20, 20, filtered(computed.Filter{Kind: computed.Blur, Amount: 2})), dom.Span, "", "glow")
	hero := element(el(0, 0, 200, 100, func(s *computed.Computed) {
		s.BackdropFilters = []computed.Filter{{Kind: computed.Blur, Amount: 50}}
	}, glow), dom.Div, "hero")
	faded := element(el(0, 120, 50, 50, func(s *computed.Computed) {
		s.Opacity = 0.5
		s.Filters = []computed.Filter{{Kind: computed.Invert, Amount: 1}}
	}, el(5, 5, 10, 10, bg(red))), dom.Div, "faded")
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue), hero, faded)))
	assert.Equal(t, []string{"backdrop-filter div#hero", "filter span.glow", "filter div#faded", "opacity div#faded"},
		r.shown, "each picture shown through effects under what asked for them")
	assert.Contains(t, r.begun, "filter span.glow")
	assert.Empty(t, r.name, "the name before them is put back")
}
