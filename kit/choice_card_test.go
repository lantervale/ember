//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestChoiceCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-17-choice", 380, 330, 0.005)
}
