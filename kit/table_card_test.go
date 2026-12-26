//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTableCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-24-table", 412, 340, 0.0052)
}
