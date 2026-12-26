//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestGridCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-07-grid", 420, 480, 0.0047)
}
