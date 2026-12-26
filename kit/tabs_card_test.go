//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTabsCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-23-tabs", 440, 200, 0.003)
}
