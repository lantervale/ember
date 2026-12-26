//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestStatusBarCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-27-status-bar", 380, 150, 0.0026)
}
