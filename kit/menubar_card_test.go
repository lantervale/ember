//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestMenuBarCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-29-menu-bar", 420, 260, 0.0035)
}
