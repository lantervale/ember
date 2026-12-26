//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestCheckCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-10-check", 360, 240, 0.0052)
}
