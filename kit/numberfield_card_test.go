//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestNumberFieldCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-16-number-field", 420, 260, 0.004)
}
