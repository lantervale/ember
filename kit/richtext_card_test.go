//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

func TestRichTextCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-02-rich-text", 380, 470, 0.006)
}
