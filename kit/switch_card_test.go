//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestSwitchCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-11-switch", 360, 200, 0.004)
}
