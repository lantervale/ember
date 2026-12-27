//go:build chrome && gpu

package kit_test

import (
	"testing"

	"github.com/lantervale/ember/internal/uichrome"
)

// The cells are white at 3 % over the window's #26221f, which is 44.51, 40.63 and 37.72
// a channel: #2d2926, as ember draws it. Chrome run without a GPU draws #2c2826: it takes
// 8 of 255 for the 3 %, and cuts the fraction off what is left of the colour under it, so
// 36 + 8, 32 + 8 and 30 + 8. The 224,559 pixels of the cells differ by one level on two
// channels, 0.0007 of the card's mean, which its bars hold on every system.
func TestThumbnailsCard(t *testing.T) {
	uichrome.Card(t, "../ui/internal/pages/kit-26-thumbnails", 420, 500, 0.0028)
}
