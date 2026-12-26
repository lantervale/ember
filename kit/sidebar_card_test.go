//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestSidebarCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-25-sidebar", 420, 250, 0.0029)
}
