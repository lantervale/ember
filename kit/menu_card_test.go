//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestMenuCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-28-menu", 420, 320, 0.0031)
}
