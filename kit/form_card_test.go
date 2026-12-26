//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestFormCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-22-form", 360, 280, 0.002)
}
