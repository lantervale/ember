package paint //nolint:testpackage // builds box trees with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/color"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/ui/internal/computed"
)

func TestPaintContainmentClipsTheContentsToThePaddingBox(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*computed.Computed)
		cuts bool
	}{
		{"contain: paint", func(s *computed.Computed) { s.Contain = computed.ContainPaint }, true},
		{"content-visibility: auto", func(s *computed.Computed) { s.ContentVisibility = computed.ContentAuto }, true},
		{"an inline box", func(s *computed.Computed) {
			s.Contain = computed.ContainPaint
			s.Display = computed.Inline
		}, false},
		{"a ruby's annotation", func(s *computed.Computed) {
			s.Contain = computed.ContainPaint
			s.Ruby = computed.RubyText
		}, false},
		{"no containment", func(*computed.Computed) {}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			child := el(80, 10, 50, 50, bg(color.Black))
			contained := el(20, 20, 100, 100, c.edit, child)
			root := el(0, 0, 400, 300, nil, contained)

			hit := HitTest(tree(root), geom.V2(140, 40))

			if c.cuts {
				assert.Same(t, root, hit, "the child is cut at the box's edge")
				return
			}
			assert.Same(t, child, hit, "the child spills out")
		})
	}
}
