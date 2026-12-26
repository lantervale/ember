//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestScrollCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-21-scroll", 420, 520, 0.0094)
}
