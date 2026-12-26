//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestSliderCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-12-slider", 360, 296, 0.0011)
}
