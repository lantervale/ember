package css

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/internal/values"
)

func TestAProgramWithoutTheLanguageWritesNoImageText(t *testing.T) {
	t.Parallel()

	assert.Empty(t, noImageWriter{}.text(&ctx{}, values.Image{Kind: values.ImageAddress, Address: "a.png"}))
}

// stampWriter writes every image as one word.
type stampWriter struct{ word string }

func (w stampWriter) text(imageElement, values.Image) string { return w.word }

// The families read the plug when an image is computed, not when their table
// is built: a writer plugged in later is the one that writes.
func TestTheImageTextIsWrittenByTheWriterPluggedInAtComputeTime(t *testing.T) {
	was := imageWriterPlug
	defer func() { imageWriterPlug = was }()

	imageWriterPlug = stampWriter{word: "stamped"}
	style := resolvedOn(t, Element{}, "background-image: url(a.png); border-image-source: url(b.png)")
	require.Len(t, style.BackgroundImages, 1)

	assert.Equal(t, "stamped", style.BackgroundImages[0].Text)
	assert.Equal(t, "stamped", style.BorderImage.Text)

	imageWriterPlug = was
	again := resolvedOn(t, Element{}, "background-image: url(a.png)")
	assert.Equal(t, `url("a.png")`, again.BackgroundImages[0].Text, "the language's writer, plugged back")
}
