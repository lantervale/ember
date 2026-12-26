//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTableSpansCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-24c-table-spans", 412, 220, 0.004)
}
