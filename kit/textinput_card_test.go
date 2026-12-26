//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestTextInputCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-14-textinput", 470, 370, 0.004)
}
