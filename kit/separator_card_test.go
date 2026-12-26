//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestSeparatorCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-05-separator", 360, 370, 0.005)
}
