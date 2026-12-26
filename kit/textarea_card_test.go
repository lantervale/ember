//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTextAreaCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-15-textarea", 560, 550, 0.0065)
}
