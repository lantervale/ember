package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/internal/computed"
)

// A page may show the same words in two values of font-variant-emoji, and a face draws them in one.
func TestEachFontVariantEmojiHasAFaceOfItsOwn(t *testing.T) {
	d := usualDocument()
	d.Layout(geom.V2(200, 100))
	plain := computed.Font{Family: []string{"Go"}, Size: 16, Weight: 400}
	pictured := plain
	pictured.Emoji = computed.PictureEmoji

	face := d.face(plain)

	assert.NotSame(t, face, d.face(pictured))
	assert.Same(t, face, d.face(plain), "kept for the next text")
}
