//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestImageCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-04-image", 400, 720, 0.0018)
}
