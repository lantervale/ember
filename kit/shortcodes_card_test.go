//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestShortcodesCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-14b-shortcodes", 300, 200, 0.0064)
}
