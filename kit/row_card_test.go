//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestRowColumnCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-06-row-column", 420, 680, 0.0026)
}
