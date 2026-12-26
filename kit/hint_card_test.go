//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestHintCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-33-hint", 420, 180, 0.004)
}
