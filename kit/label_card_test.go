//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestLabelCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-01-label", 340, 360, 0.006)
}
