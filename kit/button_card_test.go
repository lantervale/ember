//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestButtonCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-09-button", 470, 240, 0.0066)
}
