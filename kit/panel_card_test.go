//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestPanelCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-08-panel", 420, 720, 0.0034)
}
