//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestThumbnailsCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-26-thumbnails", 420, 500, 0.002)
}
