//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTooltipsTogetherCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-34-tooltips-together", 440, 470, 0.004)
}
