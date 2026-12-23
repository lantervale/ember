package paint //nolint:testpackage // builds box trees with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
)

func TestContentVisibilityHiddenNeitherDrawsNorHitsItsContents(t *testing.T) {
	child := el(10, 10, 50, 50, bg(color.Black))
	hidden := el(20, 20, 100, 100, func(s *computed.Computed) {
		s.ContentVisibility = computed.ContentHidden
		s.Background = color.White
	}, child)
	root := el(0, 0, 400, 300, nil, hidden)
	rec := newRecorder()

	Paint(rec, tree(root))

	assert.Len(t, rec.of("rect"), 1, "the box's own background alone")
	assert.Same(t, hidden, HitTest(tree(root), geom.V2(40, 40)), "the box, not what it holds")
}

func TestContentVisibilityHiddenSkipsNothingInAnInlineBox(t *testing.T) {
	child := el(10, 10, 50, 50, bg(color.Black))
	inline := el(20, 20, 100, 100, func(s *computed.Computed) {
		s.ContentVisibility = computed.ContentHidden
		s.Display = computed.Inline
	}, child)
	root := el(0, 0, 400, 300, nil, inline)

	assert.Same(t, child, HitTest(tree(root), geom.V2(40, 40)))
}
