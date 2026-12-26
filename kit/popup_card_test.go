//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestPopUpCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-18-popup", 320, 230, 0.0044)
}
