//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestWindowCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-30-window", 580, 440, 0.0025)
}
