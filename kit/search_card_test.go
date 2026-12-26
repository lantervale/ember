//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestSearchCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-14b-search", 340, 200, 0.0038)
}
