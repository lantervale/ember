package css //nolint:testpackage // reads computed values off dom with the package's test helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAnchorPropertiesReadTheirValueWhileTheyMove(t *testing.T) {
	for _, c := range []struct{ name, from, to, want string }{
		{"anchor-name", "none", "--foo, --bar", "--foo, --bar"},
		{"anchor-scope", "none", "all", "all"},
		{"position-anchor", "auto", "--foo", "--foo"},
		{"position-try-fallbacks", "none", "--foo flip-block, flip-inline", "--foo flip-block, flip-inline"},
		{"position-try-order", "normal", "most-height", "most-height"},
		{"position-visibility", "always", "no-overflow", "no-overflow"},
	} {
		tr, _, d, _ := animationPage(t, `@keyframes k { from { `+c.name+`: `+c.from+` } to { `+c.name+`: `+c.to+` } }
div { animation: k 2s linear -1.5s paused }`)

		got, _ := Inspect(tr.Element(d)).ComputedValue(c.name)

		assert.Equal(t, c.want, got, c.name)
	}
}

func TestPositionAreaReadsItsPhysicalValueWhileItMoves(t *testing.T) {
	for _, c := range []struct{ to, want string }{
		{"right", "right"},
		{"center", "center"},
		{"span-left top", "span-left top"},
		{"left span-all", "left"},
		{"bottom center", "center bottom"},
	} {
		tr, _, d, _ := animationPage(t, `@keyframes k { from { position-area: none } to { position-area: `+c.to+` } }
div { animation: k 2s linear -1.5s paused }`)

		got, _ := Inspect(tr.Element(d)).ComputedValue(computed.PropPositionArea)

		assert.Equal(t, c.want, got, c.to)
	}
}
