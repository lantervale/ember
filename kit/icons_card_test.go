//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestIconsCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-03-icons", 340, 400, 0.005)
}
