//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTableScrolledCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-24b-table-scrolled", 412, 232, 0.0075)
}
