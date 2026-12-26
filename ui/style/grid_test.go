package style_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/style"
)

func TestTracksOfNoneAreNoTracks(t *testing.T) {
	t.Parallel()

	assert.Equal(t, style.NoTracks, style.Tracks())
}
