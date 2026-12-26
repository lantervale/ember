//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestAlertCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-31-alert", 560, 300, 0.002)
}
