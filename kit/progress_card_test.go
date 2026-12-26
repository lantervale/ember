//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestProgressCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-13-progress", 400, 230, 0.002)
}
