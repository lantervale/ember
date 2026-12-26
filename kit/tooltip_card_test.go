//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTooltipCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-20-tooltip", 440, 470, 0.004)
}
