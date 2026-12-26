//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestPathPopUpCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-19-path-pop-up", 480, 340, 0.0032)
}
