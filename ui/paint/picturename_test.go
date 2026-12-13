package paint //nolint:testpackage // white-box: builds box trees by hand and reads the painter's own state

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/internal/box"
	"github.com/lantervale/ember/ui/internal/dom"
	"github.com/lantervale/ember/ui/internal/style"
)

// element is b as the element tag of id and classes.
func element(b *box.Box, tag dom.Tag, id string, classes ...string) *box.Box {
	b.Node = dom.NewElement(tag)
	b.Node.SetID(id)
	for _, c := range classes {
		b.Node.AddClass(c)
	}
	return b
}

func TestAnElementsPicturesAreNamedAfterIt(t *testing.T) {
	glow := element(el(10, 10, 20, 20, filtered(style.Filter{Kind: style.Blur, Amount: 2})), dom.Span, "", "glow", "big")
	hero := element(el(0, 0, 200, 100, func(s *style.Computed) {
		s.BackdropFilters = []style.Filter{{Kind: style.Blur, Amount: 50}}
	}, glow), dom.Div, "hero", "ignored")
	plain := element(el(0, 120, 50, 50, filtered(style.Filter{Kind: style.Invert, Amount: 1})), dom.Div, "")
	r := newPicturing()
	Paint(r, tree(el(0, 0, 400, 300, bg(blue), hero, plain)))
	assert.Equal(t, []string{"", "div#hero", "span.glow.big", "div"}, r.begun,
		"what is under the backdrop begun before it, the element's own picture under it, its child's "+
			"filter under the child, then the third")
	assert.Empty(t, r.name, "the name before them is put back")
}
